package console

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"qalqon/internal/agent"
	"qalqon/internal/store"
)

func setup(t *testing.T) (*Server, http.Handler) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a := agent.New(st, &agent.FakePlatform{})
	a.Logf = func(string, ...any) {}
	if err := a.SetPIN("Oila2026"); err != nil {
		t.Fatal(err)
	}
	s := &Server{A: a, Port: 47800}
	return s, s.Handler()
}

type req struct {
	method, path, body, host, cookie, origin, site string
	noCSRF                                         bool
	remote                                         string
}

func do(h http.Handler, r req) *httptest.ResponseRecorder {
	var body *strings.Reader
	if r.body != "" {
		body = strings.NewReader(r.body)
	} else {
		body = strings.NewReader("")
	}
	q := httptest.NewRequest(r.method, r.path, body)
	q.Host = "127.0.0.1:47800"
	if r.host != "" {
		q.Host = r.host
	}
	q.RemoteAddr = "127.0.0.1:5555"
	if r.remote != "" {
		q.RemoteAddr = r.remote
	}
	if r.method != "GET" {
		q.Header.Set("Content-Type", "application/json")
		if !r.noCSRF {
			q.Header.Set("X-Qalqon", "1")
		}
	}
	if r.cookie != "" {
		q.AddCookie(&http.Cookie{Name: cookieName, Value: r.cookie})
	}
	if r.origin != "" {
		q.Header.Set("Origin", r.origin)
	}
	if r.site != "" {
		q.Header.Set("Sec-Fetch-Site", r.site)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, q)
	return w
}

func login(t *testing.T, h http.Handler) string {
	w := do(h, req{method: "POST", path: "/api/login", body: `{"pin":"Oila2026"}`})
	if w.Code != 200 {
		t.Fatalf("login %d %s", w.Code, w.Body)
	}
	for _, c := range w.Result().Cookies() {
		if c.Name == cookieName {
			if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode {
				t.Fatal("cookie flags")
			}
			return c.Value
		}
	}
	t.Fatal("no cookie")
	return ""
}

func TestStaticAndHeaders(t *testing.T) {
	_, h := setup(t)
	w := do(h, req{method: "GET", path: "/"})
	if w.Code != 200 || !strings.Contains(w.Body.String(), "app.js") {
		t.Fatalf("%d", w.Code)
	}
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), "script-src 'self'") || w.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatal("security headers")
	}
	if w := do(h, req{method: "GET", path: "/app.js"}); w.Code != 200 {
		t.Fatal("app.js")
	}
}

func TestHostAndRemoteChecks(t *testing.T) {
	_, h := setup(t)
	for _, host := range []string{"evil.com", "evil.com:47800", "127.0.0.1", "127.0.0.1:80", "192.168.1.5:47800"} {
		if w := do(h, req{method: "GET", path: "/api/session", host: host}); w.Code != 403 {
			t.Errorf("host %s: %d", host, w.Code)
		}
	}
	if w := do(h, req{method: "GET", path: "/api/session", host: "localhost:47800"}); w.Code != 200 {
		t.Error("localhost should work")
	}
	if w := do(h, req{method: "GET", path: "/api/session", remote: "10.0.0.5:1234"}); w.Code != 403 {
		t.Error("non-loopback remote")
	}
}

func TestAuthRequired(t *testing.T) {
	_, h := setup(t)
	for _, r := range []req{
		{method: "GET", path: "/api/status"},
		{method: "PUT", path: "/api/config", body: `{}`},
		{method: "POST", path: "/api/action", body: `{"action":"unlock"}`},
		{method: "POST", path: "/api/uninstall", body: `{"pin":"Oila2026"}`},
		{method: "POST", path: "/api/pin", body: `{"old":"Oila2026","new":"Yangi2026"}`},
		{method: "GET", path: "/api/status", cookie: strings.Repeat("a", 64)},
	} {
		if w := do(h, r); w.Code != 401 {
			t.Errorf("%s %s: %d", r.method, r.path, w.Code)
		}
	}
}

func TestCSRF(t *testing.T) {
	_, h := setup(t)
	tok := login(t, h)
	if w := do(h, req{method: "POST", path: "/api/action", body: `{"action":"lock"}`, cookie: tok, noCSRF: true}); w.Code != 403 {
		t.Fatal("missing X-Qalqon must fail")
	}
	if w := do(h, req{method: "POST", path: "/api/action", body: `{"action":"lock"}`, cookie: tok, origin: "http://evil.com"}); w.Code != 403 {
		t.Fatal("bad origin")
	}
	if w := do(h, req{method: "POST", path: "/api/action", body: `{"action":"lock"}`, cookie: tok, site: "cross-site"}); w.Code != 403 {
		t.Fatal("cross-site")
	}
	if w := do(h, req{method: "POST", path: "/api/action", body: `{"action":"lock"}`, cookie: tok, origin: "http://127.0.0.1:47800", site: "same-origin"}); w.Code != 200 {
		t.Fatalf("legit %d", w.Code)
	}
}

