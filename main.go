// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Festive contributors

package main

import (
	"context"
	"embed"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed packs/*.json
var builtins embed.FS

const version = "0.1.4"
const defaultCatchUpDays = 7
const maxCatchUpDays = 30

var validID = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,63}$")

type Rule struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Message string `json:"message"`
	Kind    string `json:"kind"`
	Month   int    `json:"month,omitempty"`
	Day     int    `json:"day,omitempty"`
	Weekday int    `json:"weekday,omitempty"`
	Nth     int    `json:"nth,omitempty"`
	Offset  int    `json:"offset,omitempty"`
	Date    string `json:"date,omitempty"`
}
type Pack struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Source    string `json:"source,omitempty"`
	ValidYear int    `json:"valid_year,omitempty"`
	Rules     []Rule `json:"rules"`
}
type Config struct {
	Enabled []string `json:"enabled"`
}
type Greeting struct {
	PackID string
	Rule   Rule
}

func decode(r io.Reader, target any) error {
	d := json.NewDecoder(io.LimitReader(r, 1<<20))
	d.DisallowUnknownFields()
	if err := d.Decode(target); err != nil {
		return err
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return errors.New("expected exactly one JSON document")
	}
	return nil
}
func validDate(s string) (time.Time, error) { return time.Parse("2006-01-02", s) }
func validate(p Pack) error {
	if !validID.MatchString(p.ID) || strings.TrimSpace(p.Name) == "" || len(p.Rules) == 0 || len(p.Rules) > 366 || (p.ValidYear != 0 && (p.ValidYear < 1583 || p.ValidYear > 9999)) {
		return errors.New("invalid pack metadata")
	}
	seen := map[string]bool{}
	for _, r := range p.Rules {
		if !validID.MatchString(r.ID) || seen[r.ID] || strings.TrimSpace(r.Title) == "" || strings.TrimSpace(r.Message) == "" || len([]rune(r.Title)) > 63 || len([]rune(r.Message)) > 240 || strings.ContainsRune(r.Title, 0) || strings.ContainsRune(r.Message, 0) {
			return fmt.Errorf("invalid greeting %q", r.ID)
		}
		seen[r.ID] = true
		switch r.Kind {
		case "fixed":
			if r.Month < 1 || r.Month > 12 || r.Day < 1 || r.Day > 31 || time.Date(2000, time.Month(r.Month), r.Day, 0, 0, 0, 0, time.UTC).Month() != time.Month(r.Month) {
				return fmt.Errorf("invalid fixed date %s", r.ID)
			}
		case "weekday":
			if r.Month < 1 || r.Month > 12 || r.Weekday < 0 || r.Weekday > 6 || (r.Nth != -1 && (r.Nth < 1 || r.Nth > 5)) {
				return fmt.Errorf("invalid weekday rule %s", r.ID)
			}
		case "easter":
			if r.Offset < -100 || r.Offset > 100 {
				return fmt.Errorf("invalid Easter offset %s", r.ID)
			}
		case "date":
			d, e := validDate(r.Date)
			if e != nil || (p.ValidYear != 0 && d.Year() != p.ValidYear) {
				return fmt.Errorf("invalid dated rule %s", r.ID)
			}
		default:
			return fmt.Errorf("unknown rule kind %q", r.Kind)
		}
	}
	return nil
}

// Gregorian Western computus (Meeus/Jones/Butcher).
func easter(y int) time.Time {
	a, b, c := y%19, y/100, y%100
	d, e := b/4, b%4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	n := h + l - 7*m + 114
	return time.Date(y, time.Month(n/31), n%31+1, 0, 0, 0, 0, time.UTC)
}
func (r Rule) occurs(day time.Time) bool {
	y, m, d := day.Date()
	switch r.Kind {
	case "fixed":
		return int(m) == r.Month && d == r.Day
	case "weekday":
		if int(m) != r.Month || int(day.Weekday()) != r.Weekday {
			return false
		}
		if r.Nth == -1 {
			return day.AddDate(0, 0, 7).Month() != m
		}
		return (d-1)/7+1 == r.Nth
	case "easter":
		for _, yr := range []int{y - 1, y, y + 1} {
			if yr >= 1583 && yr <= 9999 && easter(yr).AddDate(0, 0, r.Offset).Format("2006-01-02") == day.Format("2006-01-02") {
				return true
			}
		}
		return false
	case "date":
		return r.Date == day.Format("2006-01-02")
	}
	return false
}
func rootDir() (string, error) {
	if override := os.Getenv("FESTIVE_HOME"); override != "" {
		return filepath.Abs(override)
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "Festive"), nil
}
func readPack(r io.Reader) (Pack, error) {
	var p Pack
	if e := decode(r, &p); e != nil {
		return p, e
	}
	return p, validate(p)
}
func packs(root string) (map[string]Pack, error) {
	out := map[string]Pack{}
	files, e := builtins.ReadDir("packs")
	if e != nil {
		return nil, e
	}
	for _, f := range files {
		b, e := builtins.Open("packs/" + f.Name())
		if e != nil {
			return nil, e
		}
		p, e := readPack(b)
		b.Close()
		if e != nil {
			return nil, fmt.Errorf("%s: %w", f.Name(), e)
		}
		if _, ok := out[p.ID]; ok {
			return nil, fmt.Errorf("duplicate pack %s", p.ID)
		}
		out[p.ID] = p
	}
	entries, e := os.ReadDir(filepath.Join(root, "packs"))
	if e != nil && !os.IsNotExist(e) {
		return nil, e
	}
	for _, f := range entries {
		if f.IsDir() || filepath.Ext(f.Name()) != ".json" {
			continue
		}
		b, e := os.Open(filepath.Join(root, "packs", f.Name()))
		if e != nil {
			return nil, e
		}
		p, e := readPack(b)
		b.Close()
		if e != nil {
			return nil, fmt.Errorf("%s: %w", f.Name(), e)
		}
		// Local packs may replace built-ins with verified newer calendars.
		if f.Name() != p.ID+".json" {
			return nil, fmt.Errorf("pack filename must match %s.json", p.ID)
		}
		out[p.ID] = p
	}
	return out, nil
}
func loadConfig(root string) (Config, error) {
	var c Config
	f, e := os.Open(filepath.Join(root, "config.json"))
	if os.IsNotExist(e) {
		return c, nil
	}
	if e != nil {
		return c, e
	}
	defer f.Close()
	return c, decode(f, &c)
}
func writeAtomic(path string, data []byte, mode os.FileMode) error {
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".festive-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(data); e == nil {
		e = f.Sync()
	}
	if ee := f.Close(); e == nil {
		e = ee
	}
	if e != nil {
		return e
	}
	if e = os.Chmod(f.Name(), mode); e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}
func saveConfig(root string, c Config) error {
	sort.Strings(c.Enabled)
	b, e := json.MarshalIndent(c, "", "  ")
	if e != nil {
		return e
	}
	return writeAtomic(filepath.Join(root, "config.json"), append(b, '\n'), 0600)
}
func matching(all map[string]Pack, c Config, day time.Time) ([]Greeting, error) {
	var out []Greeting
	seen := map[string]bool{}
	for _, id := range c.Enabled {
		if seen[id] {
			continue
		}
		seen[id] = true
		p, ok := all[id]
		if !ok {
			return nil, fmt.Errorf("enabled pack unavailable: %s", id)
		}
		if p.ValidYear != 0 && p.ValidYear != day.Year() {
			continue
		}
		for _, r := range p.Rules {
			if r.occurs(day) {
				out = append(out, Greeting{id, r})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PackID+"/"+out[i].Rule.ID < out[j].PackID+"/"+out[j].Rule.ID })
	return out, nil
}

type Notifier func(title, message string) error

func deliver(root string, day time.Time, greetings []Greeting, notify Notifier) error {
	return deliverOccurrence(root, day, day, greetings, notify)
}

// Keep the on-disk marker keyed to the original holiday date, never the
// catch-up date. Earlier releases and simultaneous checkers therefore use
// the same claim and cannot repeat a previously delivered greeting.
func deliverOccurrence(root string, occasion, today time.Time, greetings []Greeting, notify Notifier) error {
	dir := filepath.Join(root, "sent", occasion.Format("2006-01-02"))
	if len(greetings) == 0 {
		return nil
	}
	if e := os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	var errs []error
	for _, g := range greetings {
		packDir := filepath.Join(dir, g.PackID)
		if e := os.MkdirAll(packDir, 0700); e != nil {
			errs = append(errs, e)
			continue
		}
		path := filepath.Join(packDir, g.Rule.ID)
		f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if os.IsExist(e) {
			continue
		}
		if e != nil {
			errs = append(errs, e)
			continue
		}
		if e = f.Close(); e != nil {
			os.Remove(path)
			errs = append(errs, e)
			continue
		}
		title, message := greetingText(g.Rule, occasion, today)
		if e = notify(title, message); e != nil {
			os.Remove(path)
			errs = append(errs, e)
		}
	}
	return errors.Join(errs...)
}

// Work with calendar dates rather than 24-hour intervals. DST changes and
// a New Year's rollover must not shorten or extend the catch-up window.
func calendarDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func truncateGreeting(text string, size int) string {
	runes := []rune(text)
	if len(runes) <= size {
		return text
	}
	return string(runes[:size-1]) + "…"
}

func greetingText(r Rule, occasion, today time.Time) (string, string) {
	if !calendarDay(occasion).Before(calendarDay(today)) {
		return r.Title, r.Message
	}
	// Preserve the actual message, but make its original date explicit.
	// Match the existing pack limits for native notification compatibility.
	return truncateGreeting("Belated: "+r.Title, 63),
		truncateGreeting("For "+occasion.Format("2006-01-02")+": "+r.Message, 240)
}

// Separate preference file leaves config.json compatible with 0.1.3.
func catchUpDays(root string) (int, error) {
	data, e := os.ReadFile(filepath.Join(root, "catch-up-days"))
	if os.IsNotExist(e) {
		return defaultCatchUpDays, nil
	}
	if e != nil {
		return 0, e
	}
	n, e := strconv.Atoi(strings.TrimSpace(string(data)))
	if e != nil || n < 0 || n > maxCatchUpDays {
		return 0, fmt.Errorf("catch-up days must be 0–%d", maxCatchUpDays)
	}
	return n, nil
}

func check(root string, day time.Time, notify Notifier) error {
	p, e := packs(root)
	if e != nil {
		return e
	}
	c, e := loadConfig(root)
	if e != nil {
		return e
	}
	days, e := catchUpDays(root)
	if e != nil {
		return e
	}
	today := calendarDay(day)
	// Today's greetings take priority. Look back only the configured
	// number of calendar days in currently enabled packs, newest first.
	var errs []error
	for age := 0; age <= days; age++ {
		occasion := today.AddDate(0, 0, -age)
		g, e := matching(p, c, occasion)
		if e != nil {
			return errors.Join(append(errs, e)...)
		}
		if e = deliverOccurrence(root, occasion, today, g, notify); e != nil {
			errs = append(errs, e)
		}
	}
	return errors.Join(errs...)
}
func runCommand(name string, args []string, env []string) error {
	return runCommandAccept(name, args, env, nil)
}

// accept handles documented nonzero exit codes for UI actions, not faults.
func runCommandAccept(name string, args []string, env []string, accept func(int, string) bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	hideWindow(cmd)
	if env != nil {
		cmd.Env = append(os.Environ(), env...)
	}
	b, e := cmd.CombinedOutput()
	if e != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("%s: %w", name, ctx.Err())
		}
		var exit *exec.ExitError
		if accept != nil && errors.As(e, &exit) && accept(exit.ExitCode(), strings.TrimSpace(string(b))) {
			return nil
		}
		return fmt.Errorf("%s: %w: %s", name, e, strings.TrimSpace(string(b)))
	}
	return nil
}

// Prefer the desktop's regular notification service. Minimalist desktops
// like labwc may have GTK dialogs but no freedesktop notification daemon.
func notifyUnix(title, message string) error {
	// Freedesktop bodies can interpret XML markup; render user text literally.
	var escaped strings.Builder
	xml.EscapeText(&escaped, []byte(message))
	primary := runCommand("notify-send", []string{"--app-name=Festive", "--", title, escaped.String()}, nil)
	if primary == nil {
		return nil
	}
	popup := runCommandAccept("zenity", []string{"--info", "--no-markup", "--timeout=20", "--title=Festive", "--text=" + title + "\n\n" + message}, nil,
		func(code int, output string) bool {
			// Auto-dismiss (5), or a quiet window close (1), means the dialog
			// was presented. An explicit error still permits retry.
			return code == 5 || (code == 1 && output == "")
		})
	if popup == nil {
		return nil
	}
	return errors.Join(primary, popup)
}
func notify(title, message string) error {
	switch runtime.GOOS {
	case "linux", "freebsd", "openbsd", "netbsd", "dragonfly":
		return notifyUnix(title, message)
	case "darwin":
		return runCommand("/usr/bin/osascript", []string{"-e", "on run argv", "-e", "display notification (item 2 of argv) with title (item 1 of argv)", "-e", "end run", title, message}, nil)
	case "windows":
		return runCommand("powershell.exe", []string{"-NoProfile", "-NonInteractive", "-Command", `$ErrorActionPreference='Stop'; Add-Type -AssemblyName System.Windows.Forms; Add-Type -AssemblyName System.Drawing; $n=New-Object System.Windows.Forms.NotifyIcon; try {$n.Icon=[System.Drawing.SystemIcons]::Information; $n.Visible=$true; $n.ShowBalloonTip(10000,$env:FESTIVE_TITLE,$env:FESTIVE_MESSAGE,[System.Windows.Forms.ToolTipIcon]::Info); $until=(Get-Date).AddSeconds(12); while((Get-Date) -lt $until){[System.Windows.Forms.Application]::DoEvents(); Start-Sleep -Milliseconds 100}} finally {$n.Dispose()}`}, []string{"FESTIVE_TITLE=" + title, "FESTIVE_MESSAGE=" + message})
	}
	return errors.New("desktop notifications unavailable on this OS")
}
func startupPath() (string, error) {
	h, e := os.UserHomeDir()
	if e != nil {
		return "", e
	}
	switch runtime.GOOS {
	case "linux", "freebsd", "openbsd", "netbsd", "dragonfly":
		base, e := os.UserConfigDir()
		if e != nil {
			return "", e
		}
		return filepath.Join(base, "autostart", "festive.desktop"), nil
	case "darwin":
		return filepath.Join(h, "Library", "LaunchAgents", "org.festive.greetings.plist"), nil
	case "windows":
		base := os.Getenv("APPDATA")
		if base == "" {
			return "", errors.New("APPDATA not set")
		}
		return filepath.Join(base, "Microsoft", "Windows", "Start Menu", "Programs", "Startup", "Festive.lnk"), nil
	}
	return "", errors.New("unsupported OS")
}
func desktopQuote(s string) string {
	// Exec quoting and desktop-file string escaping; percent is a field code.
	s = strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "$", "\\$", "`", "\\`", "%", "%%").Replace(s)
	return "\"" + strings.ReplaceAll(s, "\\", "\\\\") + "\""
}
func xmlText(s string) string {
	var b strings.Builder
	xml.EscapeText(&b, []byte(s))
	return b.String()
}
func startupInstall(root string, args []string) error {
	if os.Getenv("FESTIVE_HOME") != "" {
		return errors.New("unset FESTIVE_HOME before installing startup")
	}
	path, e := startupPath()
	if e != nil {
		return e
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	exe, e = filepath.Abs(exe)
	if e != nil {
		return e
	}
	if strings.ContainsAny(exe, "\r\n") {
		return errors.New("unsupported newline in executable path")
	}
	if len(args) > 0 && !isUnixDesktop() {
		return errors.New("startup options are only available on Linux/BSD")
	}
	if isUnixDesktop() {
		hook := ""
		switch {
		case len(args) == 0:
			hook, e = detectLabwcAutostart()
			if e != nil {
				return e
			}
			// An upgrade from a different desktop must also update the
			// already-registered native Labwc hook, if one exists.
			if hook == "" {
				hook, e = readHookRecord(root)
				if e != nil {
					return e
				}
			}
		case len(args) == 1 && args[0] == "--xdg":
			if e = removeLabwcHook(root); e != nil {
				return e
			}
		case len(args) == 2 && args[0] == "--labwc-autostart":
			hook = args[1]
		default:
			return errors.New("usage: install [--xdg | --labwc-autostart PATH]")
		}
		if hook != "" {
			if e = installLabwcHook(root, hook, exe); e != nil {
				return e
			}
		}
	}
	switch runtime.GOOS {
	case "linux", "freebsd", "openbsd", "netbsd", "dragonfly":
		if e := writeAtomic(path, []byte("[Desktop Entry]\nType=Application\nName=Festive\nComment=Holiday greetings\nExec="+desktopQuote(exe)+" autostart\nTerminal=false\nX-GNOME-Autostart-enabled=true\n"), 0600); e != nil {
			return e
		}
		warnRefreshXDG()
		return nil
	case "darwin":
		plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict><key>Label</key><string>org.festive.greetings</string><key>ProgramArguments</key><array><string>` + xmlText(exe) + `</string><string>scheduled-check</string></array><key>RunAtLoad</key><true/><key>StartInterval</key><integer>60</integer><key>LimitLoadToSessionType</key><string>Aqua</string></dict></plist>`
		return writeAtomic(path, []byte(plist), 0600)
	case "windows":
		bg := filepath.Join(filepath.Dir(exe), "festive-background.exe")
		if _, e := os.Stat(bg); e != nil {
			return errors.New("keep festive-background.exe beside festive.exe")
		}
		if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
			return e
		}
		return runCommand("powershell.exe", []string{"-NoProfile", "-NonInteractive", "-Command", `$ErrorActionPreference='Stop'; $s=(New-Object -ComObject WScript.Shell).CreateShortcut($env:FESTIVE_LINK); $s.TargetPath=$env:FESTIVE_EXE; $s.Arguments='autostart'; $s.WorkingDirectory=Split-Path -Parent $env:FESTIVE_EXE; $s.Save()`}, []string{"FESTIVE_LINK=" + path, "FESTIVE_EXE=" + bg})
	}
	return errors.New("unsupported OS")
}
func installed() bool {
	p, e := startupPath()
	if e != nil {
		return false
	}
	_, e = os.Stat(p)
	return e == nil
}
func startupRemove(root string) error {
	if isUnixDesktop() {
		if e := removeLabwcHook(root); e != nil {
			return e
		}
	}
	p, e := startupPath()
	if e != nil {
		return e
	}
	e = os.Remove(p)
	if e != nil && !os.IsNotExist(e) {
		return e
	}
	if isUnixDesktop() {
		warnRefreshXDG()
	}
	return nil
}
func usage() {
	fmt.Print(`Festive ` + version + ` — little greetings for meaningful days.
  packs                     List calendar packs and enabled status
  enable PACK [PACK ...]    Opt in to calendars
  disable PACK [PACK ...]   Opt out of calendars
  import FILE.json          Copy an editable calendar pack
  preview [YYYY-MM-DD]      Preview greetings, no notifications or state changes
  test                      Send a sample desktop notification
  check                     Deliver today's and recent unsent greetings
  catch-up [DAYS]           Show or set missed-day window (0–30; default 7)
  install                   Enable automatic greetings at next desktop login
  install --xdg             Use only XDG desktop startup (Linux/BSD)
  install --labwc-autostart PATH  Use an existing Labwc startup script
  uninstall                 Disable automatic greetings; preserve preferences
  daemon                    Run foreground checker every minute (Ctrl+C to stop)
  status                    Print data location and startup state
  version                   Print version
`)
}
func cli(args []string) error {
	if len(args) == 0 {
		usage()
		return nil
	}
	root, e := rootDir()
	if e != nil {
		return e
	}
	cmd, args := args[0], args[1:]
	switch cmd {
	case "version":
		fmt.Println(version)
		return nil
	case "help", "--help", "-h":
		usage()
		return nil
	case "catch-up":
		if len(args) > 1 {
			return errors.New("catch-up takes at most one number of days")
		}
		if len(args) == 1 {
			n, e := strconv.Atoi(args[0])
			if e != nil || n < 0 || n > maxCatchUpDays {
				return fmt.Errorf("catch-up days must be 0–%d (0 disables belated greetings)", maxCatchUpDays)
			}
			if e = writeAtomic(filepath.Join(root, "catch-up-days"), []byte(strconv.Itoa(n)+"\n"), 0600); e != nil {
				return e
			}
		}
		n, e := catchUpDays(root)
		if e != nil {
			return e
		}
		fmt.Printf("Belated greeting window: %d days (0 = off)\n", n)
		return nil
	case "status":
		fmt.Printf("Data: %s\nStartup installed: %t\n", root, installed())
		days, e := catchUpDays(root)
		if e != nil {
			return e
		}
		fmt.Printf("Belated greeting window: %d days (0 = off)\n", days)
		if isUnixDesktop() {
			p, e := readHookRecord(root)
			if e != nil {
				return e
			}
			if p != "" {
				fmt.Println("Labwc startup hook:", p)
			}
		}
		return nil
	case "packs", "enable", "disable", "preview":
		p, e := packs(root)
		if e != nil {
			return e
		}
		c, e := loadConfig(root)
		if e != nil {
			return e
		}
		if cmd == "packs" {
			ids := make([]string, 0, len(p))
			for id := range p {
				ids = append(ids, id)
			}
			sort.Strings(ids)
			for _, id := range ids {
				enabled := "off"
				for _, v := range c.Enabled {
					if v == id {
						enabled = "on"
					}
				}
				note := ""
				if p[id].ValidYear != 0 {
					note = fmt.Sprintf(" (dates: %d only)", p[id].ValidYear)
				}
				fmt.Printf("%-24s [%s] %s%s\n", id, enabled, p[id].Name, note)
			}
			return nil
		}
		if cmd == "preview" {
			day := time.Now()
			if len(args) > 1 {
				return errors.New("preview takes at most one date")
			}
			if len(args) == 1 {
				day, e = validDate(args[0])
				if e != nil {
					return e
				}
			}
			g, e := matching(p, c, day)
			if e != nil {
				return e
			}
			for _, id := range c.Enabled {
				if p[id].ValidYear != 0 && p[id].ValidYear != day.Year() {
					fmt.Fprintf(os.Stderr, "Calendar %s has no dates for %d; update its pack.\n", id, day.Year())
				}
			}
			if len(g) == 0 {
				fmt.Println("No enabled greetings for", day.Format("2006-01-02"))
			}
			for _, v := range g {
				fmt.Printf("%s: %s\n", v.Rule.Title, v.Rule.Message)
			}
			return nil
		}
		if len(args) == 0 {
			return errors.New("specify at least one pack ID; use packs to list them")
		}
		set := map[string]bool{}
		for _, id := range c.Enabled {
			set[id] = true
		}
		for _, id := range args {
			if cmd == "enable" {
				if _, ok := p[id]; !ok {
					return fmt.Errorf("unknown pack %s", id)
				}
				set[id] = true
			} else {
				delete(set, id)
			}
		}
		c.Enabled = nil
		for id := range set {
			c.Enabled = append(c.Enabled, id)
		}
		if e := saveConfig(root, c); e != nil {
			return e
		}
		fmt.Println("Saved calendar preferences.")
		return nil
	case "import":
		if len(args) != 1 {
			return errors.New("import requires one JSON pack filename")
		}
		f, e := os.Open(args[0])
		if e != nil {
			return e
		}
		p, e := readPack(f)
		f.Close()
		if e != nil {
			return e
		}
		b, e := json.MarshalIndent(p, "", "  ")
		if e != nil {
			return e
		}
		if e = writeAtomic(filepath.Join(root, "packs", p.ID+".json"), append(b, '\n'), 0600); e != nil {
			return e
		}
		fmt.Println("Imported", p.ID, "(enable it separately)")
		return nil
	case "test":
		return notify("Hello from Festive!", "May today bring you something worth celebrating.")
	case "check":
		return check(root, time.Now(), notify)
	case "scheduled-check":
		if !installed() {
			return nil
		}
		return check(root, time.Now(), notify)
	case "install":
		if e := startupInstall(root, args); e != nil {
			return e
		}
		fmt.Println("Startup enabled. Automatic greetings begin at your next desktop login. Run test to check notifications now.")
		return nil
	case "uninstall":
		if e := startupRemove(root); e != nil {
			return e
		}
		fmt.Println("Startup disabled. Preferences preserved.")
		return nil
	case "daemon", "autostart":
		if cmd == "autostart" {
			release, ok, e := acquireAutoLock(root)
			if e != nil {
				return e
			}
			if !ok {
				return nil
			}
			defer release()
		}
		for {
			if cmd == "autostart" && (!installed() || !autostartSessionAlive()) {
				return nil
			}
			if e := check(root, time.Now(), notify); e != nil {
				fmt.Fprintln(os.Stderr, e)
			}
			time.Sleep(time.Minute)
		}
	default:
		return fmt.Errorf("unknown command %q (try help)", cmd)
	}
}
func main() {
	if e := cli(os.Args[1:]); e != nil {
		fmt.Fprintln(os.Stderr, "Festive:", e)
		os.Exit(1)
	}
}
