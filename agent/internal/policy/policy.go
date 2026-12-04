// Package policy — vaqt limitlari, uxlash vaqti va ilova qoidalarini baholash.
package policy

import (
	"fmt"
	"strings"
	"time"

	"qalqon/internal/config"
	"qalqon/internal/store"
)

const Unlimited = 1440

type Status struct {
	Locked    bool   `json:"locked"`
	Reason    string `json:"reason"` // limit | bedtime | paused | ""
	Used      int    `json:"used"`
	Limit     int    `json:"limit"`     // bonus bilan; -1 = cheksiz
	Remaining int    `json:"remaining"` // -1 = cheksiz
	Warn      bool   `json:"warn"`
	BedtimeIn int    `json:"bedtimeIn"` // uxlash vaqtigacha daqiqa; -1 = yo'q
	Until     string `json:"until"`     // qulf qachon ochiladi (HH:MM) yoki ""
	Message   string `json:"message"`
}

func minutesOfDay(t time.Time) int { return t.Hour()*60 + t.Minute() }

func fmtHM(m int) string { return fmt.Sprintf("%02d:%02d", (m/60)%24, m%60) }

// InBedtime — hozir uxlash vaqtimi; agar yo'q bo'lsa, unga necha daqiqa qolgan.
func InBedtime(b config.Bedtime, now time.Time) (in bool, startsIn int) {
	if !b.Enabled {
		return false, -1
	}
	s, err1 := config.ParseHHMM(b.Start)
	e, err2 := config.ParseHHMM(b.End)
	if err1 != nil || err2 != nil || s == e {
		return false, -1
	}
	n := minutesOfDay(now)
	if s < e {
		in = n >= s && n < e
	} else {
		in = n >= s || n < e
	}
	if in {
		return true, 0
	}
	d := s - n
	if d < 0 {
		d += 1440
	}
	return false, d
}

// Evaluate — joriy holat.
func Evaluate(c config.Config, u store.DayUsage, now time.Time) Status {
	st := Status{Used: u.Minutes, Limit: -1, Remaining: -1, BedtimeIn: -1}
	if c.Limits.Enabled {
		daily := c.Limits.Daily[int(now.Weekday())]
		if daily < Unlimited {
			st.Limit = daily + u.Bonus
			st.Remaining = max(st.Limit-u.Minutes, 0)
		}
	}
	inBed, bedIn := false, -1
	if c.Limits.Enabled {
		inBed, bedIn = InBedtime(c.Limits.Bedtime, now)
	}
	st.BedtimeIn = bedIn
	switch {
	case c.Paused:
		st.Locked, st.Reason = true, "paused"
		st.Message = "Ota-onangiz kompyuterni vaqtincha qulfladi."
	case inBed:
		st.Locked, st.Reason = true, "bedtime"
		st.Until = c.Limits.Bedtime.End
		st.Message = "Uxlash vaqti. Kompyuter " + st.Until + " da ochiladi. Xayrli tun!"
	case st.Remaining == 0:
		st.Locked, st.Reason = true, "limit"
		st.Until = "00:00"
		st.Message = "Bugungi ekran vaqti tugadi. Ertaga yana davom etasiz yoki ota-onangizdan vaqt so'rang."
	}
	if !st.Locked && c.Limits.WarnMinutes > 0 {
		w := c.Limits.WarnMinutes
		if (st.Remaining >= 0 && st.Remaining <= w) || (bedIn >= 0 && bedIn <= w) {
			st.Warn = true
			left := st.Remaining
			if bedIn >= 0 && (left < 0 || bedIn < left) {
				left = bedIn
			}
			st.Message = fmt.Sprintf("Diqqat: %d daqiqadan keyin kompyuter qulflanadi. Ishingizni saqlang.", left)
		}
	}
	_ = fmtHM
	return st
}

// Proc — ishlayotgan jarayon.
type Proc struct {
	PID     uint32
	Name    string // exe nomi, kichik harflarda
	Path    string // to'liq yo'l, kichik harflarda ("" bo'lishi mumkin)
	Session uint32
}

var gameExes = map[string]bool{
	"steam.exe": true, "steamwebhelper.exe": true, "epicgameslauncher.exe": true,
	"robloxplayerbeta.exe": true, "robloxplayerlauncher.exe": true, "robloxstudiobeta.exe": true,
	"minecraft.exe": true, "minecraftlauncher.exe": true, "minecraft.windows.exe": true,
	"riotclientservices.exe": true, "leagueclient.exe": true, "league of legends.exe": true,
	"valorant.exe": true, "valorant-win64-shipping.exe": true, "fortniteclient-win64-shipping.exe": true,
	"fortnitelauncher.exe": true, "gta5.exe": true, "playgtav.exe": true, "csgo.exe": true, "cs2.exe": true, "dota2.exe": true,
	"tslgame.exe": true, "genshinimpact.exe": true, "yuanshen.exe": true, "battle.net.exe": true, "origin.exe": true,
	"eadesktop.exe": true, "ubisoftconnect.exe": true, "upc.exe": true, "galaxyclient.exe": true,
	"wargaminggamecenter.exe": true, "lgc.exe": true, "worldoftanks.exe": true, "brawlhalla.exe": true, "rocketleague.exe": true,
	"overwatch.exe": true, "r5apex.exe": true, "hd-player.exe": true, "bluestacks.exe": true, "hd-frontend.exe": true,
	"dnplayer.exe": true, "ldplayer.exe": true, "nox.exe": true, "memu.exe": true, "androidemulator.exe": true,
	"androidemulatoren.exe": true, "appmarket.exe": true, "gameloop.exe": true, "standoff2.exe": true,
	"terraria.exe": true, "among us.exe": true, "fallguys_client.exe": true, "rainbowsix.exe": true,
	"warzone.exe": true, "cod.exe": true, "pubg.exe": true, "freefire.exe": true, "msi app player.exe": true,
	"xboxpcapp.exe": true, "gamebar.exe": false,
}

