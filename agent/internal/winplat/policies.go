//go:build windows

package winplat

import (
	"strings"

	"golang.org/x/sys/windows/registry"

	"qalqon/internal/config"
)

type regVal struct {
	key   string
	name  string
	str   string
	num   uint32
	isStr bool
}

func desiredPolicies(c config.Config) []regVal {
	yt := uint32(0)
	switch c.Web.YouTube {
	case "moderate":
		yt = 1
	case "strict":
		yt = 2
	}
	ss := uint32(0)
	if c.Web.SafeSearch {
		ss = 1
	}
	var v []regVal
	chromium := func(key, incognitoName string) {
		v = append(v,
			regVal{key: key, name: "DnsOverHttpsMode", str: "off", isStr: true},
			regVal{key: key, name: incognitoName, num: 1},
			regVal{key: key, name: "BrowserGuestModeEnabled", num: 0},
			regVal{key: key, name: "ForceGoogleSafeSearch", num: ss},
			regVal{key: key, name: "ForceYouTubeRestrict", num: yt},
			// Proksi orqali DNS filtrini aylanib o'tishni yopadi (kengaytmalar ham proksini o'zgartira olmaydi)
			regVal{key: key, name: "ProxyMode", str: "direct", isStr: true},
		)
	}
	chromium(`SOFTWARE\Policies\Google\Chrome`, "IncognitoModeAvailability")
	chromium(`SOFTWARE\Policies\Microsoft\Edge`, "InPrivateModeAvailability")
	chromium(`SOFTWARE\Policies\YandexBrowser`, "IncognitoModeAvailability")
	chromium(`SOFTWARE\Policies\BraveSoftware\Brave`, "IncognitoModeAvailability")
	chromium(`SOFTWARE\Policies\Chromium`, "IncognitoModeAvailability") // ungoogled/portable Chromium
	bing := uint32(0)
	if c.Web.SafeSearch {
		bing = 2
	}
	v = append(v,
		regVal{key: `SOFTWARE\Policies\Microsoft\Edge`, name: "ForceBingSafeSearch", num: bing},
		regVal{key: `SOFTWARE\Policies\BraveSoftware\Brave`, name: "TorDisabled", num: 1},
		regVal{key: `SOFTWARE\Policies\BraveSoftware\Brave`, name: "BraveVPNDisabled", num: 1},
		regVal{key: `SOFTWARE\Policies\Mozilla\Firefox`, name: "DisablePrivateBrowsing", num: 1},
		regVal{key: `SOFTWARE\Policies\Mozilla\Firefox\DNSOverHTTPS`, name: "Enabled", num: 0},
		regVal{key: `SOFTWARE\Policies\Mozilla\Firefox\DNSOverHTTPS`, name: "Locked", num: 1},
		regVal{key: `SOFTWARE\Policies\Mozilla\Firefox\Proxy`, name: "Mode", str: "none", isStr: true},
		regVal{key: `SOFTWARE\Policies\Mozilla\Firefox\Proxy`, name: "Locked", num: 1},
		// Windows proksi sozlamasi foydalanuvchi bo'yicha emas, kompyuter bo'yicha (bola o'zgartira olmaydi)
		regVal{key: `SOFTWARE\Policies\Microsoft\Windows\CurrentVersion\Internet Settings`, name: "ProxySettingsPerUser", num: 0},
		regVal{key: `SOFTWARE\Policies\Microsoft\Internet Explorer\Control Panel`, name: "Proxy", num: 1},
		// Windows'ning o'z DoH sozlamasi
		regVal{key: `SYSTEM\CurrentControlSet\Services\Dnscache\Parameters`, name: "EnableAutoDoh", num: 0},
	)
	return v
}

func (p *Platform) applyPolicies(c config.Config) {
	dirty := false
	for _, r := range desiredPolicies(c) {
		id := r.key + "|" + r.name
		k, _, err := registry.CreateKey(registry.LOCAL_MACHINE, r.key, registry.QUERY_VALUE|registry.SET_VALUE)
		if err != nil {
			continue
		}
		if _, ok := p.bk.Reg[id]; !ok {
			b := regBackup{}
			if s, t, err := k.GetStringValue(r.name); err == nil {
				b = regBackup{Exists: true, Type: t, Str: s}
			} else if n, t, err := k.GetIntegerValue(r.name); err == nil {
				b = regBackup{Exists: true, Type: t, Num: uint32(n)}
			}
			p.bk.Reg[id] = b
			dirty = true
		}
		if r.isStr {
			if cur, _, err := k.GetStringValue(r.name); err != nil || cur != r.str {
				_ = k.SetStringValue(r.name, r.str)
			}
		} else {
			if cur, _, err := k.GetIntegerValue(r.name); err != nil || uint32(cur) != r.num {
				_ = k.SetDWordValue(r.name, r.num)
			}
		}
		k.Close()
	}
	if dirty {
		p.saveBackup()
	}
}

func (p *Platform) restorePolicies() {
	if len(p.bk.Reg) == 0 {
		return
	}
	// Faqat biz o'zimiz o'zgartiradigan qiymatlar tiklanadi (zaxira fayli soxtalashtirilgan bo'lsa ham boshqa kalitlarga yozilmaydi).
	known := map[string]bool{}
	for _, r := range desiredPolicies(config.Default()) {
		known[r.key+"|"+r.name] = true
	}
	for id, b := range p.bk.Reg {
		if !known[id] {
			continue
		}
		i := strings.LastIndex(id, "|")
		if i < 0 {
			continue
		}
		key, name := id[:i], id[i+1:]
		k, err := registry.OpenKey(registry.LOCAL_MACHINE, key, registry.SET_VALUE)
		if err != nil {
			continue
		}
		switch {
		case !b.Exists:
			_ = k.DeleteValue(name)
		case b.Type == registry.SZ || b.Type == registry.EXPAND_SZ:
			_ = k.SetStringValue(name, b.Str)
		default:
			_ = k.SetDWordValue(name, b.Num)
		}
		k.Close()
	}
	p.bk.Reg = map[string]regBackup{}
	p.saveBackup()
}

func setSafeBoot(on bool) {
	for _, mode := range []string{"Minimal", "Network"} {
		path := `SYSTEM\CurrentControlSet\Control\SafeBoot\` + mode + `\` + ServiceName
		if on {
			k, _, err := registry.CreateKey(registry.LOCAL_MACHINE, path, registry.SET_VALUE)
			if err == nil {
				_ = k.SetStringValue("", "Service")
				k.Close()
			}
		} else {
			_ = registry.DeleteKey(registry.LOCAL_MACHINE, path)
		}
	}
}
