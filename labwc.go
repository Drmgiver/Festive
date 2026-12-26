// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Festive contributors

package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

const hookBegin = "# BEGIN FESTIVE"
const hookEnd = "# END FESTIVE"

func isUnixDesktop() bool {
	switch runtime.GOOS {
	case "linux", "freebsd", "openbsd", "netbsd", "dragonfly":
		return true
	}
	return false
}

func labwcConfigDir(args []string, base string) (string, error) {
	dir := filepath.Join(base, "labwc")
	for i := 1; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-C" || a == "--config-dir":
			i++
			if i == len(args) || args[i] == "" {
				return "", errors.New("labwc config-dir argument missing")
			}
			dir = args[i]
		case strings.HasPrefix(a, "--config-dir="):
			dir = strings.TrimPrefix(a, "--config-dir=")
		case strings.HasPrefix(a, "-C") && len(a) > 2:
			dir = a[2:]
		}
	}
	if !filepath.IsAbs(dir) {
		return "", errors.New("cannot safely infer relative labwc config directory; specify --labwc-autostart")
	}
	return dir, nil
}

func labwcSession() bool {
	for _, name := range strings.Split(os.Getenv("XDG_CURRENT_DESKTOP"), ":") {
		if strings.EqualFold(name, "labwc") {
			return true
		}
	}
	return false
}

func detectLabwcAutostart() (string, error) {
	if !isUnixDesktop() || !labwcSession() {
		return "", nil
	}
	if runtime.GOOS != "linux" {
		return "", errors.New("Labwc session detected; use install --labwc-autostart PATH or install --xdg")
	}
	pid, e := strconv.Atoi(os.Getenv("LABWC_PID"))
	if e != nil || pid <= 0 {
		// Some launchers do not propagate LABWC_PID. An explicit path is safe.
		return "", errors.New("Labwc session detected but LABWC_PID is unavailable; use install --labwc-autostart PATH or install --xdg")
	}
	b, e := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
	if e != nil {
		return "", fmt.Errorf("cannot read active labwc arguments; specify --labwc-autostart: %w", e)
	}
	args := strings.Split(strings.TrimRight(string(b), "\x00"), "\x00")
	if len(args) == 0 || filepath.Base(args[0]) != "labwc" {
		return "", errors.New("LABWC_PID does not identify labwc; specify --labwc-autostart")
	}
	base, e := os.UserConfigDir()
	if e != nil {
		return "", e
	}
	dir, e := labwcConfigDir(args, base)
	if e != nil {
		return "", e
	}
	return filepath.Join(dir, "autostart"), nil
}

// Only modify a pre-existing regular user file inside the real home. Never
// create a new labwc script that could shadow the compositor's system config.
func validateHookPath(path string) (string, os.FileMode, error) {
	abs, e := filepath.Abs(path)
	if e != nil {
		return "", 0, e
	}
	if filepath.Base(abs) != "autostart" {
		return "", 0, errors.New("expected an existing labwc autostart file")
	}
	info, e := os.Lstat(abs)
	if e != nil {
		return "", 0, fmt.Errorf("labwc startup file must already exist (use --xdg if your session supports it): %w", e)
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0200 == 0 || !ownsHook(info) {
		return "", 0, errors.New("labwc startup must be a writable regular file owned by this user, not a symlink")
	}
	resolved, e := filepath.EvalSymlinks(abs)
	if e != nil {
		return "", 0, e
	}
	home, e := os.UserHomeDir()
	if e != nil {
		return "", 0, e
	}
	home, e = filepath.EvalSymlinks(home)
	if e != nil {
		return "", 0, e
	}
	rel, e := filepath.Rel(home, resolved)
	if e != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", 0, errors.New("refusing to modify labwc startup outside the user home")
	}
	return resolved, info.Mode().Perm(), nil
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'"
}

