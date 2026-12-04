// Package agent — barcha qismlarni bog'laydigan asosiy xizmat mantig'i (platformadan mustaqil).
package agent

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"qalqon/internal/auth"
	"qalqon/internal/config"
	"qalqon/internal/dnsserver"
	"qalqon/internal/filter"
	"qalqon/internal/policy"
	"qalqon/internal/store"
)

// Session — faol foydalanuvchi sessiyasi.
type Session struct {
	ID           uint32
	User         string
	IsAdmin      bool // administrator hisobi (odatda ota-ona) — cheklovlar qo'llanmaydi
	ScreenLocked bool // Windows ekrani qulflangan (Win+L) — xizmat tomonidan aniqlanadi
}

// Platform — OSga bog'liq amallar (Windows yoki test uchun soxta).
type Platform interface {
	Enforce(c config.Config) []string // ogohlantirishlar ro'yxatini qaytaradi
	Processes() ([]policy.Proc, error)
	Kill(pid uint32) error
	ActiveSession() (Session, bool)
	EnsureHelper(sessionID uint32)
	Disconnect(sessionID uint32) error
	FlushDNS()
}

type Notice struct {
	Seq  uint64 `json:"seq"`
	Text string `json:"text"`
	Kind string `json:"kind"`
}

type Agent struct {
	Store    *store.Store
	DNS      *dnsserver.Server
	Up       *dnsserver.DoH
	Plat     Platform
	Sessions *auth.Sessions
	Now      func() time.Time
	Logf     func(string, ...any)

	mu            sync.Mutex
	warnings      []string
	lastBeat      time.Time
	lastIdle      int
	badOverlay    int
	lockedSince   time.Time
	activeSec     int
	appSec        map[string]int
	notices       []Notice
	seq           uint64
	lastDisc      time.Time
	lastStatus    policy.Status
	loginMu       sync.Mutex
	stop          chan struct{}
	wg            sync.WaitGroup
	UninstallFunc func() error
}

func New(st *store.Store, plat Platform) *Agent {
	c := st.Config()
	up := dnsserver.NewDoH(c.Web.Upstream)
	a := &Agent{
		Store: st, Up: up, Plat: plat, Sessions: auth.NewSessions(),
		Logf: log.Printf, appSec: map[string]int{}, stop: make(chan struct{}),
	}
	// Vaqt o'rnatishdagi qat'iy mintaqada hisoblanadi (bola mintaqani o'zgartirib limitni aylanib o'ta olmaydi).
	s0 := st.State()
	if !s0.TZSet {
		_, off := time.Now().Zone()
		_ = st.UpdateNow(func(s *store.State) { s.TZOffset, s.TZSet = off, true })
		s0.TZOffset = off
	}
	zone := time.FixedZone("Qalqon", s0.TZOffset)
	a.Now = func() time.Time { return time.Now().In(zone) }
	a.DNS = dnsserver.New(filter.New(c), up)
	a.DNS.OnBlock = a.onDNSBlock
	return a
}

func (a *Agent) onDNSBlock(domain, cat string) {
	if a.Store.AddEvent(a.Now(), "web", domain, cat) {
		a.notify("Sayt bloklandi: "+domain, "web")
	}
}

func (a *Agent) notify(text, kind string) {
	a.mu.Lock()
	a.seq++
	a.notices = append(a.notices, Notice{Seq: a.seq, Text: text, Kind: kind})
	if len(a.notices) > 20 {
		a.notices = a.notices[len(a.notices)-20:]
	}
	a.mu.Unlock()
}

func today(t time.Time) string { return t.Format("2006-01-02") }

// Status — joriy holat (kun almashinuvini ham hisobga oladi).
func (a *Agent) Status() policy.Status {
	now := a.Now()
	a.Store.Update(func(s *store.State) { store.RollDay(s, today(now)) })
	st := policy.Evaluate(a.Store.Config(), a.Store.State().Usage, now)
	a.mu.Lock()
	a.lastStatus = st
	a.mu.Unlock()
	return st
}

// ApplyConfig — yangi siyosatni saqlaydi va darhol qo'llaydi.
func (a *Agent) ApplyConfig(c config.Config) error {
	if err := a.Store.SetConfig(c); err != nil {
		return err
	}
	c = a.Store.Config()
	a.DNS.SetMatcher(filter.New(c))
	a.Up.SetPrimary(c.Web.Upstream)
	if a.Plat != nil {
		a.Plat.FlushDNS()
		go a.enforce()
	}
	return nil
}

