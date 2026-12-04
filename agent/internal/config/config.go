// Package config — ota-ona tomonidan sozlanadigan siyosat (policy).
package config

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Kategoriyalar (veb-filtr).
const (
	CatAdult    = "adult"
	CatGambling = "gambling"
	CatGames    = "games"
	CatSocial   = "social"
	CatVideo    = "video"
	CatVPN      = "vpn"
	CatChat     = "chat"
)

// AllCategories — UI tartibi.
var AllCategories = []string{CatAdult, CatGambling, CatVPN, CatGames, CatSocial, CatVideo, CatChat}

type Bedtime struct {
	Enabled bool   `json:"enabled"`
	Start   string `json:"start"` // "21:30"
	End     string `json:"end"`   // "07:00"
}

type Limits struct {
	Enabled bool `json:"enabled"`
	// Daily — hafta kunlari bo'yicha daqiqa (0=Yakshanba ... 6=Shanba).
	Daily       [7]int  `json:"daily"`
	Bedtime     Bedtime `json:"bedtime"`
	WarnMinutes int     `json:"warnMinutes"`
}

type Web struct {
	Categories map[string]bool `json:"categories"`
	SafeSearch bool            `json:"safeSearch"`
	// YouTube: "off" | "moderate" | "strict"
	YouTube  string   `json:"youtube"`
	Block    []string `json:"block"`
	Allow    []string `json:"allow"`
	Upstream string   `json:"upstream"`
}

type AppRule struct {
	Name  string `json:"name"`  // ko'rinadigan nom
	Match string `json:"match"` // exe nomi ("steam.exe") yoki yo'l bo'lagi ("\\steamapps\\")
	Limit int    `json:"limit"` // 0 = doim bloklangan, >0 = kunlik daqiqa
}

type Apps struct {
	BlockGames bool      `json:"blockGames"` // o'rnatilgan o'yinlar ro'yxati
	Rules      []AppRule `json:"rules"`
}

type Protection struct {
	BlockDNSBypass  bool `json:"blockDnsBypass"`
	BrowserPolicies bool `json:"browserPolicies"`
	// BlockUnmanagedBrowsers — siyosatni qo'llab-quvvatlamaydigan brauzerlar (Opera, Vivaldi, Tor) va VPN ilovalarini yopish
	BlockUnmanagedBrowsers bool `json:"blockUnmanagedBrowsers"`
	SafeBoot               bool `json:"safeBoot"`
	// EnforceAdmins — vaqt/ilova cheklovlarini administrator hisoblariga ham qo'llash
	EnforceAdmins bool `json:"enforceAdmins"`
}

type Config struct {
	Version    int        `json:"version"`
	ChildName  string     `json:"childName"`
	Limits     Limits     `json:"limits"`
	Web        Web        `json:"web"`
	Apps       Apps       `json:"apps"`
	Protection Protection `json:"protection"`
	// Paused — ota-ona "Hozir qulflash" tugmasi.
	Paused bool `json:"paused"`
}

var Upstreams = []string{"cloudflare-family", "adguard-family", "cleanbrowsing-family"}

func Default() Config {
	return Config{
		Version:   1,
		ChildName: "Farzandim",
		Limits: Limits{
			Enabled:     true,
			Daily:       [7]int{240, 120, 120, 120, 120, 120, 240},
			Bedtime:     Bedtime{Enabled: true, Start: "22:00", End: "07:00"},
			WarnMinutes: 5,
		},
		Web: Web{
			Categories: map[string]bool{
				CatAdult: true, CatGambling: true, CatVPN: true,
				CatGames: false, CatSocial: false, CatVideo: false, CatChat: false,
			},
			SafeSearch: true,
			YouTube:    "moderate",
			Block:      []string{},
			Allow:      []string{},
			Upstream:   "cloudflare-family",
		},
		Apps: Apps{BlockGames: false, Rules: []AppRule{}},
		Protection: Protection{
			BlockDNSBypass:         true,
			BrowserPolicies:        true,
			BlockUnmanagedBrowsers: true,
			SafeBoot:               true,
		},
	}
}

