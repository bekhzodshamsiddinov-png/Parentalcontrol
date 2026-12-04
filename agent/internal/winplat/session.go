//go:build windows

package winplat

import (
	"errors"
	"os"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"qalqon/internal/agent"
)

var (
	wtsapi               = windows.NewLazySystemDLL("wtsapi32.dll")
	procWTSDisconnect    = wtsapi.NewProc("WTSDisconnectSession")
	procWTSQuerySessInfo = wtsapi.NewProc("WTSQuerySessionInformationW")
)

const (
	wtsConnectState  = 8
	wtsSessionInfoEx = 25
)

// sessionScreenLocked — WTSSessionInfoEx orqali (yordamchiga ishonmasdan) ekran qulflanganini aniqlaydi.
func sessionScreenLocked(id uint32) bool {
	var buf *byte
	var n uint32
	r, _, _ := procWTSQuerySessInfo.Call(0, uintptr(id), wtsSessionInfoEx, uintptr(unsafe.Pointer(&buf)), uintptr(unsafe.Pointer(&n)))
	if r == 0 || buf == nil || n < 16 {
		return false
	}
	defer windows.WTSFreeMemory(uintptr(unsafe.Pointer(buf)))
	// WTSINFOEXW: Level(4) + WTSINFOEX_LEVEL1_W{SessionId(4), SessionState(4), SessionFlags(4) ...}
	flags := *(*int32)(unsafe.Add(unsafe.Pointer(buf), 12))
	return flags == 0 // WTS_SESSIONSTATE_LOCK
}

func sessionActive(id uint32) bool {
	var buf *uint32
	var n uint32
	r, _, _ := procWTSQuerySessInfo.Call(0, uintptr(id), wtsConnectState, uintptr(unsafe.Pointer(&buf)), uintptr(unsafe.Pointer(&n)))
	if r == 0 || buf == nil {
		return false
	}
	state := *buf
	windows.WTSFreeMemory(uintptr(unsafe.Pointer(buf)))
	return state == 0 // WTSActive
}

func (p *Platform) ActiveSession() (agent.Session, bool) {
	id := windows.WTSGetActiveConsoleSessionId()
	if id == 0xFFFFFFFF || id == 0 || !sessionActive(id) {
		return agent.Session{}, false
	}
	var tok windows.Token
	if err := windows.WTSQueryUserToken(id, &tok); err != nil {
		return agent.Session{}, false // hech kim kirmagan (kirish ekrani)
	}
	defer tok.Close()
	s := agent.Session{ID: id}
	if u, err := tok.GetTokenUser(); err == nil {
		if acc, dom, _, err := u.User.Sid.LookupAccount(""); err == nil {
			s.User = dom + `\` + acc
		}
	}
	s.IsAdmin = tokenIsAdmin(tok)
	s.ScreenLocked = sessionScreenLocked(id)
	return s, true
}

// tokenIsAdmin — UAC bilan cheklangan tokenda ham Administrators guruhini aniqlaydi.
func tokenIsAdmin(tok windows.Token) bool {
	admins, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	if err != nil {
		return false
	}
	g, err := tok.GetTokenGroups()
	if err != nil {
		return false
	}
	for _, x := range g.AllGroups() {
		if x.Sid.Equals(admins) {
			return true
		}
	}
	return false
}

func (p *Platform) Disconnect(id uint32) error {
	r, _, err := procWTSDisconnect.Call(0, uintptr(id), 0)
	if r == 0 {
		return err
	}
	return nil
}

// ---- Yordamchi jarayon (bola sessiyasidagi qulf oynasi) ----

type helperState struct {
	pid     uint32
	handle  windows.Handle
	session uint32
	started time.Time
}

// HelperPID — ishonchli yordamchi PID (pipe tekshiruvi uchun).
func (p *Platform) HelperPID() uint32 {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.helperAlive() { // o'lgan yordamchi PID'i qayta ishlatilgan bo'lsa ishonilmaydi
		return 0
	}
	return p.helper.pid
}

func (p *Platform) helperAlive() bool {
	if p.helper.handle == 0 {
		return false
	}
	ev, err := windows.WaitForSingleObject(p.helper.handle, 0)
	if err != nil || ev == windows.WAIT_OBJECT_0 {
		windows.CloseHandle(p.helper.handle)
		p.helper = helperState{}
		return false
	}
	return true
}

// Helper jarayoni uchun DACL: foydalanuvchi uni to'xtata olmaydi, xotirasiga yoza olmaydi.
const helperSDDL = "O:SYG:SYD:(A;;GA;;;SY)(A;;GA;;;BA)(A;;0x101000;;;IU)(A;;0x101000;;;OW)"

func (p *Platform) EnsureHelper(sessionID uint32) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.helperAlive() {
		if p.helper.session == sessionID {
			return
		}
		_ = windows.TerminateProcess(p.helper.handle, 0)
		windows.CloseHandle(p.helper.handle)
		p.helper = helperState{}
	}
	if err := p.launchHelper(sessionID); err != nil {
		p.Logf("helper: %v", err)
	}
}

func (p *Platform) launchHelper(sessionID uint32) error {
	var tok windows.Token
	if err := windows.WTSQueryUserToken(sessionID, &tok); err != nil {
		return err
	}
	defer tok.Close()
	var env *uint16
	if err := windows.CreateEnvironmentBlock(&env, tok, false); err != nil {
		env = nil
	} else {
		defer windows.DestroyEnvironmentBlock(env)
	}
	exe := p.ExePath
	if _, err := os.Stat(exe); err != nil {
		exe, _ = os.Executable()
	}
	app, _ := windows.UTF16PtrFromString(exe)
	cmd, _ := windows.UTF16PtrFromString(`"` + exe + `" helper`)
	desk, _ := windows.UTF16PtrFromString(`winsta0\default`)
	si := &windows.StartupInfo{Desktop: desk}
	si.Cb = uint32(unsafe.Sizeof(*si))
	pi := &windows.ProcessInformation{}
	var psa, tsa *windows.SecurityAttributes
	if sd, err := windows.SecurityDescriptorFromString(helperSDDL); err == nil {
		psa = &windows.SecurityAttributes{SecurityDescriptor: sd}
		psa.Length = uint32(unsafe.Sizeof(*psa))
		tsa = &windows.SecurityAttributes{SecurityDescriptor: sd}
		tsa.Length = uint32(unsafe.Sizeof(*tsa))
	}
	flags := uint32(windows.CREATE_UNICODE_ENVIRONMENT | windows.CREATE_NO_WINDOW)
	err := windows.CreateProcessAsUser(tok, app, cmd, psa, tsa, false, flags, env, nil, si, pi)
	if err != nil && psa != nil {
		// zaxira: himoya DACLsiz
		err = windows.CreateProcessAsUser(tok, app, cmd, nil, nil, false, flags, env, nil, si, pi)
	}
	if err != nil {
		return err
	}
	windows.CloseHandle(pi.Thread)
	p.helper = helperState{pid: pi.ProcessId, handle: pi.Process, session: sessionID, started: time.Now()}
	return nil
}

// StopHelper — o'chirishda.
func (p *Platform) StopHelper() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.helper.handle != 0 {
		_ = windows.TerminateProcess(p.helper.handle, 0)
		windows.CloseHandle(p.helper.handle)
		p.helper = helperState{}
	}
}

var errNoSession = errors.New("faol sessiya yo'q")

var _ = syscall.Getpid