func (a *Agent) enforce() {
	if a.Plat == nil {
		return
	}
	w := a.Plat.Enforce(a.Store.Config())
	if s, ok := a.Plat.ActiveSession(); ok && s.IsAdmin {
		w = append(w, "Hozir administrator hisobi ("+s.User+") faol — unda vaqt limiti va ilova bloklash qo'llanmaydi (saytlar filtri ishlaydi). Bola uchun oddiy (standart) hisob yarating.")
	}
	a.mu.Lock()
	a.warnings = w
	a.mu.Unlock()
}

func (a *Agent) Warnings() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string(nil), a.warnings...)
}

// Start — fon tsikllari.
func (a *Agent) Start() {
	a.enforce()
	a.loop(2*time.Second, a.tickProcesses)
	a.loop(15*time.Second, a.tickUsage)
	a.loop(30*time.Second, a.enforce)
	a.loop(60*time.Second, func() {
		if err := a.Store.Flush(); err != nil {
			a.Logf("flush: %v", err)
		}
	})
}

func (a *Agent) loop(d time.Duration, f func()) {
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		t := time.NewTicker(d)
		defer t.Stop()
		for {
			select {
			case <-a.stop:
				return
			case <-t.C:
				func() {
					defer func() {
						if r := recover(); r != nil {
							a.Logf("panic: %v", r)
						}
					}()
					f()
				}()
			}
		}
	}()
}

func (a *Agent) Stop() {
	select {
	case <-a.stop:
	default:
		close(a.stop)
	}
	a.wg.Wait()
	_ = a.Store.Flush()
}

// tickUsage — har 15 soniyada: faol sessiya bo'lsa va bola kompyuterdan foydalanayotgan bo'lsa vaqt hisoblanadi.
func (a *Agent) tickUsage() {
	const step = 15
	a.checkPINReset()
	st := a.Status()
	sess, ok := a.Plat.ActiveSession()
	now := a.Now()
	cfg := a.Store.Config()
	if !ok {
		// hech kim kirmagan (masalan, sessiya yopilgandan keyin kirish ekrani) — qulf vaqti saqlanadi,
		// shunda bola qayta kirganda yangi 2 daqiqalik imtiyoz olmaydi
		return
	}
	if sess.IsAdmin && !cfg.Protection.EnforceAdmins {
		// ota-ona (administrator) hisobi — cheklovlar qo'llanmaydi
		a.mu.Lock()
		a.lockedSince = time.Time{}
		a.mu.Unlock()
		return
	}
	a.mu.Lock()
	beatFresh := now.Sub(a.lastBeat) < 45*time.Second
	badOverlay := a.badOverlay >= 2
	// Vaqt xizmat tomonidan aniqlangan holat bo'yicha hisoblanadi (yordamchi ma'lumotiga ishonilmaydi):
	// sessiya faol va Windows ekrani qulflanmagan bo'lsa — ekran vaqti.
	if !st.Locked && !sess.ScreenLocked {
		a.activeSec += step
	}
	add := a.activeSec / 60
	a.activeSec %= 60
	if !st.Locked {
		a.lockedSince = time.Time{}
	} else if a.lockedSince.IsZero() {
		a.lockedSince = now
	}
	lockedSince, lastDisc := a.lockedSince, a.lastDisc
	a.mu.Unlock()
	if add > 0 {
		a.Store.Update(func(s *store.State) { s.Usage.Minutes += add })
		_ = a.Store.Flush() // xizmat to'xtatilsa ham hisob yo'qolmaydi
	}
	a.Plat.EnsureHelper(sess.ID)
	if !st.Locked || sess.ScreenLocked {
		return
	}
	// Qulfni xizmatning o'zi majburlaydi: qulf oynasi faqat vaqt so'rash imkoniyati uchun.
	// Qulf boshlangach 2 daqiqa ichida (oyna buzilgan bo'lsa 30 soniya) sessiya yopiladi va
	// bola qayta kirsa, har daqiqada yana yopiladi.
	grace := 2 * time.Minute
	if !beatFresh || badOverlay {
		grace = 30 * time.Second
	}
	if now.Sub(lockedSince) < grace || now.Sub(lastDisc) < 60*time.Second || now.Sub(a.startedAt()) < 60*time.Second {
		return
	}
	a.mu.Lock()
	a.lastDisc = now
	a.mu.Unlock()
	if err := a.Plat.Disconnect(sess.ID); err == nil {
		why := "Vaqt tugadi — sessiya yopildi"
		if badOverlay || !beatFresh {
			why = "Qulf oynasi ishlamadi yoki yashirildi — sessiya yopildi"
		}
		a.Store.AddEvent(now, "tamper", why, "")
	}
}

