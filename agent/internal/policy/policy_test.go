package policy

import (
	"testing"
	"time"

	"qalqon/internal/config"
	"qalqon/internal/store"
)

func at(wd time.Weekday, hh, mm int) time.Time {
	// 2026-12-06 — yakshanba
	d := time.Date(2026, 12, 6, hh, mm, 0, 0, time.Local)
	return d.AddDate(0, 0, int(wd))
}

func TestBedtimeOvernight(t *testing.T) {
	b := config.Bedtime{Enabled: true, Start: "22:00", End: "07:00"}
	for _, c := range []struct {
		h, m int
		in   bool
	}{{21, 59, false}, {22, 0, true}, {23, 30, true}, {0, 0, true}, {6, 59, true}, {7, 0, false}, {12, 0, false}} {
		in, _ := InBedtime(b, at(1, c.h, c.m))
		if in != c.in {
			t.Errorf("%02d:%02d in=%v want %v", c.h, c.m, in, c.in)
		}
	}
	_, d := InBedtime(b, at(1, 21, 50))
	if d != 10 {
		t.Fatal(d)
	}
	b2 := config.Bedtime{Enabled: true, Start: "13:00", End: "15:00"}
	if in, _ := InBedtime(b2, at(1, 14, 0)); !in {
		t.Fatal("same-day window")
	}
	if in, _ := InBedtime(b2, at(1, 15, 0)); in {
		t.Fatal("same-day end")
	}
}

func TestEvaluateLimit(t *testing.T) {
	c := config.Default()
	c.Limits.Bedtime.Enabled = false
	c.Limits.Daily[1] = 60
	now := at(1, 15, 0)
	s := Evaluate(c, store.DayUsage{Minutes: 30}, now)
	if s.Locked || s.Remaining != 30 || s.Warn {
		t.Fatalf("%+v", s)
	}
	s = Evaluate(c, store.DayUsage{Minutes: 57}, now)
	if s.Locked || !s.Warn {
		t.Fatalf("warn %+v", s)
	}
	s = Evaluate(c, store.DayUsage{Minutes: 60}, now)
	if !s.Locked || s.Reason != "limit" {
		t.Fatalf("%+v", s)
	}
	s = Evaluate(c, store.DayUsage{Minutes: 60, Bonus: 15}, now)
	if s.Locked || s.Remaining != 15 {
		t.Fatalf("bonus %+v", s)
	}
	c.Limits.Daily[1] = Unlimited
	if s = Evaluate(c, store.DayUsage{Minutes: 900}, now); s.Locked || s.Remaining != -1 {
		t.Fatalf("unlimited %+v", s)
	}
	c.Limits.Enabled = false
	c.Limits.Daily[1] = 0
	if s = Evaluate(c, store.DayUsage{Minutes: 900}, now); s.Locked {
		t.Fatal("disabled limits")
	}
	c.Paused = true
	if s = Evaluate(c, store.DayUsage{}, now); !s.Locked || s.Reason != "paused" {
		t.Fatal("paused")
	}
}

func TestEvaluateBedtime(t *testing.T) {
	c := config.Default()
	s := Evaluate(c, store.DayUsage{}, at(2, 23, 0))
	if !s.Locked || s.Reason != "bedtime" || s.Until != "07:00" {
		t.Fatalf("%+v", s)
	}
	s = Evaluate(c, store.DayUsage{}, at(2, 21, 57))
	if s.Locked || !s.Warn {
		t.Fatalf("%+v", s)
	}
}

func TestJudgeProcess(t *testing.T) {
	c := config.Default()
	c.Apps.Rules = []config.AppRule{
		{Name: "Telegram", Match: "telegram.exe", Limit: 30},
		{Name: "Chrome", Match: "chrome.exe", Limit: 0},
		{Name: "Steam o'yinlari", Match: `\steamapps\`, Limit: 0},
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	u := store.DayUsage{Apps: map[string]int{"telegram.exe": 10}}
	p := func(n, path string) Proc { return Proc{Name: n, Path: path, Session: 1} }
	if v := JudgeProcess(c, u, false, p("telegram.exe", "")); v.Kill || v.Count != "telegram.exe" {
		t.Fatalf("%+v", v)
	}
	u.Apps["telegram.exe"] = 30
	if v := JudgeProcess(c, u, false, p("telegram.exe", "")); !v.Kill {
		t.Fatal("over limit")
	}
	if v := JudgeProcess(c, u, false, p("chrome.exe", "")); !v.Kill {
		t.Fatal("blocked")
	}
	if v := JudgeProcess(c, u, false, p("hl2.exe", `d:\steam\steamapps\common\portal\hl2.exe`)); !v.Kill {
		t.Fatal("path rule")
	}
	if v := JudgeProcess(c, u, false, p("roblox.exe", `c:\users\a\appdata\local\roblox\versions\v1\roblox.exe`)); v.Kill {
		t.Fatal("games not blocked by default when unlocked")
	}
	if v := JudgeProcess(c, u, true, p("robloxplayerbeta.exe", "")); !v.Kill {
		t.Fatal("games killed while locked")
	}
	c.Apps.BlockGames = true
	if v := JudgeProcess(c, u, false, p("renamed.exe", `c:\users\a\appdata\local\roblox\versions\v1\renamed.exe`)); !v.Kill {
		t.Fatal("renamed game by path")
	}
	if v := JudgeProcess(c, u, true, p("explorer.exe", "")); v.Kill {
		t.Fatal("never kill explorer")
	}
	sys := p("steam.exe", "")
	sys.Session = 0
	if v := JudgeProcess(c, u, true, sys); v.Kill {
		t.Fatal("session 0 untouched")
	}
	if v := JudgeProcess(c, u, true, p("svchost.exe", `c:\users\bola\appdata\local\roblox\versions\v1\svchost.exe`)); !v.Kill {
		t.Fatal("game renamed to svchost.exe outside Windows dir must be killed")
	}
	if config.IsProtectedProcess("svchost.exe", `c:\windows\tasks\svchost.exe`) || !config.IsProtectedProcess("explorer.exe", `c:\windows\explorer.exe`) {
		t.Fatal("svchost in child-writable C:/Windows/Tasks must not be trusted")
	}
	if v := JudgeProcess(c, u, true, p("svchost.exe", `c:\windows\system32\svchost.exe`)); v.Kill {
		t.Fatal("real svchost must never be killed")
	}
	if v := JudgeProcess(c, u, false, p("opera.exe", `c:\users\b\appdata\local\programs\opera\opera.exe`)); !v.Kill {
		t.Fatal("unmanaged browser")
	}
	if v := JudgeProcess(c, u, false, p("firefox.exe", `c:\users\b\desktop\tor browser\browser\firefox.exe`)); !v.Kill {
		t.Fatal("tor browser by path")
	}
	if v := JudgeProcess(c, u, false, p("firefox.exe", `c:\program files\mozilla firefox\firefox.exe`)); v.Kill {
		t.Fatal("normal firefox allowed")
	}
	if v := JudgeProcess(c, u, true, p("taskmgr.exe", "")); !v.Kill {
		t.Fatal("taskmgr during lock")
	}
	if v := JudgeProcess(c, u, false, p("taskmgr.exe", "")); v.Kill {
		t.Fatal("taskmgr ok when unlocked")
	}
}
