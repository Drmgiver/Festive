// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Festive contributors

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// COSMIC and other systemd-integrated desktops generate user services from
// .desktop autostart entries. Refresh the generator after a change so an
// existing user manager won't retain the old executable path after logout.
func refreshXDGStartup() error {
	return refreshXDGStartupFor(runtime.GOOS, os.Getenv("XDG_RUNTIME_DIR"), func(path string) bool {
		st, e := os.Stat(path)
		return e == nil && st.Mode()&os.ModeSocket != 0
	})
}
func refreshXDGStartupFor(goos, dir string, activeSocket func(string) bool) error {
	if goos != "linux" || dir == "" || !activeSocket(filepath.Join(dir, "systemd", "private")) {
		return nil
	}
	tool, e := exec.LookPath("systemctl")
	if e != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, tool, "--user", "daemon-reload")
	b, e := cmd.CombinedOutput()
	if e != nil {
		return fmt.Errorf("systemctl --user daemon-reload: %w: %s", e, strings.TrimSpace(string(b)))
	}
	return nil
}
func warnRefreshXDG() {
	if e := refreshXDGStartup(); e != nil {
		fmt.Fprintln(os.Stderr, "Festive startup saved, but refreshing the user service manager failed. Run systemctl --user daemon-reload if needed:", e)
	}
}
