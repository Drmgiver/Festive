// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Festive contributors

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func date(s string) time.Time {
	d, e := validDate(s)
	if e != nil {
		panic(e)
	}
	return d
}
func TestDates(t *testing.T) {
	cases := map[int]string{2024: "2024-03-31", 2025: "2025-04-20", 2026: "2026-04-05", 2027: "2027-03-28", 2028: "2028-04-16", 2038: "2038-04-25", 1818: "1818-03-22"}
	for y, want := range cases {
		if got := easter(y).Format("2006-01-02"); got != want {
			t.Errorf("%d got %s want %s", y, got, want)
		}
	}
	for _, c := range []struct {
		r    Rule
		day  string
		want bool
	}{
		{Rule{Kind: "fixed", Month: 2, Day: 29}, "2028-02-29", true},
		{Rule{Kind: "weekday", Month: 5, Weekday: 1, Nth: -1}, "2027-05-31", true},
		{Rule{Kind: "weekday", Month: 5, Weekday: 1, Nth: -1}, "2027-05-24", false},
		{Rule{Kind: "weekday", Month: 11, Weekday: 4, Nth: 4}, "2027-11-25", true},
		{Rule{Kind: "easter", Offset: -2}, "2027-03-26", true},
		{Rule{Kind: "easter", Offset: -100}, "2026-12-18", true},
		{Rule{Kind: "date", Date: "2027-12-25"}, "2028-12-25", false},
	} {
		if got := c.r.occurs(date(c.day)); got != c.want {
			t.Errorf("%+v %s got %t", c.r, c.day, got)
		}
	}
}
func TestMatchingAndExpiry(t *testing.T) {
	p, e := packs(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	if len(p) != 7 {
		t.Fatalf("wanted seven packs, got %d", len(p))
	}
	for _, c := range []struct {
		ids []string
		day string
		n   int
	}{
		{nil, "2027-12-25", 0},
		{[]string{"christian-western", "jewish-diaspora"}, "2027-12-25", 2},
		{[]string{"christian-western", "christian-western"}, "2027-12-25", 1},
		{[]string{"jewish-diaspora"}, "2028-12-25", 0},
		{[]string{"muslim-sg"}, "2027-03-10", 1},
		{[]string{"buddhist-sg"}, "2027-05-20", 1},
		{[]string{"hindu-sg"}, "2027-10-28", 1},
		{[]string{"civic-us"}, "2027-11-25", 1},
	} {
		g, e := matching(p, Config{c.ids}, date(c.day))
		if e != nil || len(g) != c.n {
			t.Errorf("%+v got %v %v", c, g, e)
		}
	}
	if _, e = matching(p, Config{[]string{"missing"}}, date("2027-01-01")); e == nil {
		t.Fatal("missing enabled pack accepted")
	}
}
func TestStateDedupAndRetry(t *testing.T) {
	root := t.TempDir()
	g := []Greeting{{"test", Rule{ID: "test", Title: "Hello", Message: "World"}}}
	day := date("2027-01-01")
	var n atomic.Int32
	f := func(string, string) error { n.Add(1); return nil }
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if e := deliver(root, day, g, f); e != nil {
				t.Error(e)
			}
		}()
	}
	wg.Wait()
	if n.Load() != 1 {
		t.Fatalf("concurrent calls delivered %d times", n.Load())
	}
	if e := deliver(root, day, g, f); e != nil || n.Load() != 1 {
		t.Fatal("duplicate")
	}
	next := day.AddDate(0, 0, 1)
	if e := deliver(root, next, g, func(string, string) error { return errors.New("failed") }); e == nil {
		t.Fatal("missed failure")
	}
	if e := deliver(root, next, g, f); e != nil || n.Load() != 2 {
		t.Fatal("retry failed")
	}
}
func TestPackValidation(t *testing.T) {
	for _, s := range []string{
		`{"id":"../bad","name":"Bad","rules":[]}`,
		`{"id":"test","name":"Test","rules":[{"id":"a","kind":"fixed","month":2,"day":31,"title":"T","message":"M"}]}`,
		`{"id":"test","name":"Test","rules":[{"id":"a","kind":"date","date":"2027-01-02","title":"T","message":"M"}],"valid_year":2028}`,
		`{"id":"test","name":"Test","rules":[{"id":"a","kind":"weekday","month":3,"weekday":7,"nth":1,"title":"T","message":"M"}]}`,
	} {
		if _, e := readPack(strings.NewReader(s)); e == nil {
			t.Errorf("bad pack accepted: %s", s)
		}
	}
}
func TestConfig(t *testing.T) {
	root := t.TempDir()
	if e := saveConfig(root, Config{[]string{"secular", "christian-western"}}); e != nil {
		t.Fatal(e)
	}
	if e := saveConfig(root, Config{[]string{"civic-us"}}); e != nil {
		t.Fatal(e)
	}
	c, e := loadConfig(root)
	if e != nil || len(c.Enabled) != 1 || c.Enabled[0] != "civic-us" {
		t.Fatal(c, e)
	}
}
func TestPortableParity(t *testing.T) {
	cc, e := exec.LookPath("cc")
	if e != nil {
		t.Skip("C compiler unavailable")
	}
	exe := filepath.Join(t.TempDir(), "calendar")
	b, e := exec.Command(cc, "-std=c89", "-Wall", "-Wextra", "-Werror", "-pedantic", "portable/calendar.c", "portable/pack.c", "portable/cli.c", "-o", exe).CombinedOutput()
	if e != nil {
		t.Fatalf("%v %s", e, b)
	}
	p, e := packs(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	var ids, paths []string
	for id := range p {
		ids = append(ids, id)
		paths = append(paths, filepath.Join("portable", "packs", id+".txt"))
	}
	for _, y := range []int{2024, 2027, 2028, 2038} {
		for day := date(fmt.Sprintf("%04d-01-01", y)); day.Year() == y; day = day.AddDate(0, 0, 1) {
			args := append([]string{day.Format("2006-01-02")}, paths...)
			cmd := exec.Command(exe, args...)
			b, e := cmd.Output()
			if e != nil {
				t.Fatal(e)
			}
			g, e := matching(p, Config{ids}, day)
			if e != nil {
				t.Fatal(e)
			}
			got := map[string]bool{}
			for _, line := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
				// The Windows C runtime writes CRLF; preserve greeting text but normalize the record separator.
				line = strings.TrimSuffix(line, "\r")
				if line != "" {
					got[line] = true
				}
			}
			if len(got) != len(g) {
				t.Fatalf("%s: portable count %d, Go %d", day, len(got), len(g))
			}
			for _, v := range g {
				line := strings.Join([]string{v.PackID, v.Rule.ID, v.Rule.Title, v.Rule.Message}, "\t")
				if !got[line] {
					t.Fatalf("%s missing %q; C output: %q", day, line, b)
				}
			}
		}
	}
}