var started = time.Now()

func (a *Agent) lastStatusLocked() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.lastStatus.Locked
}

// PINResetFile — administrator "qalqon.exe reset-pin" bilan yozadi (papka faqat SYSTEM/Administratorlar uchun).
const PINResetFile = "pin-reset.json"

func (a *Agent) checkPINReset() {
	p := filepath.Join(a.Store.Dir(), PINResetFile)
	b, err := os.ReadFile(p)
	if err != nil {
		return
	}
	_ = os.Remove(p)
	var h auth.Hash
	if json.Unmarshal(b, &h) != nil || !h.IsSet() {
		return
	}
	if err := a.Store.UpdateNow(func(s *store.State) { s.PIN = h; s.Guard.Success() }); err == nil {
		a.Sessions.RevokeAll()
		a.Store.AddEvent(a.Now(), "system", "PIN administrator tomonidan tiklandi", "")
	}
}

func (a *Agent) startedAt() time.Time { return started }

// tickProcesses — har 2 soniyada jarayonlarni tekshiradi.
func (a *Agent) tickProcesses() {
	procs, err := a.Plat.Processes()
	if err != nil {
		return
	}
	cfg := a.Store.Config()
	// Ota-onaning administrator sessiyasidagi jarayonlarga tegilmaydi.
	skipSess := uint32(0xFFFFFFFF)
	if s, ok := a.Plat.ActiveSession(); ok && s.IsAdmin && !cfg.Protection.EnforceAdmins {
		skipSess = s.ID
	}
	st := a.Store.State()
	a.mu.Lock()
	locked := a.lastStatus.Locked
	a.mu.Unlock()
	counted := map[string]bool{}
	now := a.Now()
	for _, p := range procs {
		if p.Session == skipSess {
			continue
		}
		v := policy.JudgeProcess(cfg, st.Usage, locked, p)
		if v.Kill {
			if err := a.Plat.Kill(p.PID); err == nil {
				if a.Store.AddEvent(now, "app", p.Name, "") {
					a.notify(v.Reason, "app")
				}
			}
			continue
		}
		if v.Count != "" {
			counted[v.Count] = true
		}
	}
	if len(counted) == 0 {
		return
	}
	a.mu.Lock()
	var inc []string
	for k := range counted {
		a.appSec[k] += 2
		if a.appSec[k] >= 60 {
			a.appSec[k] -= 60
			inc = append(inc, k)
		}
	}
	a.mu.Unlock()
	if len(inc) > 0 {
		a.Store.Update(func(s *store.State) {
			if s.Usage.Apps == nil {
				s.Usage.Apps = map[string]int{}
			}
			for _, k := range inc {
				s.Usage.Apps[k]++
			}
		})
	}
}

// ---- Yordamchi (bola sessiyasidagi qulf oynasi) bilan aloqa ----

type HelperReq struct {
	Type    string `json:"type"` // heartbeat | request
	Idle    int    `json:"idle"`
	LastSeq uint64 `json:"lastSeq"`
	Minutes int    `json:"minutes"`
	Reason  string `json:"reason"`
	// WsLocked — Windows ekrani qulflangan (Win+L); OverlayOK — qulf oynasi to'liq ekranda ko'rinib turibdi
	WsLocked  bool `json:"wsLocked"`
	OverlayOK bool `json:"overlayOk"`
}

type HelperResp struct {
	Status  policy.Status `json:"status"`
	Child   string        `json:"child"`
	Notices []Notice      `json:"notices"`
	Pending int           `json:"pending"`
	Error   string        `json:"error,omitempty"`
}

