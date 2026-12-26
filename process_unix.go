//go:build !windows

// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Festive contributors

package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
)

func hideWindow(c *exec.Cmd) {}

// Keep concurrent XDG/native startup mechanisms from leaving two background
// processes. The OS releases the advisory lock when the process exits.
func acquireAutoLock(root string) (func(), bool, error) {
	if e := os.MkdirAll(root, 0700); e != nil {
		return nil, false, e
	}
	session := os.Getenv("LABWC_PID")
	if session == "" {
		session = os.Getenv("XDG_SESSION_ID")
	}
	if session == "" {
		session = os.Getenv("WAYLAND_DISPLAY")
	}
	if session == "" {
		session = os.Getenv("DISPLAY")
	}
	key := sha256.Sum256([]byte(session))
	f, e := os.OpenFile(filepath.Join(root, fmt.Sprintf("autostart-%x.lock", key[:8])), os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return nil, false, e
	}
	if e = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		f.Close()
		if errors.Is(e, syscall.EWOULDBLOCK) || errors.Is(e, syscall.EAGAIN) {
			return nil, false, nil
		}
		return nil, false, e
	}
	return func() { f.Close() }, true, nil
}

// A native Labwc startup process must not outlive its compositor.
func autostartSessionAlive() bool {
	if !labwcSession() {
		return true
	}
	pid, e := strconv.Atoi(os.Getenv("LABWC_PID"))
	if e != nil || pid <= 0 {
		return true
	}
	e = syscall.Kill(pid, 0)
	return e == nil || errors.Is(e, syscall.EPERM)
}

func ownsHook(info os.FileInfo) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && uint32(st.Uid) == uint32(os.Getuid())
}
