// Package console — ota-ona paneli: faqat 127.0.0.1 da, PIN bilan himoyalangan HTTP API + veb-interfeys.
package console

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"qalqon/internal/agent"
	"qalqon/internal/config"
	"qalqon/internal/filter"
	"qalqon/internal/netx"
	"qalqon/internal/store"
)

//go:embed web/*
var webFS embed.FS

const cookieName = "qalqon_s"

type Server struct {
	A    *agent.Agent
	Port int
	srv  *http.Server
	ln6  net.Listener
}

func (s *Server) allowedHost(h string) bool {
	p := strconv.Itoa(s.Port)
	return h == "127.0.0.1:"+p || h == "localhost:"+p || h == "[::1]:"+p
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	sub, _ := fs.Sub(webFS, "web")
	static := http.FileServer(http.FS(sub))
	mux.Handle("GET /", static)
	mux.HandleFunc("GET /api/session", s.session)
	mux.HandleFunc("POST /api/login", s.login)
	mux.HandleFunc("POST /api/logout", s.authed(s.logout))
	mux.HandleFunc("GET /api/status", s.authed(s.status))
	mux.HandleFunc("PUT /api/config", s.authed(s.putConfig))
	mux.HandleFunc("POST /api/action", s.authed(s.action))
	mux.HandleFunc("POST /api/requests/{id}", s.authed(s.answer))
	mux.HandleFunc("POST /api/pin", s.authed(s.changePIN))
	mux.HandleFunc("POST /api/uninstall", s.authed(s.uninstall))
	return s.guard(mux)
}

// guard — DNS rebinding, CSRF va xavfsizlik sarlavhalari.
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; form-action 'none'; base-uri 'none'")
		h.Set("Cache-Control", "no-store")
		if !s.allowedHost(r.Host) {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		if ra, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
			if ip := net.ParseIP(ra); ip == nil || !ip.IsLoopback() {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if r.Header.Get("X-Qalqon") != "1" {
				http.Error(w, "csrf", http.StatusForbidden)
				return
			}
			if o := r.Header.Get("Origin"); o != "" && o != "http://"+r.Host {
				http.Error(w, "bad origin", http.StatusForbidden)
				return
			}
			if sf := r.Header.Get("Sec-Fetch-Site"); sf != "" && sf != "same-origin" {
				http.Error(w, "cross-site", http.StatusForbidden)
				return
			}
			if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
				http.Error(w, "json kerak", http.StatusUnsupportedMediaType)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) token(r *http.Request) string {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return ""
	}
	return c.Value
}

func (s *Server) authed(f http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.A.Sessions.Check(s.token(r), s.A.Now()) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Kirish talab qilinadi"})
			return
		}
		f(w, r)
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func readJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return errors.New("so'rov formati noto'g'ri")
	}
	if dec.More() {
		return errors.New("so'rov formati noto'g'ri")
	}
	_, _ = io.Copy(io.Discard, r.Body)
	return nil
}

func (s *Server) session(w http.ResponseWriter, r *http.Request) {
	st := s.A.Store.State()
	locked, d := st.Guard.Locked(s.A.Now())
	writeJSON(w, 200, map[string]any{
		"authed":    s.A.Sessions.Check(s.token(r), s.A.Now()),
		"lockedOut": locked,
		"retryIn":   int(d.Seconds()),
		"pinSet":    st.PIN.IsSet(),
		"childName": s.A.Store.Config().ChildName,
	})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PIN string `json:"pin"`
	}
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	tok, retry, err := s.A.Login(req.PIN)
	if err != nil {
		code := http.StatusUnauthorized
		if errors.Is(err, agent.ErrLocked) {
			code = http.StatusTooManyRequests
		}
		writeJSON(w, code, map[string]any{"error": err.Error(), "retryIn": int(retry.Seconds())})
		return
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: tok, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	s.A.Sessions.Revoke(s.token(r))
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteStrictMode})
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	st := s.A.Store.State()
	status := s.A.Status()
	st = s.A.Store.State()
	events := st.Events
	if len(events) > 150 {
		events = events[len(events)-150:]
	}
	// eng yangilari birinchi
	rev := make([]store.Event, len(events))
	for i := range events {
		rev[i] = events[len(events)-1-i]
	}
	reqs := []store.Request{}
	for i := len(st.Requests) - 1; i >= 0 && len(reqs) < 20; i-- {
		reqs = append(reqs, st.Requests[i])
	}
	hist := st.History
	if hist == nil {
		hist = []store.DayUsage{}
	}
	warn := s.A.Warnings()
	if warn == nil {
		warn = []string{}
	}
	cats := map[string]int{}
	for _, c := range config.AllCategories {
		cats[c] = filter.BuiltinCount(c)
	}
	writeJSON(w, 200, map[string]any{
		"status":     status,
		"usage":      st.Usage,
		"history":    hist,
		"config":     s.A.Store.Config(),
		"requests":   reqs,
		"events":     rev,
		"warnings":   warn,
		"dnsServed":  s.A.DNS.Served(),
		"categories": cats,
		"installed":  st.Installed,
		"now":        s.A.Now(),
	})
}

