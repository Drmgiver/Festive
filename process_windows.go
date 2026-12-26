// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Festive contributors

package main

import (
	"os"
	"os/exec"
	"syscall"
)

func hideWindow(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}

func acquireAutoLock(root string) (func(), bool, error) { return func() {}, true, nil }

func autostartSessionAlive() bool { return true }

func ownsHook(info os.FileInfo) bool { return false }
