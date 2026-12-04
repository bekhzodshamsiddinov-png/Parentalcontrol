package store

import (
	"fmt"
	"os"
	"runtime"
	"path/filepath"
	"testing"
	"time"

	"qalqon/internal/config"
)

func TestPersist(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	c := s.Config()
	c.ChildName = "Aziz"
	c.Web.Block = []string{"Example.COM"}
	if err := s.SetConfig(c); err != nil {
		t.Fatal(err)
	}
	s.Update(func(st *State) { RollDay(st, "2026-12-04"); st.Usage.Minutes = 42 })
	if err := s.Flush(); err != nil {
		t.Fatal(err)
	}
	s2, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s2.Config().ChildName != "Aziz" || s2.Config().Web.Block[0] != "example.com" || s2.State().Usage.Minutes != 42 {
		t.Fatal("not persisted")
	}
	fi, _ := os.Stat(filepath.Join(dir, "state.json"))
	if runtime.GOOS != "windows" && fi.Mode().Perm()&0o077 != 0 {
		t.Fatalf("state.json perms too open: %v", fi.Mode())
	}
}

func TestInvalidConfigRejected(t *testing.T) {
	s, _ := Open(t.TempDir())
	c := s.Config()
	c.Limits.Daily[0] = -5
	if s.SetConfig(c) == nil {
		t.Fatal("must reject")
	}
	if s.Config().Limits.Daily[0] == -5 {
		t.Fatal("must not apply")
	}
}

func TestConfigIsCopy(t *testing.T) {
	s, _ := Open(t.TempDir())
	c := s.Config()
	c.Web.Categories[config.CatGames] = true
	if s.Config().Web.Categories[config.CatGames] {
		t.Fatal("config map leaked")
	}
}

func TestRollDayAndRequests(t *testing.T) {
	var st State
	RollDay(&st, "2026-12-03")
	st.Usage.Minutes = 50
	now := time.Now()
	for i := 0; i < 3; i++ {
		if _, err := AddRequest(&st, now, 15, "x"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := AddRequest(&st, now, 15, "x"); err == nil {
		t.Fatal("4th pending should fail")
	}
	RollDay(&st, "2026-12-02") // orqaga — e'tiborsiz
	if st.Usage.Minutes != 50 {
		t.Fatal("backward date must not reset usage")
	}
	RollDay(&st, "2026-12-04")
	if st.Usage.Minutes != 0 || len(st.History) != 1 || st.History[0].Minutes != 50 {
		t.Fatal("roll failed")
	}
	if st.Requests[0].Status != "expired" {
		t.Fatal("pending should expire")
	}
}

func TestEventDedup(t *testing.T) {
	s, _ := Open(t.TempDir())
	now := time.Now()
	if !s.AddEvent(now, "web", "tiktok.com", "social") {
		t.Fatal()
	}
	if s.AddEvent(now.Add(10*time.Second), "web", "tiktok.com", "social") {
		t.Fatal("dup within 60s")
	}
	if !s.AddEvent(now.Add(61*time.Second), "web", "tiktok.com", "social") {
		t.Fatal()
	}
	if s.AddEvent(now.Add(70*time.Second), "web", "random123.tiktok.com", "social") {
		t.Fatal("subdomain flood must dedup by base domain")
	}
	s.AddEvent(now, "tamper", "muhim", "")
	for i := 0; i < 500; i++ {
		s.AddEvent(now, "system", "x", "")
	}
	for i := 0; i < 100; i++ {
		s.AddEvent(now.Add(time.Duration(i)*time.Hour), "web", fmt.Sprintf("d%d.com", i), "")
	}
	if BaseDomain("a.b.example.co.uz") != "example.co.uz" || BaseDomain("x.tiktok.com") != "tiktok.com" {
		t.Fatal("basedomain")
	}
	if len(s.State().Events) > maxEvents {
		t.Fatal("cap")
	}
}

func TestCorruptConfig(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "config.json"), []byte("{bad"), 0o600)
	if _, err := Open(dir); err == nil {
		t.Fatal("should error")
	}
}