func (s *Server) putConfig(w http.ResponseWriter, r *http.Request) {
	var c config.Config
	if err := readJSON(r, &c); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	// Paused faqat action orqali o'zgaradi
	c.Paused = s.A.Store.Config().Paused
	if err := s.A.ApplyConfig(c); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.A.Store.AddEvent(s.A.Now(), "system", "Sozlamalar o'zgartirildi", "")
	writeJSON(w, 200, map[string]any{"ok": true, "config": s.A.Store.Config()})
}

func (s *Server) action(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action  string `json:"action"`
		Minutes int    `json:"minutes"`
	}
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	var err error
	switch req.Action {
	case "lock":
		err = s.A.SetPaused(true)
	case "unlock":
		err = s.A.SetPaused(false)
	case "bonus":
		err = s.A.AddBonus(req.Minutes)
	default:
		err = errors.New("noma'lum amal")
	}
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "status": s.A.Status()})
}

func (s *Server) answer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Approve bool `json:"approve"`
	}
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if err := s.A.AnswerRequest(r.PathValue("id"), req.Approve); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) changePIN(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Old string `json:"old"`
		New string `json:"new"`
	}
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if _, err := s.A.VerifyPIN(req.Old); err != nil {
		writeJSON(w, 403, map[string]string{"error": "Joriy PIN noto'g'ri"})
		return
	}
	if err := s.A.SetPIN(req.New); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.A.Store.AddEvent(s.A.Now(), "system", "PIN almashtirildi", "")
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) uninstall(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PIN string `json:"pin"`
	}
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if _, err := s.A.VerifyPIN(req.PIN); err != nil {
		writeJSON(w, 403, map[string]string{"error": "PIN noto'g'ri"})
		return
	}
	if s.A.UninstallFunc == nil {
		writeJSON(w, 400, map[string]string{"error": "Bu rejimda o'chirib bo'lmaydi"})
		return
	}
	s.A.Store.AddEvent(s.A.Now(), "system", "Dastur ota-ona tomonidan o'chirildi", "")
	_ = s.A.Store.Flush()
	writeJSON(w, 200, map[string]bool{"ok": true})
	go func() {
		time.Sleep(500 * time.Millisecond)
		if err := s.A.UninstallFunc(); err != nil {
			s.A.Logf("uninstall: %v", err)
		}
	}()
}

// Listen — 127.0.0.1:port da ishga tushiradi.
func (s *Server) Listen() error {
	// IPv4 va IPv6 loopback — ikkalasi ham eksklyuziv band qilinadi (bola [::1]:47800 da soxta panel ocha olmasin)
	ln, err := netx.ListenConfig.Listen(context.Background(), "tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(s.Port)))
	if err != nil {
		return err
	}
	if ln6, err := netx.ListenConfig.Listen(context.Background(), "tcp", net.JoinHostPort("::1", strconv.Itoa(s.Port))); err == nil {
		s.ln6 = ln6
	}
	s.srv = &http.Server{
		Handler:           s.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    32 << 10,
	}
	go func() { _ = s.srv.Serve(ln) }()
	if s.ln6 != nil {
		go func() { _ = s.srv.Serve(s.ln6) }()
	}
	return nil
}

func (s *Server) Close() {
	if s.srv != nil {
		_ = s.srv.Close()
	}
}
