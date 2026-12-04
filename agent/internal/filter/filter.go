// Package filter — domen bo'yicha qaror: ruxsat / bloklash / SafeSearch qayta yo'naltirish.
package filter

import (
	"bufio"
	"embed"
	"strings"

	"qalqon/internal/config"
)

//go:embed lists/*.txt
var listsFS embed.FS

type Action int

const (
	Allow Action = iota
	Block
	Rewrite  // SafeSearch: boshqa xostga CNAME
	NXDomain // masalan Firefox DoH "canary" domeni
)

type Decision struct {
	Action   Action
	Category string // bloklangan bo'lsa: kategoriya yoki "custom"
	Target   string // Rewrite uchun
}

var keywords = map[string][]string{
	config.CatGambling: {"1xbet", "1xstavka", "mostbet", "melbet", "pin-up", "pinup", "casino", "kazino", "betwinner", "22bet", "linebet", "parimatch", "olimpbet", "fonbet", "leonbet", "vavada", "azino", "slotv", "joycasino"},
	config.CatAdult:    {"porn", "xvideos", "xnxx", "xhamster", "hentai", "onlyfans", "redtube", "youporn", "brazzers", "sexcam", "xxx"},
	config.CatVPN:      {"vpn", "proxy"},
}

// vpn/proxy kalit so'zi bo'lsa ham bloklanmaydigan zarur domenlar (korporativ VPN portallari va h.k. emas, faqat istisnolar)
var keywordExceptions = map[string]bool{
	"wpad": true,
}

var builtin map[string]map[string]bool // category -> domain set

func init() {
	builtin = map[string]map[string]bool{}
	for _, c := range config.AllCategories {
		f, err := listsFS.Open("lists/" + c + ".txt")
		if err != nil {
			panic(err)
		}
		set := map[string]bool{}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			l := strings.TrimSpace(sc.Text())
			if l == "" || strings.HasPrefix(l, "#") {
				continue
			}
			set[strings.ToLower(l)] = true
		}
		f.Close()
		builtin[c] = set
	}
}

// BuiltinCount — UI uchun statistika.
func BuiltinCount(cat string) int { return len(builtin[cat]) }

var googleHosts = []string{"google.com", "google.co.uz", "google.uz", "google.ru", "google.kz", "google.com.tr", "google.de", "google.co.uk", "google.com.ua", "google.by", "google.tj", "google.kg", "google.az", "google.ae"}

type Matcher struct {
	allow      map[string]bool
	block      map[string]string // domain -> category
	kw         map[string][]string
	rewrite    map[string]string // exact host -> target
	blockDoH   bool
	safeGoogle bool
}

// isGoogleSearch — www.google.<har qanday mamlakat domeni> (google.fr, google.co.in, google.com.br ...).
func isGoogleSearch(h string) bool {
	h = strings.TrimPrefix(h, "www.")
	if !strings.HasPrefix(h, "google.") {
		return false
	}
	parts := strings.Split(strings.TrimPrefix(h, "google."), ".")
	switch len(parts) {
	case 1:
		return len(parts[0]) >= 2 && len(parts[0]) <= 3
	case 2:
		return (parts[0] == "co" || parts[0] == "com") && len(parts[1]) == 2
	}
	return false
}

