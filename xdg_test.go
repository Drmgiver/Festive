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

func TestXDGRefresh(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux systemd test")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	if e := os.MkdirAll(bin, 0700); e != nil {
		t.Fatal(e)
	}
	log := filepath.Join(dir, "args")
	t.Setenv("PATH", bin)
	t.Setenv("FESTIVE_TEST_LOG", log)
	t.Setenv("XDG_RUNTIME_DIR", dir)
	if e := os.WriteFile(filepath.Join(bin, "systemctl"), []byte("#!/bin/sh\nprintf '%s\\n' \"$@\" >> \"$FESTIVE_TEST_LOG\"\n"), 0700); e != nil {
		t.Fatal(e)
	}
	if e := refreshXDGStartup(); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(log); !os.IsNotExist(e) {
		t.Fatal("called systemctl without active socket")
	}
	active := func(path string) bool {
		if path != filepath.Join(dir, "systemd", "private") {
			t.Fatal("unexpected socket path", path)
		}
		return true
	}
	if e := refreshXDGStartupFor("linux", dir, active); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(log)
	if e != nil || string(b) != "--user\ndaemon-reload\n" {
		t.Fatal(string(b), e)
	}
	if e = os.WriteFile(filepath.Join(bin, "systemctl"), []byte("#!/bin/sh\necho failure >&2\nexit 1\n"), 0700); e != nil {
		t.Fatal(e)
	}
	if e = refreshXDGStartupFor("linux", dir, active); e == nil || !strings.Contains(e.Error(), "failure") {
		t.Fatal("failure ignored", e)
	}
}