func TestLoginLockoutHTTP(t *testing.T) {
	_, h := setup(t)
	for i := 0; i < 5; i++ {
		if w := do(h, req{method: "POST", path: "/api/login", body: `{"pin":"000000x"}`}); w.Code != 401 {
			t.Fatalf("attempt %d: %d", i, w.Code)
		}
	}
	w := do(h, req{method: "POST", path: "/api/login", body: `{"pin":"Oila2026"}`})
	if w.Code != 429 {
		t.Fatalf("want 429 got %d", w.Code)
	}
	var j map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &j)
	if j["retryIn"].(float64) < 200 {
		t.Fatal("retryIn")
	}
}

func TestConfigFlow(t *testing.T) {
	s, h := setup(t)
	tok := login(t, h)
	w := do(h, req{method: "GET", path: "/api/status", cookie: tok})
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	var st struct {
		Config map[string]any `json:"config"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &st)
	cfg := st.Config
	cfg["childName"] = "Aziz"
	cfg["web"].(map[string]any)["block"] = []string{"https://www.TikTok.com/foryou"}
	cfg["paused"] = true // e'tiborsiz qolishi kerak
	b, _ := json.Marshal(cfg)
	if w := do(h, req{method: "PUT", path: "/api/config", body: string(b), cookie: tok}); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	c := s.A.Store.Config()
	if c.ChildName != "Aziz" || c.Web.Block[0] != "tiktok.com" || c.Paused {
		t.Fatalf("%+v", c)
	}
	// noto'g'ri qiymat
	cfg["limits"].(map[string]any)["daily"] = []int{-1, 0, 0, 0, 0, 0, 0}
	b, _ = json.Marshal(cfg)
	if w := do(h, req{method: "PUT", path: "/api/config", body: string(b), cookie: tok}); w.Code != 400 {
		t.Fatal("invalid config accepted")
	}
	// noma'lum maydon
	if w := do(h, req{method: "PUT", path: "/api/config", body: `{"evil":1}`, cookie: tok}); w.Code != 400 {
		t.Fatal("unknown field accepted")
	}
	// katta tana
	big := `{"childName":"` + strings.Repeat("a", 70000) + `"}`
	if w := do(h, req{method: "PUT", path: "/api/config", body: big, cookie: tok}); w.Code != 400 {
		t.Fatalf("big body %d", w.Code)
	}
}

func TestActionsAndPinChange(t *testing.T) {
	s, h := setup(t)
	tok := login(t, h)
	if w := do(h, req{method: "POST", path: "/api/action", body: `{"action":"lock"}`, cookie: tok}); w.Code != 200 || !s.A.Status().Locked {
		t.Fatal("lock")
	}
	if w := do(h, req{method: "POST", path: "/api/action", body: `{"action":"bonus","minutes":9999}`, cookie: tok}); w.Code != 400 {
		t.Fatal("bonus bounds")
	}
	if w := do(h, req{method: "POST", path: "/api/pin", body: `{"old":"bad-pin","new":"Yangi2026"}`, cookie: tok}); w.Code != 403 {
		t.Fatal("old pin check")
	}
	tok = login(t, h)
	if w := do(h, req{method: "POST", path: "/api/pin", body: `{"old":"Oila2026","new":"Yangi2026"}`, cookie: tok}); w.Code != 200 {
		t.Fatalf("pin change %s", w.Body)
	}
	// barcha sessiyalar bekor
	if w := do(h, req{method: "GET", path: "/api/status", cookie: tok}); w.Code != 401 {
		t.Fatal("sessions must be revoked after PIN change")
	}
	if w := do(h, req{method: "POST", path: "/api/login", body: `{"pin":"Yangi2026"}`}); w.Code != 200 {
		t.Fatal("new pin")
	}
}

func TestUninstallNeedsPIN(t *testing.T) {
	s, h := setup(t)
	called := make(chan bool, 1)
	s.A.UninstallFunc = func() error { called <- true; return nil }
	tok := login(t, h)
	if w := do(h, req{method: "POST", path: "/api/uninstall", body: `{"pin":"wrong-pin"}`, cookie: tok}); w.Code != 403 {
		t.Fatal("wrong pin")
	}
	if w := do(h, req{method: "POST", path: "/api/uninstall", body: `{"pin":"Oila2026"}`, cookie: tok}); w.Code != 200 {
		t.Fatal("uninstall")
	}
	select {
	case <-called:
	case <-time.After(2 * time.Second):
		t.Fatal("uninstall func not called")
	}
}