var gamePaths = []string{
	`\steamapps\common\`, `\epic games\`, `\riot games\`, `\roblox\versions\`, `\minecraft launcher\`,
	`\xboxgames\`, `\bluestacks`, `\ldplayer`, `\txgameassistant\`, `\gameloop\`, `\wargaming.net\`,
	`\ubisoft game launcher\games\`, `\ea games\`, `\gog galaxy\games\`, `\hoyoplay\`, `\genshin impact\`,
	`\memu\`, `\nox\bin\`,
}

// Ota-ona siyosatlarini qo'llab-quvvatlamaydigan brauzerlar va administrator huquqisiz ishlaydigan VPN/proksi ilovalari.
var bypassExes = map[string]bool{
	"opera.exe": true, "opera_gx.exe": true, "librewolf.exe": true, "waterfox.exe": true, "mullvadbrowser.exe": true,
	"thorium.exe": true, "palemoon.exe": true, "seamonkey.exe": true, "torch.exe": true, "ucbrowser.exe": true, "launcher.exe": false, "vivaldi.exe": true, "tor.exe": true,
	"psiphon3.exe": true, "psiphon.exe": true, "psiphon-tunnel-core.exe": true, "lantern.exe": true, "ultrasurf.exe": true,
	"u.exe": false, "hola.exe": true, "browsec.exe": true, "outline-client.exe": false, "dnscrypt-proxy.exe": true,
	"cloudflare warp.exe": true, "warp-svc.exe": false, "proxifier.exe": true, "v2rayn.exe": true, "v2ray.exe": true,
	"xray.exe": true, "nekoray.exe": true, "nekobox.exe": true, "clash.exe": true, "clash-verge.exe": true,
	"clash for windows.exe": true, "hiddify.exe": true, "sing-box.exe": true, "shadowsocks.exe": true, "ss-local.exe": true,
	"trojan.exe": true, "goodbyedpi.exe": true, "zapret.exe": true, "winws.exe": true, "byedpi.exe": true, "spoofdpi.exe": true,
}

var bypassPaths = []string{`\tor browser\`, `\programs\opera`, `\psiphon`, `\librewolf\`, `\waterfox\`, `\mullvad browser\`, `\v2rayn`, `\nekoray`, `\hiddify`, `\goodbyedpi`, `\zapret`}

// IsBypassTool — filtrni chetlab o'tish vositasi.
func IsBypassTool(p Proc) bool {
	if bypassExes[p.Name] {
		return true
	}
	for _, f := range bypassPaths {
		if p.Path != "" && strings.Contains(p.Path, f) {
			return true
		}
	}
	return false
}

// IsBuiltinGame — o'rnatilgan o'yinlar ro'yxatiga mos keladimi.
func IsBuiltinGame(p Proc) bool {
	if gameExes[p.Name] {
		return true
	}
	for _, f := range gamePaths {
		if p.Path != "" && strings.Contains(p.Path, f) {
			return true
		}
	}
	return false
}

// MatchRule — jarayonga mos ota-ona qoidasi (nil bo'lishi mumkin).
func MatchRule(c config.Config, p Proc) *config.AppRule {
	for i := range c.Apps.Rules {
		r := &c.Apps.Rules[i]
		m := r.Match
		if strings.Contains(m, `\`) {
			if p.Path != "" && strings.Contains(p.Path, m) {
				return r
			}
			continue
		}
		if p.Name == m || strings.TrimSuffix(p.Name, ".exe") == strings.TrimSuffix(m, ".exe") {
			return r
		}
	}
	return nil
}

// Verdict — jarayon bilan nima qilish kerak.
type Verdict struct {
	Kill   bool
	Count  string // daqiqa hisoblanadigan kalit ("" — hisoblanmaydi)
	Reason string
}

// JudgeProcess — qulflangan holat, qoidalar va kunlik ilova limitlarini hisobga oladi.
func JudgeProcess(c config.Config, u store.DayUsage, locked bool, p Proc) Verdict {
	if p.Session == 0 || config.IsProtectedProcess(p.Name, p.Path) {
		return Verdict{}
	}
	if c.Protection.BlockUnmanagedBrowsers && IsBypassTool(p) {
		return Verdict{Kill: true, Reason: p.Name + ": filtrni chetlab o'tadigan brauzer/VPN bloklangan"}
	}
	r := MatchRule(c, p)
	game := IsBuiltinGame(p)
	if r != nil {
		key := r.Match
		if r.Limit == 0 {
			return Verdict{Kill: true, Reason: r.Name + " bloklangan"}
		}
		if u.Apps[key] >= r.Limit {
			return Verdict{Kill: true, Reason: r.Name + ": bugungi limit tugadi"}
		}
		if locked && game {
			return Verdict{Kill: true, Reason: r.Name + ": kompyuter qulflangan"}
		}
		return Verdict{Count: key}
	}
	if game && c.Apps.BlockGames {
		return Verdict{Kill: true, Reason: p.Name + " (o'yin) bloklangan"}
	}
	if game && locked {
		return Verdict{Kill: true, Reason: p.Name + ": kompyuter qulflangan"}
	}
	if locked && p.Name == "taskmgr.exe" {
		return Verdict{Kill: true, Reason: "qulf vaqtida Vazifa menejeri"}
	}
	return Verdict{}
}