// HandleHelper — trusted=true faqat xizmat o'zi ishga tushirgan yordamchi jarayondan kelganda.
func (a *Agent) HandleHelper(r HelperReq, trusted bool) HelperResp {
	now := a.Now()
	var resp HelperResp
	switch r.Type {
	case "heartbeat":
		if trusted {
			locked := a.lastStatusLocked()
			a.mu.Lock()
			a.lastBeat = now
			a.lastIdle = max(0, min(r.Idle, 86400))
			if locked && !r.OverlayOK {
				a.badOverlay++
			} else {
				a.badOverlay = 0
			}
			a.mu.Unlock()
		}
	case "request":
		if !trusted {
			resp.Error = "ruxsat yo'q"
			break
		}
		m := r.Minutes
		if m != 15 && m != 30 && m != 60 {
			resp.Error = "noto'g'ri muddat"
			break
		}
		reason := strings.TrimSpace(r.Reason)
		if len([]rune(reason)) > 140 {
			reason = string([]rune(reason)[:140])
		}
		var err error
		a.Store.Update(func(s *store.State) {
			store.RollDay(s, today(now))
			_, err = store.AddRequest(s, now, m, reason)
		})
		if err != nil {
			resp.Error = err.Error()
		} else {
			a.Store.AddEvent(now, "request", reason, "")
			_ = a.Store.Flush()
		}
	default:
		resp.Error = "noma'lum so'rov"
	}
	resp.Status = a.Status()
	resp.Child = a.Store.Config().ChildName
	a.mu.Lock()
	for _, n := range a.notices {
		if n.Seq > r.LastSeq {
			resp.Notices = append(resp.Notices, n)
		}
	}
	a.mu.Unlock()
	for _, q := range a.Store.State().Requests {
		if q.Status == "pending" {
			resp.Pending++
		}
	}
	return resp
}

// ---- Ota-ona amallari ----

var ErrLocked = errors.New("juda ko'p noto'g'ri urinish")

// Login — PIN tekshiruvi (ketma-ket, diskda saqlanadigan hisob bilan).
func (a *Agent) Login(pin string) (token string, retry time.Duration, err error) {
	if retry, err = a.VerifyPIN(pin); err != nil {
		return "", retry, err
	}
	token, err = a.Sessions.Create(a.Now())
	return token, 0, err
}

// VerifyPIN — PINni tekshiradi (urinishlar hisobi bilan), sessiya yaratmaydi.
func (a *Agent) VerifyPIN(pin string) (time.Duration, error) {
	a.loginMu.Lock()
	defer a.loginMu.Unlock()
	now := a.Now()
	st := a.Store.State()
	if l, d := st.Guard.Locked(now); l {
		return d, ErrLocked
	}
	if !st.PIN.IsSet() {
		return 0, errors.New("PIN o'rnatilmagan — dasturni qayta o'rnating")
	}
	if !st.PIN.Verify(pin) {
		_ = a.Store.UpdateNow(func(s *store.State) { s.Guard.Fail(now) })
		a.Store.AddEvent(now, "auth", "Noto'g'ri PIN kiritildi", "")
		st = a.Store.State()
		_, d := st.Guard.Locked(now)
		return d, errors.New("PIN noto'g'ri")
	}
	_ = a.Store.UpdateNow(func(s *store.State) { s.Guard.Success() })
	return 0, nil
}

func (a *Agent) SetPIN(pin string) error {
	h, err := auth.NewHash(pin)
	if err != nil {
		return err
	}
	if err := a.Store.UpdateNow(func(s *store.State) { s.PIN = h; s.Guard.Success() }); err != nil {
		return err
	}
	a.Sessions.RevokeAll()
	return nil
}

func (a *Agent) AddBonus(m int) error {
	if m < -240 || m > 240 || m == 0 {
		return errors.New("bonus noto'g'ri")
	}
	now := a.Now()
	return a.Store.UpdateNow(func(s *store.State) {
		store.RollDay(s, today(now))
		s.Usage.Bonus = max(-1440, m+s.Usage.Bonus)
	})
}

func (a *Agent) AnswerRequest(id string, approve bool) error {
	now := a.Now()
	var found bool
	err := a.Store.UpdateNow(func(s *store.State) {
		store.RollDay(s, today(now))
		for i := range s.Requests {
			r := &s.Requests[i]
			if r.ID == id && r.Status == "pending" {
				found = true
				if approve {
					r.Status = "approved"
					s.Usage.Bonus += r.Minutes
				} else {
					r.Status = "denied"
				}
			}
		}
	})
	if err != nil {
		return err
	}
	if !found {
		return errors.New("so'rov topilmadi")
	}
	if approve {
		a.notify("Ota-onangiz qo'shimcha vaqt berdi!", "request")
	} else {
		a.notify("So'rovingiz rad etildi", "request")
	}
	return nil
}

func (a *Agent) SetPaused(p bool) error {
	c := a.Store.Config()
	c.Paused = p
	return a.ApplyConfig(c)
}
