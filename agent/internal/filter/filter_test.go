package filter

import (
	"testing"

	"qalqon/internal/config"
)

func TestDecide(t *testing.T) {
	c := config.Default()
	c.Web.Block = []string{"example.org"}
	c.Web.Allow = []string{"good.vpn-school.uz"}
	c.Web.Categories[config.CatGames] = true
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	m := New(c)
	cases := []struct {
		d   string
		act Action
		cat string
	}{
		{"pornhub.com", Block, "adult"},
		{"WWW.PornHub.com.", Block, "adult"},
		{"cdn.xvideos.com", Block, "adult"},
		{"uz.1xbet-mirror777.com", Block, "gambling"},
		{"mostbet-uz.top", Block, "gambling"},
		{"www.roblox.com", Block, "games"},
		{"store.steampowered.com", Block, "games"},
		{"sub.example.org", Block, "custom"},
		{"example.org", Block, "custom"},
		{"notexample.org", Allow, ""},
		{"nordvpn.com", Block, "vpn"},
		{"free-vpn-download.net", Block, "vpn"},
		{"good.vpn-school.uz", Allow, ""},
		{"dns.google", Block, "vpn"},
		{"use-application-dns.net", NXDomain, "doh"},
		{"kun.uz", Allow, ""},
		{"dns.alidns.com", Block, "vpn"},
		{"doh.unknown-resolver.net", Block, "vpn"},
		{"dns.my-private-resolver.org", Block, "vpn"},
		{"dns.msftncsi.com", Allow, ""},
		{"dohod.ru", Allow, ""},
		{"telegram.org", Allow, ""},
		{"mail.google.com", Allow, ""},
	}
	for _, tc := range cases {
		d := m.Decide(tc.d)
		if d.Action != tc.act || (tc.cat != "" && d.Category != tc.cat) {
			t.Errorf("%s: got %+v want %v/%s", tc.d, d, tc.act, tc.cat)
		}
	}
	for host, target := range map[string]string{
		"www.google.com":  "forcesafesearch.google.com",
		"google.co.uz":    "forcesafesearch.google.com",
		"www.youtube.com": "restrictmoderate.youtube.com",
		"m.youtube.com":   "restrictmoderate.youtube.com",
		"www.bing.com":    "strict.bing.com",
		"duckduckgo.com":  "safe.duckduckgo.com",
		"yandex.uz":       "familysearch.yandex.ru",
	} {
		d := m.Decide(host)
		if d.Action != Rewrite || d.Target != target {
			t.Errorf("%s: got %+v want rewrite %s", host, d, target)
		}
	}
}

func TestVideoCategoryBeatsSafeSearch(t *testing.T) {
	c := config.Default()
	c.Web.Categories[config.CatVideo] = true
	m := New(c)
	if d := m.Decide("www.youtube.com"); d.Action != Block {
		t.Fatalf("youtube should be blocked when video category on: %+v", d)
	}
}

func TestSafeSearchOff(t *testing.T) {
	c := config.Default()
	c.Web.SafeSearch = false
	c.Web.YouTube = "off"
	m := New(c)
	if d := m.Decide("www.google.com"); d.Action != Allow {
		t.Fatal(d)
	}
	if d := m.Decide("www.youtube.com"); d.Action != Allow {
		t.Fatal(d)
	}
}

func TestListsLoaded(t *testing.T) {
	for _, c := range config.AllCategories {
		if BuiltinCount(c) < 5 {
			t.Errorf("list %s too small", c)
		}
	}
}

func TestGoogleSafeSearchAnyTLD(t *testing.T) {
	c := config.Default()
	c.Web.SafeSearch = true
	m := New(c)
	for _, h := range []string{"www.google.fr", "google.co.in", "www.google.com.br", "google.uz"} {
		if d := m.Decide(h); d.Action != Rewrite || d.Target != "forcesafesearch.google.com" {
			t.Fatalf("%s: %+v", h, d)
		}
	}
	for _, h := range []string{"google.example.org", "mail.google.fr", "googleapis.com", "google.co.evil.com"} {
		if d := m.Decide(h); d.Action == Rewrite {
			t.Fatalf("%s must not rewrite: %+v", h, d)
		}
	}
}
