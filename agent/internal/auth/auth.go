// Package auth — ota-ona PIN kodi: PBKDF2 xesh, urinishlarni cheklash, sessiyalar.
package auth

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	Iterations  = 210000
	MinPINLen   = 6
	MaxPINLen   = 64
	MaxAttempts = 5
	BaseLockout = 5 * time.Minute
	MaxLockout  = time.Hour // bola ota-onani butunlay chetlata olmasligi uchun cheklangan; administrator reset-pin bilan tiklaydi
	SessionTTL  = 10 * time.Minute
	SessionMax  = time.Hour
	MaxSessions = 16
)

type Hash struct {
	Salt string `json:"salt"`
	Hash string `json:"hash"`
	Iter int    `json:"iter"`
}

func (h Hash) IsSet() bool { return h.Hash != "" && h.Salt != "" && h.Iter > 0 }

var ErrWeakPIN = errors.New("PIN kamida 6 ta belgidan iborat bo'lishi kerak")

// ValidatePIN — yangi PIN uchun talablar.
func ValidatePIN(pin string) error {
	n := utf8.RuneCountInString(pin)
	if n < MinPINLen || n > MaxPINLen || !utf8.ValidString(pin) {
		return ErrWeakPIN
	}
	same := true
	for i := 1; i < len(pin); i++ {
		if pin[i] != pin[0] {
			same = false
		}
	}
	if same {
		return errors.New("PIN bir xil belgilardan iborat bo'lmasin")
	}
	for _, weak := range []string{"123456", "1234567", "12345678", "654321", "123123", "111222", "qwerty", "password", "parol123"} {
		if pin == weak {
			return errors.New("PIN juda oddiy — boshqasini tanlang")
		}
	}
	return nil
}

func NewHash(pin string) (Hash, error) {
	if err := ValidatePIN(pin); err != nil {
		return Hash{}, err
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return Hash{}, err
	}
	k, err := pbkdf2.Key(sha256.New, pin, salt, Iterations, 32)
	if err != nil {
		return Hash{}, err
	}
	return Hash{Salt: hex.EncodeToString(salt), Hash: hex.EncodeToString(k), Iter: Iterations}, nil
}

func (h Hash) Verify(pin string) bool {
	if !h.IsSet() || len(pin) > 4*MaxPINLen {
		return false
	}
	salt, err1 := hex.DecodeString(h.Salt)
	want, err2 := hex.DecodeString(h.Hash)
	if err1 != nil || err2 != nil || h.Iter < 1000 || h.Iter > 10_000_000 {
		return false
	}
	k, err := pbkdf2.Key(sha256.New, pin, salt, h.Iter, len(want))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(k, want) == 1
}

// Guard — noto'g'ri urinishlar hisobi (diskda saqlanadi, qayta ishga tushirish uni nolga tushirmaydi).
type Guard struct {
	Failures    int       `json:"failures"`
	Level       int       `json:"level"`
	LockedUntil time.Time `json:"lockedUntil"`
}

// Locked — hozir bloklanganmi va qancha qoldi.
func (g Guard) Locked(now time.Time) (bool, time.Duration) {
	if now.Before(g.LockedUntil) {
		return true, g.LockedUntil.Sub(now)
	}
	return false, 0
}

func (g *Guard) Fail(now time.Time) {
	g.Failures++
	if g.Failures >= MaxAttempts {
		d := BaseLockout << min(g.Level, 10)
		if d > MaxLockout || d <= 0 {
			d = MaxLockout
		}
		g.LockedUntil = now.Add(d)
		g.Level++
		g.Failures = 0
	}
}

func (g *Guard) Success() {
	g.Failures = 0
	g.Level = 0
	g.LockedUntil = time.Time{}
}

// Sessions — xotiradagi sessiya tokenlari (faqat xeshi saqlanadi).
type Sessions struct {
	mu sync.Mutex
	m  map[string]time.Time // sha256(token) -> expiry
	c  map[string]time.Time // sha256(token) -> yaratilgan vaqt
}

func NewSessions() *Sessions { return &Sessions{m: map[string]time.Time{}, c: map[string]time.Time{}} }

func tokenKey(t string) string {
	s := sha256.Sum256([]byte(t))
	return hex.EncodeToString(s[:])
}

func (s *Sessions) Create(now time.Time) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	tok := hex.EncodeToString(b)
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, exp := range s.m {
		if now.After(exp) {
			delete(s.m, k)
			delete(s.c, k)
		}
	}
	for len(s.m) >= MaxSessions { // eng eskisini o'chirish
		var oldK string
		var oldT time.Time
		for k, exp := range s.m {
			if oldK == "" || exp.Before(oldT) {
				oldK, oldT = k, exp
			}
		}
		delete(s.m, oldK)
		delete(s.c, oldK)
	}
	s.m[tokenKey(tok)] = now.Add(SessionTTL)
	s.c[tokenKey(tok)] = now
	return tok, nil
}

// Check — token amal qiladimi; amal qilsa muddatini uzaytiradi.
func (s *Sessions) Check(tok string, now time.Time) bool {
	if len(tok) != 64 {
		return false
	}
	k := tokenKey(tok)
	s.mu.Lock()
	defer s.mu.Unlock()
	exp, ok := s.m[k]
	if !ok || now.After(exp) || now.Sub(s.c[k]) > SessionMax {
		delete(s.m, k)
		delete(s.c, k)
		return false
	}
	s.m[k] = now.Add(SessionTTL)
	return true
}

func (s *Sessions) Revoke(tok string) {
	s.mu.Lock()
	delete(s.m, tokenKey(tok))
	delete(s.c, tokenKey(tok))
	s.mu.Unlock()
}

func (s *Sessions) RevokeAll() {
	s.mu.Lock()
	s.m = map[string]time.Time{}
	s.c = map[string]time.Time{}
	s.mu.Unlock()
}
