package auth

import (
	"testing"
	"time"
)

func TestHashVerify(t *testing.T) {
	h, err := NewHash("ota2026!")
	if err != nil {
		t.Fatal(err)
	}
	if !h.Verify("ota2026!") || h.Verify("ota2026") || h.Verify("") {
		t.Fatal("verify mismatch")
	}
	h2, _ := NewHash("ota2026!")
	if h.Salt == h2.Salt || h.Hash == h2.Hash {
		t.Fatal("salt must be random")
	}
	if (Hash{}).Verify("x") {
		t.Fatal("empty hash must not verify")
	}
	bad := h
	bad.Iter = 1
	if bad.Verify("ota2026!") {
		t.Fatal("tampered iter must fail")
	}
}

func TestValidatePIN(t *testing.T) {
	for _, p := range []string{"", "12345", "123456", "000000", "aaaaaaa"} {
		if ValidatePIN(p) == nil {
			t.Errorf("%q should be rejected", p)
		}
	}
	for _, p := range []string{"482915", "Oila-2026", "salom dunyo"} {
		if err := ValidatePIN(p); err != nil {
			t.Errorf("%q: %v", p, err)
		}
	}
}

func TestGuardLockout(t *testing.T) {
	var g Guard
	now := time.Unix(1_000_000, 0)
	for i := 0; i < 4; i++ {
		g.Fail(now)
		if l, _ := g.Locked(now); l {
			t.Fatal("locked too early")
		}
	}
	g.Fail(now)
	l, d := g.Locked(now)
	if !l || d != 5*time.Minute {
		t.Fatalf("want 5m lock, got %v %v", l, d)
	}
	now = now.Add(6 * time.Minute)
	for i := 0; i < 5; i++ {
		g.Fail(now)
	}
	if _, d := g.Locked(now); d != 10*time.Minute {
		t.Fatalf("want 10m (doubling), got %v", d)
	}
	g.Level = 40
	g.Failures = 4
	g.Fail(now)
	if _, d := g.Locked(now); d != MaxLockout || MaxLockout > time.Hour {
		t.Fatalf("cap: %v", d)
	}
	g.Success()
	if l, _ := g.Locked(now); l || g.Level != 0 {
		t.Fatal("success must reset")
	}
}

func TestSessions(t *testing.T) {
	s := NewSessions()
	now := time.Unix(1_000_000, 0)
	tok, _ := s.Create(now)
	if !s.Check(tok, now.Add(time.Minute)) {
		t.Fatal("valid token rejected")
	}
	if s.Check(tok+"x", now) || s.Check("", now) {
		t.Fatal("bad token accepted")
	}
	if s.Check(tok, now.Add(time.Minute+SessionTTL+time.Second)) {
		t.Fatal("expired token accepted")
	}
	tok3, _ := s.Create(now)
	for i := 1; i <= 25; i++ { // har 2.5 daqiqada faol, lekin 1 soatdan keyin baribir tugaydi
		ok := s.Check(tok3, now.Add(time.Duration(i)*150*time.Second))
		if ok != (i*150 <= 3600) {
			t.Fatalf("absolute expiry at %ds: %v", i*150, ok)
		}
	}
	tok2, _ := s.Create(now)
	s.Revoke(tok2)
	if s.Check(tok2, now) {
		t.Fatal("revoked accepted")
	}
	for i := 0; i < MaxSessions+5; i++ {
		s.Create(now)
	}
	if len(s.m) > MaxSessions {
		t.Fatal("session cap")
	}
}