// New — konfiguratsiyadan Matcher yaratadi.
func New(c config.Config) *Matcher {
	m := &Matcher{allow: map[string]bool{}, block: map[string]string{}, kw: map[string][]string{}, rewrite: map[string]string{}}
	for _, d := range c.Web.Allow {
		m.allow[d] = true
	}
	for _, cat := range config.AllCategories {
		if !c.Web.Categories[cat] {
			continue
		}
		for d := range builtin[cat] {
			if _, ok := m.block[d]; !ok {
				m.block[d] = cat
			}
		}
		if k := keywords[cat]; k != nil {
			m.kw[cat] = k
		}
		if cat == config.CatVPN {
			m.blockDoH = true
		}
	}
	for _, d := range c.Web.Block {
		m.block[d] = "custom"
	}
	if c.Web.SafeSearch {
		m.safeGoogle = true
		for _, g := range googleHosts {
			m.rewrite[g] = "forcesafesearch.google.com"
			m.rewrite["www."+g] = "forcesafesearch.google.com"
		}
		for _, b := range []string{"bing.com", "www.bing.com"} {
			m.rewrite[b] = "strict.bing.com"
		}
		for _, d := range []string{"duckduckgo.com", "www.duckduckgo.com", "start.duckduckgo.com", "html.duckduckgo.com"} {
			m.rewrite[d] = "safe.duckduckgo.com"
		}
		for _, y := range []string{"yandex.ru", "www.yandex.ru", "yandex.uz", "www.yandex.uz", "yandex.com", "www.yandex.com", "yandex.kz", "ya.ru", "www.ya.ru"} {
			m.rewrite[y] = "familysearch.yandex.ru"
		}
	}
	yt := ""
	switch c.Web.YouTube {
	case "moderate":
		yt = "restrictmoderate.youtube.com"
	case "strict":
		yt = "restrict.youtube.com"
	}
	if yt != "" {
		for _, h := range []string{"www.youtube.com", "youtube.com", "m.youtube.com", "youtubei.googleapis.com", "youtube.googleapis.com", "www.youtube-nocookie.com"} {
			m.rewrite[h] = yt
		}
	}
	return m
}

// Decide — so'ralgan domen uchun qaror.
func (m *Matcher) Decide(name string) Decision {
	name = strings.TrimSuffix(strings.ToLower(name), ".")
	if name == "" {
		return Decision{Action: Allow}
	}
	// Firefox: bu domen NXDOMAIN qaytarsa, avtomatik DoH o'chadi.
	if name == "use-application-dns.net" {
		return Decision{Action: NXDomain, Category: "doh"}
	}
	// Apple iCloud Private Relay ham shu usulda o'chiriladi.
	if name == "mask.icloud.com" || name == "mask-h2.icloud.com" {
		return Decision{Action: NXDomain, Category: "vpn"}
	}
	if suffixIn(name, m.allow) {
		return Decision{Action: Allow}
	}
	if cat, ok := suffixCat(name, m.block); ok {
		return Decision{Action: Block, Category: cat}
	}
	if m.blockDoH && looksLikeResolver(name) {
		return Decision{Action: Block, Category: config.CatVPN}
	}
	for cat, words := range m.kw {
		for _, w := range words {
			if strings.Contains(name, w) && !keywordExceptions[name] {
				return Decision{Action: Block, Category: cat}
			}
		}
	}
	if t, ok := m.rewrite[name]; !ok && m.safeGoogle && isGoogleSearch(name) {
		return Decision{Action: Rewrite, Target: "forcesafesearch.google.com"}
	} else if ok {
		return Decision{Action: Rewrite, Target: t}
	}
	return Decision{Action: Allow}
}

// looksLikeResolver — ro'yxatda yo'q DoH/DoT serverlari odatda "dns.", "doh.", "dot." bilan boshlanadi.
func looksLikeResolver(name string) bool {
	if strings.HasSuffix(name, "msftncsi.com") || strings.HasSuffix(name, "msftconnecttest.com") {
		return false // Windows internet tekshiruvi
	}
	first, _, ok := strings.Cut(name, ".")
	if !ok {
		return false
	}
	switch first {
	case "dns", "doh", "dot", "dns1", "dns2", "dns3", "dns64", "doh1", "doh2", "dnsovertls", "dns-over-https", "secure-dns", "securedns", "family-dns", "dns-family":
		return true
	}
	return strings.Contains(name, "dnscrypt") || strings.Contains(name, "-doh.") || strings.Contains(name, ".doh.")
}

func suffixIn(name string, set map[string]bool) bool {
	for {
		if set[name] {
			return true
		}
		i := strings.IndexByte(name, '.')
		if i < 0 {
			return false
		}
		name = name[i+1:]
	}
}

func suffixCat(name string, set map[string]string) (string, bool) {
	for {
		if c, ok := set[name]; ok {
			return c, true
		}
		i := strings.IndexByte(name, '.')
		if i < 0 {
			return "", false
		}
		name = name[i+1:]
	}
}
