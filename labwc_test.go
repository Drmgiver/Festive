// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Festive contributors

package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestLabwcDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX paths")
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"/usr/bin/labwc", "-d", "-C", "/home/a/.config/tres/labwc"}, "/home/a/.config/tres/labwc"},
		{[]string{"labwc", "--config-dir=/home/a/other"}, "/home/a/other"},
		{[]string{"labwc", "-m"}, "/home/a/.config/labwc"},
	} {
		got, e := labwcConfigDir(tc.args, "/home/a/.config")
		if e != nil || got != tc.want {
			t.Fatal(got, e, tc.want)
		}
	}
	for _, a := range [][]string{{"labwc", "-C"}, {"labwc", "-C", "relative"}} {
		if _, e := labwcConfigDir(a, "/home/a/.config"); e == nil {
			t.Fatal("accepted malformed directory", a)
		}
	}
}

func TestLabwcHook(t *testing.T) {
	if !isUnixDesktop() {
		t.Skip("POSIX desktop")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	root := filepath.Join(home, ".config", "Festive")
	dir := filepath.Join(home, ".config", "tres", "labwc")
	if e := os.MkdirAll(dir, 0700); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(dir, "autostart")
	initial := "#!/bin/sh\necho 'Tres panel' &\n"
	// Adopt the prior manual test block; preserve all other source text.
	manual := initial + "\n" + hookBegin + "\n(sleep 3; '/old/festive' autostart) &\n" + hookEnd + "\necho after\n"
	if e := os.WriteFile(path, []byte(manual), 0755); e != nil {
		t.Fatal(e)
	}
	exe := filepath.Join(home, "Test' folder", "festive")
	if e := installLabwcHook(root, path, exe); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if strings.Count(string(b), hookBegin) != 1 || strings.Contains(string(b), "/old/festive") || !strings.Contains(string(b), shellQuote(exe)+" autostart") || !strings.HasSuffix(string(b), "echo after\n") {
		t.Fatalf("bad hook %q", b)
	}
	st, _ := os.Stat(path)
	if st.Mode().Perm() != 0755 {
		t.Fatal("mode changed")
	}
	backup, _ := filepath.Glob(filepath.Join(dir, "autostart.festive-backup-*"))
	if len(backup) != 1 {
		t.Fatal(backup)
	}
	old, _ := os.ReadFile(backup[0])
	if string(old) != manual {
		t.Fatal("changed backup")
	}
	if e := installLabwcHook(root, path, exe); e != nil {
		t.Fatal(e)
	}
	backup, _ = filepath.Glob(filepath.Join(dir, "autostart.festive-backup-*"))
	if len(backup) != 1 {
		t.Fatal("duplicate backup", backup)
	}
	if e := removeLabwcHook(root); e != nil {
		t.Fatal(e)
	}
	b, _ = os.ReadFile(path)
	if string(b) != initial+"\necho after\n" {
		t.Fatalf("uninstall changed unrelated bytes %q", b)
	}
	if r, e := readHookRecord(root); e != nil || r != "" {
		t.Fatal(r, e)
	}
	if e := installLabwcHook(root, filepath.Join(home, "nonexistent", "autostart"), exe); e == nil {
		t.Fatal("created shadow script")
	}
	if e := os.WriteFile(path, []byte(manual+hookBegin+"\n"), 0755); e != nil {
		t.Fatal(e)
	}
	if e := installLabwcHook(root, path, exe); e == nil {
		t.Fatal("accepted duplicate marker")
	}
	b, _ = os.ReadFile(path)
	if string(b) != manual+hookBegin+"\n" {
		t.Fatal("modified malformed script")
	}
	outside := filepath.Join(t.TempDir(), "autostart")
	os.WriteFile(outside, []byte(initial), 0755)
	if e := installLabwcHook(root, outside, exe); e == nil {
		t.Fatal("allowed outside home")
	}
}
func TestAutomaticProcessLock(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no overlapping Linux startup adapters")
	}
	root := t.TempDir()
	release, ok, e := acquireAutoLock(root)
	if e != nil || !ok {
		t.Fatal(e, ok)
	}
	_, ok, e = acquireAutoLock(root)
	if e != nil || ok {
		t.Fatal("overlapping lock", e, ok)
	}
	release()
	release, ok, e = acquireAutoLock(root)
	if e != nil || !ok {
		t.Fatal(e, ok)
	}
	release()
}