var (
	hhmm       = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)
	domainRe   = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)+$`)
	appMatchRe = regexp.MustCompile(`^[\p{L}\p{N} ._\-\\()]{2,120}$`)
)

// ParseHHMM — "21:30" -> daqiqa (0..1439).
func ParseHHMM(s string) (int, error) {
	if !hhmm.MatchString(s) {
		return 0, fmt.Errorf("vaqt formati noto'g'ri: %q", s)
	}
	return int(s[0]-'0')*600 + int(s[1]-'0')*60 + int(s[3]-'0')*10 + int(s[4]-'0'), nil
}

// NormalizeDomain — foydalanuvchi kiritgan domen/URLni tozalaydi.
func NormalizeDomain(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	for _, p := range []string{"https://", "http://"} {
		s = strings.TrimPrefix(s, p)
	}
	if i := strings.IndexAny(s, "/?#:"); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimPrefix(s, "*.")
	s = strings.TrimPrefix(s, "www.")
	s = strings.TrimSuffix(s, ".")
	if len(s) > 253 || !domainRe.MatchString(s) {
		return "", fmt.Errorf("domen noto'g'ri: %q", s)
	}
	return s, nil
}

func cleanDomains(in []string) ([]string, error) {
	if len(in) > 2000 {
		return nil, errors.New("ro'yxat juda uzun (2000 dan ko'p)")
	}
	seen := map[string]bool{}
	out := []string{}
	for _, d := range in {
		n, err := NormalizeDomain(d)
		if err != nil {
			return nil, err
		}
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out, nil
}

// Validate — tekshiradi va normallashtiradi (ota-ona panelidan kelgan har bir o'zgarish uchun).
func (c *Config) Validate() error {
	if c.Version == 0 {
		c.Version = 1
	}
	c.ChildName = strings.TrimSpace(c.ChildName)
	if n := len([]rune(c.ChildName)); n == 0 || n > 40 {
		return errors.New("bola ismi 1–40 belgi bo'lishi kerak")
	}
	for i, m := range c.Limits.Daily {
		if m < 0 || m > 1440 {
			return fmt.Errorf("kunlik limit noto'g'ri (kun %d): %d", i, m)
		}
	}
	if c.Limits.WarnMinutes < 0 || c.Limits.WarnMinutes > 60 {
		return errors.New("ogohlantirish 0–60 daqiqa bo'lishi kerak")
	}
	if _, err := ParseHHMM(c.Limits.Bedtime.Start); err != nil {
		return err
	}
	if _, err := ParseHHMM(c.Limits.Bedtime.End); err != nil {
		return err
	}
	if c.Web.Categories == nil {
		c.Web.Categories = map[string]bool{}
	}
	known := map[string]bool{}
	for _, k := range AllCategories {
		known[k] = true
	}
	for k := range c.Web.Categories {
		if !known[k] {
			return fmt.Errorf("noma'lum kategoriya: %q", k)
		}
	}
	switch c.Web.YouTube {
	case "off", "moderate", "strict":
	case "":
		c.Web.YouTube = "moderate"
	default:
		return errors.New("YouTube rejimi noto'g'ri")
	}
	okUp := false
	for _, u := range Upstreams {
		okUp = okUp || u == c.Web.Upstream
	}
	if !okUp {
		return errors.New("DNS provayder noto'g'ri")
	}
	var err error
	if c.Web.Block, err = cleanDomains(c.Web.Block); err != nil {
		return err
	}
	if c.Web.Allow, err = cleanDomains(c.Web.Allow); err != nil {
		return err
	}
	if c.Apps.Rules == nil {
		c.Apps.Rules = []AppRule{}
	}
	if len(c.Apps.Rules) > 500 {
		return errors.New("ilova qoidalari juda ko'p")
	}
	for i := range c.Apps.Rules {
		r := &c.Apps.Rules[i]
		r.Match = strings.ToLower(strings.TrimSpace(r.Match))
		r.Name = strings.TrimSpace(r.Name)
		if r.Name == "" {
			r.Name = r.Match
		}
		if !appMatchRe.MatchString(r.Match) || len([]rune(r.Name)) > 60 {
			return fmt.Errorf("ilova qoidasi noto'g'ri: %q", r.Match)
		}
		if isProtectedProcess(r.Match) {
			return fmt.Errorf("tizim jarayonini bloklab bo'lmaydi: %q", r.Match)
		}
		if r.Limit < 0 || r.Limit > 1440 {
			return fmt.Errorf("ilova limiti noto'g'ri: %d", r.Limit)
		}
	}
	return nil
}

// Tizim uchun muhim jarayonlar — ularni hech qachon to'xtatmaymiz.
var protected = map[string]bool{
	"explorer.exe": true, "winlogon.exe": true, "csrss.exe": true, "lsass.exe": true,
	"services.exe": true, "svchost.exe": true, "smss.exe": true, "wininit.exe": true,
	"dwm.exe": true, "system": true, "qalqon.exe": true, "conhost.exe": true,
	"fontdrvhost.exe": true, "sihost.exe": true, "ctfmon.exe": true, "logonui.exe": true,
	"userinit.exe": true, "runtimebroker.exe": true, "searchhost.exe": true,
	"startmenuexperiencehost.exe": true, "shellexperiencehost.exe": true, "taskhostw.exe": true,
}

func isProtectedProcess(m string) bool {
	if protected[m] {
		return true
	}
	// Juda umumiy yo'l bo'laklari ham taqiqlanadi.
	switch strings.Trim(m, `\ .`) {
	case "", "windows", "c:", "program files", "program files (x86)", "system32", "exe", "users":
		return true
	}
	return false
}

// TrustedDirs — himoyalangan nomli jarayon faqat shu papkalardan ishga tushgan bo'lsa himoyalanadi
// (aks holda bola o'yinni "svchost.exe" deb qayta nomlab himoyani chetlab o'tishi mumkin).
// Faqat aniq papkalar (ichki papkalar emas: C:\Windows\Temp, \Tasks kabi bola yoza oladigan joylar chiqarib tashlanadi).
var TrustedDirs = []string{`c:\windows`, `c:\windows\system32`, `c:\windows\syswow64`, `c:\program files\qalqon`}

// IsProtectedProcess — nomi tizim jarayoni VA yo'li ishonchli papkada (yo'l noma'lum bo'lsa — himoyalangan).
func IsProtectedProcess(exe, path string) bool {
	if !protected[strings.ToLower(exe)] {
		return false
	}
	if path == "" {
		return true
	}
	p := strings.ToLower(path)
	i := strings.LastIndex(p, `\`)
	if i < 0 {
		return false
	}
	dir := p[:i]
	for _, d := range TrustedDirs {
		if dir == d {
			return true
		}
	}
	return false
}
