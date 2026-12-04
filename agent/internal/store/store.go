// Package store — konfiguratsiya va holatni diskda xavfsiz (atomik) saqlash.
package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"qalqon/internal/auth"
	"qalqon/internal/config"
)

type DayUsage struct {
	Date    string         `json:"date"` // 2006-01-02 (mahalliy)
	Minutes int            `json:"minutes"`
	Bonus   int            `json:"bonus"`
	Apps    map[string]int `json:"apps"`
	Blocked int            `json:"blocked"`
}

type Request struct {
	ID      string    `json:"id"`
	Minutes int       `json:"minutes"`
	Reason  string    `json:"reason"`
	Time    time.Time `json:"time"`
	Status  string    `json:"status"` // pending | approved | denied
}

type Event struct {
	Time     time.Time `json:"time"`
	Kind     string    `json:"kind"` // web | app | request | auth | tamper | system
	Detail   string    `json:"detail"`
	Category string    `json:"category,omitempty"`
}

type State struct {
	PIN       auth.Hash  `json:"pin"`
	Guard     auth.Guard `json:"guard"`
	Usage     DayUsage   `json:"usage"`
	History   []DayUsage `json:"history"`
	Requests  []Request  `json:"requests"`
	Events    []Event    `json:"events"`
	Installed time.Time  `json:"installed"`
	// TZOffset — o'rnatishdagi vaqt mintaqasi (soniya). Bola vaqt mintaqasini o'zgartirib limitni nolga tushira olmaydi.
	TZOffset int  `json:"tzOffset"`
	TZSet    bool `json:"tzSet"`
}

const (
	maxEvents   = 400
	maxRequests = 50
	maxHistory  = 30
)

type Store struct {
	mu    sync.Mutex
	dir   string
	cfg   config.Config
	st    State
	dirty bool
	// takroriy veb-hodisalarni kamaytirish
	lastWeb   map[string]time.Time
	rateStart time.Time
	rateN     int
}

func Open(dir string) (*Store, error) {
	s := &Store{dir: dir, cfg: config.Default(), lastWeb: map[string]time.Time{}}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	if b, err := os.ReadFile(filepath.Join(dir, "config.json")); err == nil {
		c := config.Default()
		if err := json.Unmarshal(b, &c); err != nil {
			return nil, errors.New("config.json buzilgan: " + err.Error())
		}
		if err := c.Validate(); err != nil {
			return nil, errors.New("config.json noto'g'ri: " + err.Error())
		}
		s.cfg = c
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	if b, err := os.ReadFile(filepath.Join(dir, "state.json")); err == nil {
		if err := json.Unmarshal(b, &s.st); err != nil {
			return nil, errors.New("state.json buzilgan: " + err.Error())
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	if s.st.Usage.Apps == nil {
		s.st.Usage.Apps = map[string]int{}
	}
	return s, nil
}

func (s *Store) Dir() string { return s.dir }

func writeAtomic(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	f.Close()
	return os.Rename(tmp, path)
}

// Config — nusxa qaytaradi.
func (s *Store) Config() config.Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneConfig(s.cfg)
}

func cloneConfig(c config.Config) config.Config {
	b, _ := json.Marshal(c)
	var o config.Config
	_ = json.Unmarshal(b, &o)
	return o
}

// SetConfig — tekshiradi va saqlaydi.
func (s *Store) SetConfig(c config.Config) error {
	if err := c.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := writeAtomic(filepath.Join(s.dir, "config.json"), c); err != nil {
		return err
	}
	s.cfg = cloneConfig(c)
	return nil
}

// State — chuqur nusxa.
func (s *Store) State() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, _ := json.Marshal(s.st)
	var o State
	_ = json.Unmarshal(b, &o)
	return o
}

// Update — holatni o'zgartirish (keyin Flush yoki darhol saqlash).
func (s *Store) Update(f func(*State)) {
	s.mu.Lock()
	f(&s.st)
	s.dirty = true
	s.mu.Unlock()
}

// UpdateNow — o'zgartirib darhol diskka yozadi (PIN, urinishlar va h.k. uchun).
func (s *Store) UpdateNow(f func(*State)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	f(&s.st)
	s.dirty = false
	return writeAtomic(filepath.Join(s.dir, "state.json"), s.st)
}

func (s *Store) Flush() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.dirty {
		return nil
	}
	s.dirty = false
	return writeAtomic(filepath.Join(s.dir, "state.json"), s.st)
}