func TestUnixNotificationFallback(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires executable POSIX shell fixtures")
	}
	for _, tc := range []struct {
		name, primary, dialog string
		wantDialog, wantError bool
	}{
		{"native", "exit 0", "exit 2", false, false},
		{"missing service", "echo 'ServiceUnknown' >&2; exit 1", "exit 0", true, false},
		{"missing binary", "", "exit 5", true, false},
		{"timeout", "exit 1", "exit 5", true, false},
		{"dismissed", "exit 1", "exit 1", true, false},
		{"headless", "exit 1", "echo 'cannot open display' >&2; exit 1", true, true},
		{"both missing", "", "", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			log := filepath.Join(dir, "calls")
			t.Setenv("PATH", dir)
			t.Setenv("FESTIVE_TEST_LOG", log)
			for name, body := range map[string]string{"notify-send": tc.primary, "zenity": tc.dialog} {
				if body != "" {
					script := "#!/bin/sh\nprintf '%s\\n' " + name + " \"$@\" >> \"$FESTIVE_TEST_LOG\"\n" + body + "\n"
					if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0700); err != nil {
						t.Fatal(err)
					}
				}
			}
			e := notifyUnix("--title", "Text <b> & more")
			if (e != nil) != tc.wantError {
				t.Fatalf("result: %v", e)
			}
			b, _ := os.ReadFile(log)
			out := string(b)
			if strings.Contains(out, "zenity\n") != tc.wantDialog {
				t.Fatalf("unexpected invocation: %q", out)
			}
			if tc.wantDialog && !strings.Contains(out, "--no-markup\n--timeout=20\n--title=Festive\n--text=--title\n\nText <b> & more\n") {
				t.Fatalf("unexpected popup arguments: %q", out)
			}
			if tc.primary != "" && !strings.Contains(out, "Text &lt;b&gt; &amp; more") {
				t.Fatalf("native notification not escaped: %q", out)
			}
		})
	}
}

func TestBelatedGreetingWindowAndPriorMarker(t *testing.T) {
	root := t.TempDir()
	if e := saveConfig(root, Config{[]string{"christian-western", "secular"}}); e != nil {
		t.Fatal(e)
	}
	// Simulate a greeting sent by 0.1.3 on December 31.
	p, e := packs(root)
	if e != nil {
		t.Fatal(e)
	}
	g, e := matching(p, Config{[]string{"secular"}}, date("2026-12-31"))
	if e != nil {
		t.Fatal(e)
	}
	if e := deliver(root, date("2026-12-31"), g, func(string, string) error { return nil }); e != nil {
		t.Fatal(e)
	}
	var titles, messages []string
	notify := func(title, message string) error {
		titles = append(titles, title)
		messages = append(messages, message)
		return nil
	}
	if e := check(root, date("2027-01-01"), notify); e != nil {
		t.Fatal(e)
	}
	if strings.Join(titles, "|") != "Happy New Year!|Belated: Merry Christmas!" {
		t.Fatalf("unexpected greetings: %v", titles)
	}
	if !strings.HasPrefix(messages[1], "For 2026-12-25: ") || strings.HasPrefix(messages[0], "For ") {
		t.Fatalf("unexpected message context: %v", messages)
	}
	if _, e := os.Stat(filepath.Join(root, "sent", "2026-12-25", "christian-western", "christmas")); e != nil {
		t.Fatal("missing original occurrence marker", e)
	}
	if e := check(root, date("2027-01-02"), notify); e != nil || len(titles) != 2 {
		t.Fatal("duplicate across dates", titles, e)
	}
	// The boundary is exactly 7 past calendar days and does not include
	// Christmas Eve, even after a first launch on New Year's Day.
	if _, e := os.Stat(filepath.Join(root, "sent", "2026-12-24")); !os.IsNotExist(e) {
		t.Fatal("out-of-window holiday was marked", e)
	}
}

