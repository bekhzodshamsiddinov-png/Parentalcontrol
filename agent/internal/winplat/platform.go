//go:build windows

// Package winplat — Windows uchun platforma: DNS sozlash, firewall, brauzer siyosatlari,
// jarayonlar, foydalanuvchi sessiyasi va qulf oynasini ishga tushirish.
package winplat

import (
	"encoding/json"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"

	"qalqon/internal/agent"
	"qalqon/internal/config"
)

const (
	ServiceName = "Qalqon"
	DisplayName = "Qalqon — ota-ona nazorati"
)

// Paths — o'rnatish joylari.
func ProgramDir() string {
	pf := os.Getenv("ProgramFiles")
	if pf == "" {
		pf = `C:\Program Files`
	}
	return filepath.Join(pf, "Qalqon")
}

func DataDir() string {
	pd := os.Getenv("ProgramData")
	if pd == "" {
		pd = `C:\ProgramData`
	}
	return filepath.Join(pd, "Qalqon")
}

func ExePath() string { return filepath.Join(ProgramDir(), "qalqon.exe") }

type regBackup struct {
	Exists bool   `json:"exists"`
	Type   uint32 `json:"type"`
	Str    string `json:"str,omitempty"`
	Num    uint32 `json:"num,omitempty"`
}

type dnsBackup struct {
	V4 string `json:"v4"` // ro'yxatdan olingan statik NameServer qiymati ("" = DHCP)
	V6 string `json:"v6"`
}

type backup struct {
	DNS map[string]dnsBackup `json:"dns"` // adapter GUID -> asl qiymat
	Reg map[string]regBackup `json:"reg"` // "key|value" -> asl qiymat
}

type Platform struct {
	mu      sync.Mutex
	bk      backup
	bkPath  string
	DNSUp   atomic.Bool
	helper  helperState
	Logf    func(string, ...any)
	ExePath string
}

func New(dataDir string) *Platform {
	p := &Platform{bkPath: filepath.Join(dataDir, "backup.json"), Logf: log.Printf, ExePath: ExePath()}
	p.bk = backup{DNS: map[string]dnsBackup{}, Reg: map[string]regBackup{}}
	if b, err := os.ReadFile(p.bkPath); err == nil {
		_ = json.Unmarshal(b, &p.bk)
	}
	if p.bk.DNS == nil {
		p.bk.DNS = map[string]dnsBackup{}
	}
	if p.bk.Reg == nil {
		p.bk.Reg = map[string]regBackup{}
	}
	return p
}

func (p *Platform) saveBackup() {
	b, _ := json.MarshalIndent(p.bk, "", "  ")
	tmp := p.bkPath + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err == nil {
		_ = os.Rename(tmp, p.bkPath)
	}
}

// Enforce — har 30 soniyada: DNS, firewall, siyosatlar.
func (p *Platform) Enforce(c config.Config) []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	var warn []string
	if p.DNSUp.Load() {
		if err := p.enforceDNS(); err != nil {
			warn = append(warn, "DNS sozlamasi: "+err.Error())
		}
	} else {
		warn = append(warn, "Mahalliy DNS filtr ishga tushmadi (53-port band bo'lishi mumkin) — saytlar filtrlanmayapti.")
	}
	// DNS ishlamasa ham firewall olib tashlanmaydi (fail-closed).
	if c.Protection.BlockDNSBypass {
		if err := ensureFirewall(); err != nil {
			warn = append(warn, "Firewall: "+err.Error())
		}
	} else {
		removeFirewall()
	}
	if c.Protection.BrowserPolicies {
		p.applyPolicies(c)
	} else {
		p.restorePolicies()
	}
	if c.Protection.SafeBoot {
		setSafeBoot(true)
	} else {
		setSafeBoot(false)
	}
	return warn
}

// RestoreAll — o'chirishda: hamma narsani asl holiga qaytaradi.
func (p *Platform) RestoreAll() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.restoreDNS()
	removeFirewall()
	p.restorePolicies()
	setSafeBoot(false)
	flushDNS()
}

func (p *Platform) FlushDNS() { flushDNS() }

var _ agent.Platform = (*Platform)(nil)

// hidden — konsol oynasini ko'rsatmasdan buyruq ishga tushiradi.
func hidden(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return &cmdErr{name: name, args: args, out: string(out), err: err}
	}
	return nil
}

type cmdErr struct {
	name string
	args []string
	out  string
	err  error
}

func (e *cmdErr) Error() string {
	o := e.out
	if len(o) > 200 {
		o = o[:200]
	}
	return e.name + " " + e.err.Error() + ": " + o
}

func sys32(n string) string {
	w := os.Getenv("SystemRoot")
	if w == "" {
		w = `C:\Windows`
	}
	return filepath.Join(w, "System32", n)
}

// SecureDataDir — ma'lumotlar papkasi egasini SYSTEM qiladi va faqat SYSTEM/Administratorlarga ruxsat beradi.
// (Bola papkani o'rnatishdan oldin yaratib, egasi sifatida ruxsatlarni o'zgartira olmasligi uchun —
// xizmat har ishga tushganda qayta qo'llanadi.)
func SecureDataDir(dir string) error {
	ic := sys32("icacls.exe")
	if err := hidden(ic, dir, "/setowner", "*S-1-5-18", "/T", "/C", "/Q"); err != nil {
		return err
	}
	// Ruxsatlar faqat papkaga qo'yiladi ((OI)(CI) fayllarga qo'llanmaydi), ichidagilar esa undan meros oladi.
	if err := hidden(ic, dir, "/inheritance:r", "/grant:r", "*S-1-5-18:(OI)(CI)F", "*S-1-5-32-544:(OI)(CI)F", "/C", "/Q"); err != nil {
		return err
	}
	if ents, _ := os.ReadDir(dir); len(ents) > 0 {
		return hidden(ic, filepath.Join(dir, "*"), "/reset", "/T", "/C", "/Q")
	}
	return nil
}
