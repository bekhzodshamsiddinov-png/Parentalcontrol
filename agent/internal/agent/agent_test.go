package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"qalqon/internal/auth"
	"qalqon/internal/config"
	"qalqon/internal/policy"
	"qalqon/internal/store"
)

func newAgent(t *testing.T) (*Agent, *FakePlatform, *time.Time) {
	t.Helper()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fp := &FakePlatform{Sess: &Session{ID: 1, User: "bola"}}
	a := New(st, fp)
	now := time.Date(2026, 12, 7, 15, 0, 0, 0, time.Local) // dushanba
	a.Now = func() time.Time { return now }
	a.Logf = func(string, ...any) {}
	if err := a.SetPIN("Oila2026"); err != nil {
		t.Fatal(err)
	}
	return a, fp, &now
}

func TestUsageCountingAndLock(t *testing.T) {
	a, fp, now := newAgent(t)
	c := a.Store.Config()
	c.Limits.Bedtime.Enabled = false
	c.Limits.Daily[1] = 2
	if err := a.ApplyConfig(c); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 8; i++ { // 8*15s = 2 daqiqa
		a.tickUsage()
		*now = now.Add(15 * time.Second)
	}
	s := a.Status()
	if s.Used != 2 || !s.Locked || s.Reason != "limit" {
		t.Fatalf("%+v", s)
	}
	// qulflanganda vaqt hisoblanmaydi
	a.tickUsage()
	a.tickUsage()
	a.tickUsage()
	a.tickUsage()
	if a.Status().Used != 2 {
		t.Fatal("must not count while locked")
	}
	// Qulf oynasi (helper) heartbeat yo'q -> sessiya uziladi (ishga tushgandan 60s keyin)
	started = time.Now().Add(-2 * time.Minute)
	a.tickUsage()
	if fp.Disc != 1 {
		t.Fatalf("disconnect expected, got %d", fp.Disc)
	}
	// Heartbeat bo'lsa uzilmaydi
	*now = now.Add(2 * time.Minute)
	a.HandleHelper(HelperReq{Type: "heartbeat", OverlayOK: true}, true)
	a.tickUsage()
	if fp.Disc != 1 {
		t.Fatal("no disconnect with live helper")
	}
	// qulf oynasi surib qo'yilgan (OverlayOK=false) -> uziladi
	*now = now.Add(2 * time.Minute)
	a.HandleHelper(HelperReq{Type: "heartbeat", OverlayOK: false}, true)
	a.HandleHelper(HelperReq{Type: "heartbeat", OverlayOK: false}, true)
	a.tickUsage()
	if fp.Disc != 2 {
		t.Fatalf("hidden overlay must disconnect: %d", fp.Disc)
	}
	// bonus -> ochiladi
	if err := a.AddBonus(15); err != nil {
		t.Fatal(err)
	}
	if a.Status().Locked {
		t.Fatal("bonus should unlock")
	}
}

func TestIdleNotCounted(t *testing.T) {
	a, _, now := newAgent(t)
	for i := 0; i < 8; i++ {
		a.HandleHelper(HelperReq{Type: "heartbeat", Idle: 1300}, true)
		a.tickUsage()
		*now = now.Add(15 * time.Second)
	}
	if a.Status().Used != 0 {
		t.Fatal("idle time counted")
	}
	// untrusted heartbeat idle qiymatini o'zgartira olmaydi
	a2, _, now2 := newAgent(t)
	for i := 0; i < 8; i++ {
		a2.HandleHelper(HelperReq{Type: "heartbeat", Idle: 1300}, false)
		a2.tickUsage()
		*now2 = now2.Add(15 * time.Second)
	}
	if a2.Status().Used != 2 {
		t.Fatalf("untrusted idle must be ignored: %d", a2.Status().Used)
	}
}