func TestBelatedRetryOptOutAndBounds(t *testing.T) {
	root := t.TempDir()
	t.Setenv("FESTIVE_HOME", root)
	if e := cli([]string{"enable", "christian-western"}); e != nil {
		t.Fatal(e)
	}
	n := 0
	f := func(title, message string) error {
		n++
		if title != "Belated: Merry Christmas!" {
			t.Fatal(title)
		}
		if n == 1 {
			return errors.New("temporary failure")
		}
		return nil
	}
	if e := cli([]string{"catch-up", "0"}); e != nil {
		t.Fatal(e)
	}
	if e := check(root, date("2027-01-01"), f); e != nil || n != 0 {
		t.Fatal(e, n)
	}
	if e := cli([]string{"catch-up", "7"}); e != nil {
		t.Fatal(e)
	}
	if e := check(root, date("2027-01-01"), f); e == nil || n != 1 {
		t.Fatal(e, n)
	}
	if e := check(root, date("2027-01-01"), f); e != nil || n != 2 {
		t.Fatal(e, n)
	}
	if e := check(root, date("2027-01-01"), f); e != nil || n != 2 {
		t.Fatal(e, n)
	}
	for _, invalid := range []string{"-1", "31", "no"} {
		if e := cli([]string{"catch-up", invalid}); e == nil {
			t.Fatal("accepted", invalid)
		}
	}
	if days, e := catchUpDays(root); e != nil || days != 7 {
		t.Fatal(days, e)
	}
}

func TestBelatedDSTAndLength(t *testing.T) {
	loc, e := time.LoadLocation("America/New_York")
	if e != nil {
		t.Skip("zoneinfo unavailable")
	}
	today := time.Date(2027, 3, 15, 0, 0, 0, 0, loc)
	root := t.TempDir()
	p := Pack{ID: "dst", Name: "Test", Rules: []Rule{{ID: "day", Title: "Hello", Message: "World", Kind: "date", Date: "2027-03-08"}}}
	b, e := json.Marshal(p)
	if e != nil {
		t.Fatal(e)
	}
	if e = writeAtomic(filepath.Join(root, "packs", "dst.json"), b, 0600); e != nil {
		t.Fatal(e)
	}
	if e = saveConfig(root, Config{[]string{"dst"}}); e != nil {
		t.Fatal(e)
	}
	n := 0
	e = check(root, today, func(title, message string) error {
		n++
		if title != "Belated: Hello" || message != "For 2027-03-08: World" {
			t.Fatal(title, message)
		}
		return nil
	})
	if e != nil || n != 1 {
		t.Fatal(e, n)
	}
	title, message := greetingText(Rule{Title: strings.Repeat("é", 63), Message: strings.Repeat("界", 240)}, date("2027-03-08"), today)
	if len([]rune(title)) != 63 || len([]rune(message)) != 240 {
		t.Fatal("bad lengths")
	}
}

func TestBelatedDatedPackAcrossYearAndConcurrentChecks(t *testing.T) {
	root := t.TempDir()
	p := Pack{ID: "year2026", Name: "Test 2026", ValidYear: 2026, Rules: []Rule{{ID: "past", Title: "Old year", Message: "Best wishes", Kind: "date", Date: "2026-12-30"}}}
	future := Pack{ID: "future2027", Name: "Test 2027", ValidYear: 2027, Rules: []Rule{{ID: "future", Title: "Future", Message: "Not yet", Kind: "date", Date: "2027-01-02"}}}
	for _, v := range []Pack{p, future} {
		b, e := json.Marshal(v)
		if e != nil {
			t.Fatal(e)
		}
		if e = writeAtomic(filepath.Join(root, "packs", v.ID+".json"), b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	if e := saveConfig(root, Config{[]string{p.ID, future.ID}}); e != nil {
		t.Fatal(e)
	}
	var n atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if e := check(root, date("2027-01-01"), func(title, message string) error {
				if title != "Belated: Old year" || message != "For 2026-12-30: Best wishes" {
					t.Errorf("unexpected greeting: %s %s", title, message)
				}
				n.Add(1)
				return nil
			}); e != nil {
				t.Error(e)
			}
		}()
	}
	wg.Wait()
	if n.Load() != 1 {
		t.Fatalf("expected exactly one expired-year greeting, got %d", n.Load())
	}
	if e := saveConfig(root, Config{nil}); e != nil {
		t.Fatal(e)
	}
	if e := check(root, date("2027-01-02"), func(string, string) error { n.Add(1); return nil }); e != nil || n.Load() != 1 {
		t.Fatal("disabled calendar delivered", e, n.Load())
	}
}