// Replace only the exact managed marker block. Keep every unrelated byte,
// including newlines and user edits after the block. Reject ambiguous markers.
func changeHook(data []byte, block string) ([]byte, error) {
	lines := bytes.SplitAfter(data, []byte("\n"))
	start, end := -1, -1
	for i, line := range lines {
		switch strings.TrimSuffix(string(line), "\n") {
		case hookBegin:
			if start >= 0 || end >= 0 {
				return nil, errors.New("ambiguous Festive startup markers")
			}
			start = i
		case hookEnd:
			if start < 0 || end >= 0 {
				return nil, errors.New("unmatched Festive startup marker")
			}
			end = i
		}
	}
	if start >= 0 && end < 0 {
		return nil, errors.New("incomplete Festive startup block")
	}
	if start < 0 {
		if block == "" {
			return data, nil
		}
		out := append([]byte{}, data...)
		if len(out) > 0 && out[len(out)-1] != '\n' {
			out = append(out, '\n')
		}
		return append(out, []byte(block)...), nil
	}
	var out []byte
	for _, line := range lines[:start] {
		out = append(out, line...)
	}
	out = append(out, block...)
	for _, line := range lines[end+1:] {
		out = append(out, line...)
	}
	return out, nil
}

func editHook(path, block string) error {
	path, mode, e := validateHookPath(path)
	if e != nil {
		return e
	}
	old, e := os.ReadFile(path)
	if e != nil {
		return e
	}
	next, e := changeHook(old, block)
	if e != nil || bytes.Equal(old, next) {
		return e
	}
	cmd := exec.Command("sh", "-n")
	cmd.Stdin = bytes.NewReader(next)
	if b, e := cmd.CombinedOutput(); e != nil {
		return fmt.Errorf("refusing to change invalid startup script: %w: %s", e, b)
	}
	// Retain an exact original backup and preserve executable permissions.
	bak, e := os.CreateTemp(filepath.Dir(path), "autostart.festive-backup-")
	if e != nil {
		return e
	}
	if e = bak.Chmod(mode); e == nil {
		_, e = bak.Write(old)
	}
	if closeErr := bak.Close(); e == nil {
		e = closeErr
	}
	if e != nil {
		return e
	}
	current, e := os.ReadFile(path)
	if e != nil {
		return e
	}
	if !bytes.Equal(current, old) {
		return errors.New("startup script changed during install; retry")
	}
	return writeAtomic(path, next, mode)
}

func hookRecord(root string) string {
	return filepath.Join(root, "labwc-autostart-path")
}

func readHookRecord(root string) (string, error) {
	b, e := os.ReadFile(hookRecord(root))
	if os.IsNotExist(e) {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	p := strings.TrimSuffix(string(b), "\n")
	if !filepath.IsAbs(p) || strings.ContainsAny(p, "\r\n\x00") {
		return "", errors.New("invalid saved labwc startup path")
	}
	return p, nil
}

func installLabwcHook(root, path, exe string) error {
	p, _, e := validateHookPath(path)
	if e != nil {
		return e
	}
	if strings.ContainsAny(p+root+exe, "\r\n\x00") {
		return errors.New("unsupported newline in startup path")
	}
	prior, e := readHookRecord(root)
	if e != nil {
		return e
	}
	if prior != "" && prior != p {
		return errors.New("a different labwc hook is installed; run uninstall before changing paths")
	}
	if e = writeAtomic(hookRecord(root), []byte(p+"\n"), 0600); e != nil {
		return e
	}
	block := hookBegin + "\n(sleep 3; " + shellQuote(exe) + " autostart) >> " + shellQuote(filepath.Join(root, "startup.log")) + " 2>&1 &\n" + hookEnd + "\n"
	if e = editHook(p, block); e != nil {
		if prior == "" {
			os.Remove(hookRecord(root))
		}
		return e
	}
	fmt.Println("Labwc startup hook:", p)
	return nil
}

func removeLabwcHook(root string) error {
	p, e := readHookRecord(root)
	if e != nil || p == "" {
		return e
	}
	if _, e := os.Lstat(p); e == nil {
		if e = editHook(p, ""); e != nil {
			return e
		}
	} else if !os.IsNotExist(e) {
		return e
	}
	return os.Remove(hookRecord(root))
}