func TestProcessKillAndAppLimit(t *testing.T) {
	a, fp, _ := newAgent(t)
	c := a.Store.Config()
	c.Apps.Rules = []config.AppRule{{Name: "Roblox", Match: "robloxplayerbeta.exe", Limit: 0}, {Name: "Telegram", Match: "telegram.exe", Limit: 1}}
	if err := a.ApplyConfig(c); err != nil {
		t.Fatal(err)
	}
	fp.Procs = []policy.Proc{{PID: 10, Name: "robloxplayerbeta.exe", Session: 1}, {PID: 11, Name: "telegram.exe", Session: 1}, {PID: 12, Name: "explorer.exe", Session: 1}}
	a.Status()
	a.tickProcesses()
	if len(fp.Killed) != 1 || fp.Killed[0] != 10 {
		t.Fatalf("killed %v", fp.Killed)
	}
	for i := 0; i < 30; i++ {
		a.tickProcesses()
	}
	if a.Store.State().Usage.Apps["telegram.exe"] != 1 {
		t.Fatalf("app minutes %v", a.Store.State().Usage.Apps)
	}
	a.tickProcesses()
	if len(fp.Killed) != 2 || fp.Killed[1] != 11 {
		t.Fatalf("telegram over limit should be killed: %v", fp.Killed)
	}
	r := a.HandleHelper(HelperReq{Type: "heartbeat"}, true)
	if len(r.Notices) < 2 {
		t.Fatalf("notices %v", r.Notices)
	}
	r2 := a.HandleHelper(HelperReq{Type: "heartbeat", LastSeq: r.Notices[len(r.Notices)-1].Seq}, true)
	if len(r2.Notices) != 0 {
		t.Fatal("seq filtering")
	}
}

func TestRequestsFlow(t *testing.T) {
	a, _, _ := newAgent(t)
	if r := a.HandleHelper(HelperReq{Type: "request", Minutes: 30, Reason: "soxta"}, false); r.Error == "" {
		t.Fatal("untrusted request accepted")
	}
	r := a.HandleHelper(HelperReq{Type: "request", Minutes: 30, Reason: "Uy vazifasi"}, true)
	if r.Error != "" || r.Pending != 1 {
		t.Fatalf("%+v", r)
	}
	if r := a.HandleHelper(HelperReq{Type: "request", Minutes: 500}, true); r.Error == "" {
		t.Fatal("bad minutes accepted")
	}
	id := a.Store.State().Requests[0].ID
	if err := a.AnswerRequest(id, true); err != nil {
		t.Fatal(err)
	}
	if a.Store.State().Usage.Bonus != 30 {
		t.Fatal("bonus not applied")
	}
	if err := a.AnswerRequest(id, true); err == nil {
		t.Fatal("double approve")
	}
}

func TestLoginLockout(t *testing.T) {
	a, _, now := newAgent(t)
	for i := 0; i < 5; i++ {
		if _, _, err := a.Login("wrong-pin"); err == nil {
			t.Fatal("wrong accepted")
		}
	}
	if _, _, err := a.Login("Oila2026"); err != ErrLocked {
		t.Fatalf("must be locked even with right PIN: %v", err)
	}
	// qayta ochilgan store ham bloklangan bo'lishi kerak (diskda saqlangan)
	st2, _ := store.Open(a.Store.Dir())
	if l, _ := st2.State().Guard.Locked(*now); !l {
		t.Fatal("lockout not persisted")
	}
	*now = now.Add(6 * time.Minute)
	tok, _, err := a.Login("Oila2026")
	if err != nil || !a.Sessions.Check(tok, *now) {
		t.Fatal(err)
	}
}

func TestTimeZoneFixedAndPINReset(t *testing.T) {
	st, _ := store.Open(t.TempDir())
	_ = st.UpdateNow(func(s *store.State) { s.TZOffset, s.TZSet = 5*3600, true })
	a := New(st, &FakePlatform{})
	if _, off := a.Now().Zone(); off != 5*3600 {
		t.Fatal("fixed zone not used")
	}
	h, _ := auth.NewHash("Tiklangan-1")
	b, _ := json.Marshal(h)
	os.WriteFile(filepath.Join(st.Dir(), PINResetFile), b, 0o600)
	_ = st.UpdateNow(func(s *store.State) { s.Guard.LockedUntil = time.Now().Add(time.Hour) })
	a.checkPINReset()
	if _, err := a.VerifyPIN("Tiklangan-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(st.Dir(), PINResetFile)); err == nil {
		t.Fatal("reset file must be removed")
	}
}

func TestDNSBlockEventAndNotice(t *testing.T) {
	a, _, _ := newAgent(t)
	a.onDNSBlock("pornhub.com", "adult")
	a.onDNSBlock("pornhub.com", "adult")
	st := a.Store.State()
	n := 0
	for _, e := range st.Events {
		if e.Kind == "web" {
			n++
		}
	}
	if n != 1 || st.Usage.Blocked != 1 {
		t.Fatalf("dedup: %d %d", n, st.Usage.Blocked)
	}
}