// AddEvent — hodisa jurnaliga yozadi (veb-bloklar 60 soniyada bir marta).
func (s *Store) AddEvent(now time.Time, kind, detail, cat string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if kind == "web" || kind == "app" {
		key := kind + "|" + BaseDomain(detail)
		if t, ok := s.lastWeb[key]; ok && now.Sub(t) < time.Minute {
			return false
		}
		// umumiy cheklov: daqiqasiga 30 tadan ko'p veb/ilova hodisasi yozilmaydi
		if now.Sub(s.rateStart) > time.Minute {
			s.rateStart, s.rateN = now, 0
		}
		if s.rateN >= 30 {
			return false
		}
		s.rateN++
		s.lastWeb[key] = now
		if len(s.lastWeb) > 2000 {
			s.lastWeb = map[string]time.Time{}
		}
		s.st.Usage.Blocked++
	}
	s.st.Events = append(s.st.Events, Event{Time: now, Kind: kind, Detail: detail, Category: cat})
	if len(s.st.Events) > maxEvents {
		// avval eng eski veb/ilova hodisasini o'chiramiz — himoya va PIN hodisalari saqlanib qoladi
		drop := 0
		for i, e := range s.st.Events {
			if e.Kind == "web" || e.Kind == "app" {
				drop = i
				break
			}
		}
		s.st.Events = append(s.st.Events[:drop:drop], s.st.Events[drop+1:]...)
	}
	s.dirty = true
	return true
}

// BaseDomain — "a.b.example.co.uz" -> "example.co.uz" (taxminiy ro'yxatdan o'tgan domen).
func BaseDomain(d string) string {
	p := strings.Split(d, ".")
	if len(p) <= 2 {
		return d
	}
	n := 2
	if len(p[len(p)-1]) == 2 {
		switch p[len(p)-2] {
		case "co", "com", "org", "net", "gov", "edu", "ac", "uz":
			n = 3
		}
	}
	if n > len(p) {
		n = len(p)
	}
	return strings.Join(p[len(p)-n:], ".")
}

// RollDay — yangi kun boshlanganda kunlik hisobni arxivlaydi.
func RollDay(st *State, today string) {
	// Faqat oldinga: sana orqaga ketsa (soat/mintaqa o'zgartirilgan) hisob nolga tushmaydi.
	if st.Usage.Date == today {
		return
	}
	if st.Usage.Date != "" && today < st.Usage.Date {
		// orqaga 1 kungacha (mintaqa o'zgartirish) — e'tiborsiz; undan katta bo'lsa soat bir marta xato ketgan — tiklaymiz
		t1, e1 := time.Parse("2006-01-02", today)
		t2, e2 := time.Parse("2006-01-02", st.Usage.Date)
		if e1 != nil || e2 != nil || t2.Sub(t1) <= 48*time.Hour {
			return
		}
	}
	if st.Usage.Date != "" {
		st.History = append(st.History, st.Usage)
		if n := len(st.History); n > maxHistory {
			st.History = append([]DayUsage(nil), st.History[n-maxHistory:]...)
		}
	}
	st.Usage = DayUsage{Date: today, Apps: map[string]int{}}
	// eski kutilayotgan so'rovlar bekor qilinadi
	for i := range st.Requests {
		if st.Requests[i].Status == "pending" {
			st.Requests[i].Status = "expired"
		}
	}
}

// AddRequest — bola so'rovi (cheklangan soni).
func AddRequest(st *State, now time.Time, minutes int, reason string) (Request, error) {
	pending := 0
	for _, r := range st.Requests {
		if r.Status == "pending" {
			pending++
		}
	}
	if pending >= 3 {
		return Request{}, errors.New("kutilayotgan so'rovlar juda ko'p")
	}
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	r := Request{ID: hex.EncodeToString(b), Minutes: minutes, Reason: reason, Time: now, Status: "pending"}
	st.Requests = append(st.Requests, r)
	if n := len(st.Requests); n > maxRequests {
		st.Requests = append([]Request(nil), st.Requests[n-maxRequests:]...)
	}
	return r, nil
}
