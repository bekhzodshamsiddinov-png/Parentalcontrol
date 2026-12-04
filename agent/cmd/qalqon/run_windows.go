//go:build windows

package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/cookiejar"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"

	"qalqon/internal/agent"
	"qalqon/internal/auth"
	"qalqon/internal/console"
	"qalqon/internal/helper"
	"qalqon/internal/policy"
	"qalqon/internal/store"
	"qalqon/internal/winplat"
)

const consolePort = 47800

var interactive = false

func run(cmd string, args []string) error {
	if isSvc, _ := svc.IsWindowsService(); isSvc {
		return runService()
	}
	switch cmd {
	case "", "setup":
		interactive = true
		return wizard()
	case "install":
		return install(args)
	case "uninstall":
		return uninstall(args)
	case "uninstall-finish":
		return uninstallFinish()
	case "reset-pin":
		interactive = true
		return resetPIN()
	case "helper":
		return helper.Run(winplat.PipeName, nil)
	case "helper-demo":
		return helper.Run(winplat.PipeName, &agent.HelperResp{Child: "Aziz", Status: policy.Status{Locked: true, Reason: "limit", Message: "Bugungi ekran vaqti tugadi. Ertaga yana davom etasiz yoki ota-onangizdan vaqt so'rang."}})
	case "console", "panel":
		return openConsole()
	case "status":
		return status()
	case "dev":
		return runDev(args)
	case "version":
		fmt.Println("Qalqon", Version)
		return nil
	}
	return fmt.Errorf("noma'lum buyruq: %s", cmd)
}

func exitWait() {
	if interactive {
		fmt.Print("\nDavom etish uchun Enter tugmasini bosing...")
		bufio.NewReader(os.Stdin).ReadString('\n')
	}
}

// ---------------- Xizmat ----------------

type service struct{}

func runService() error {
	return svc.Run(winplat.ServiceName, &service{})
}

func (s *service) Execute(_ []string, req <-chan svc.ChangeRequest, st chan<- svc.Status) (bool, uint32) {
	st <- svc.Status{State: svc.StartPending}
	dir := winplat.DataDir()
	_ = os.MkdirAll(dir, 0o700)
	if err := winplat.SecureDataDir(dir); err != nil {
		log.Printf("data dir ACL: %v", err)
	}
	if f, err := os.OpenFile(filepath.Join(dir, "qalqon.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); err == nil {
		log.SetOutput(&capWriter{f: f, max: 5 << 20})
	}
	log.Printf("Qalqon %s ishga tushmoqda", Version)
	stor, err := store.Open(dir)
	if err != nil {
		log.Printf("store: %v — standart sozlamalar bilan davom etamiz", err)
		// Buzilgan fayllarni chetga olib, himoyani standart (qat'iy) holatda davom ettiramiz.
		for _, n := range []string{"config.json", "state.json"} {
			p := filepath.Join(dir, n)
			_ = os.Rename(p, p+".broken-"+time.Now().Format("20060102150405"))
		}
		stor, err = store.Open(dir)
		if err != nil {
			log.Printf("store: %v", err)
			return true, 1
		}
	}
	plat := winplat.New(dir)
	a := agent.New(stor, plat)
	cs := &console.Server{A: a, Port: consolePort}
	startListeners(a, plat, cs)
	a.UninstallFunc = func() error {
		log.Printf("o'chirish boshlandi")
		a.Stop()
		plat.StopHelper()
		plat.RestoreAll()
		return spawnDetached(winplat.ExePath(), "uninstall-finish")
	}
	go plat.ServePipe(a)
	a.Store.AddEvent(time.Now(), "system", "Himoya xizmati ishga tushdi", "")
	a.Start()
	st <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	for c := range req {
		switch c.Cmd {
		case svc.Interrogate:
			st <- c.CurrentStatus
		case svc.Stop, svc.Shutdown:
			st <- svc.Status{State: svc.StopPending}
			if c.Cmd == svc.Stop {
				// Faqat administrator to'xtata oladi; hodisa jurnalga yoziladi.
				a.Store.AddEvent(time.Now(), "tamper", "Himoya xizmati to'xtatildi", "")
			}
			close(stopListen)
			a.Stop()
			a.DNS.Close()
			cs.Close()
			plat.StopHelper()
			return false, 0
		}
	}
	return false, 0
}

var stopListen = make(chan struct{})

// capWriter — log fayli hajmi chegaradan oshsa, uni qisqartiradi (disk to'lib qolmasligi uchun).
type capWriter struct {
	mu  sync.Mutex
	f   *os.File
	max int64
	n   int64
}

func (w *capWriter) Write(b []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.n == 0 {
		if fi, err := w.f.Stat(); err == nil {
			w.n = fi.Size()
		}
	}
	if w.n+int64(len(b)) > w.max {
		_ = w.f.Truncate(0)
		_, _ = w.f.Seek(0, 0)
		w.n = 0
	}
	n, err := w.f.Write(b)
	w.n += int64(n)
	return n, err
}

// startListeners — DNS va panel portlarini egallaydi; muvaffaqiyatsiz bo'lsa, portni band qilgan
// foydalanuvchi jarayonini to'xtatib qayta urinadi (fonda, to'xtovsiz).
func startListeners(a *agent.Agent, plat *winplat.Platform, cs *console.Server) {
	tryDNS := func() bool {
		if err := a.DNS.Listen([]string{"127.0.0.1:53", "[::1]:53"}); err != nil {
			if k := winplat.KillPortSquatters(53); len(k) > 0 {
				a.Store.AddEvent(time.Now(), "tamper", fmt.Sprintf("53-portni egallagan jarayon to'xtatildi (PID %v)", k), "")
			}
			log.Printf("DNS listen: %v", err)
			return false
		}
		plat.DNSUp.Store(true)
		return true
	}
	tryConsole := func() bool {
		if err := cs.Listen(); err != nil {
			if k := winplat.KillPortSquatters(consolePort); len(k) > 0 {
				a.Store.AddEvent(time.Now(), "tamper", fmt.Sprintf("Panel portini egallagan jarayon to'xtatildi (PID %v)", k), "")
			}
			log.Printf("console: %v", err)
			return false
		}
		return true
	}
	dnsOK, conOK := tryDNS(), tryConsole()
	if dnsOK && conOK {
		return
	}
	go func() {
		for !(dnsOK && conOK) {
			select {
			case <-stopListen:
				return
			case <-time.After(2 * time.Second):
			}
			if !dnsOK {
				dnsOK = tryDNS()
			}
			if !conOK {
				conOK = tryConsole()
			}
		}
	}()
}

func spawnDetached(exe string, args ...string) error {
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x00000008 | 0x00000200 | 0x08000000} // DETACHED|NEW_GROUP|NO_WINDOW
	return cmd.Start()
}

// ---------------- O'rnatish ----------------

func isAdmin() bool {
	var tok windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_QUERY, &tok); err != nil {
		return false
	}
	defer tok.Close()
	return tok.IsElevated()
}

func elevate(args []string) error {
	exe, _ := os.Executable()
	verb, _ := windows.UTF16PtrFromString("runas")
	file, _ := windows.UTF16PtrFromString(exe)
	q := make([]string, len(args))
	for i, a := range args {
		q[i] = syscall.EscapeArg(a)
	}
	params, _ := windows.UTF16PtrFromString(strings.Join(q, " "))
	return windows.ShellExecute(0, verb, file, params, nil, windows.SW_NORMAL)
}

func serviceInstalled() bool {
	m, err := mgr.Connect()
	if err != nil {
		return false
	}
	defer m.Disconnect()
	s, err := m.OpenService(winplat.ServiceName)
	if err != nil {
		return false
	}
	s.Close()
	return true
}

func readSecret(prompt string) string {
	fmt.Print(prompt)
	h := windows.Handle(os.Stdin.Fd())
	var mode uint32
	if windows.GetConsoleMode(h, &mode) == nil {
		_ = windows.SetConsoleMode(h, mode&^windows.ENABLE_ECHO_INPUT)
		defer windows.SetConsoleMode(h, mode)
	}
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	fmt.Println()
	return strings.TrimRight(line, "\r\n")
}

func readLine(prompt string) string {
	fmt.Print(prompt)
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	return strings.TrimSpace(line)
}

func banner() {
	_ = windows.SetConsoleOutputCP(65001)
	fmt.Println("==============================================")
	fmt.Println("  QALQON — ota-ona nazorati  (v" + Version + ")")
	fmt.Println("==============================================")
}

func wizard() error {
	banner()
	if serviceInstalled() {
		fmt.Println("Qalqon allaqachon o'rnatilgan. Ota-ona paneli ochilmoqda...")
		return openConsole()
	}
	if !isAdmin() {
		fmt.Println("O'rnatish uchun administrator ruxsati kerak. Tasdiqlash oynasi ochiladi...")
		if err := elevate([]string{"setup"}); err != nil {
			return err
		}
		interactive = false
		return nil
	}
	fmt.Println()
	fmt.Println("Muhim: bola kompyuterga ODDIY (standart) foydalanuvchi hisobi bilan kirishi kerak.")
	fmt.Println("Agar bola hisobi administrator bo'lsa, u himoyani o'chirib qo'yishi mumkin.")
	fmt.Println()
	name := readLine("Farzandingiz ismi (masalan: Aziz): ")
	var pin string
	for {
		pin = readSecret("Ota-ona PIN kodi (kamida 6 belgi, bola bilmasin): ")
		if err := auth.ValidatePIN(pin); err != nil {
			fmt.Println("  ✗", err)
			continue
		}
		if readSecret("PIN kodni takrorlang: ") != pin {
			fmt.Println("  ✗ PIN kodlar mos emas")
			continue
		}
		break
	}
	if err := doInstall(pin, name); err != nil {
		return err
	}
	fmt.Println()
	fmt.Println("✓ Qalqon o'rnatildi va ishlayapti!")
	fmt.Println("  Ota-ona paneli: http://127.0.0.1:47800  (Start menyusida: “Qalqon — ota-ona paneli”)")
	_ = openConsole()
	return nil
}

func install(args []string) error {
	fs := flag.NewFlagSet("install", flag.ContinueOnError)
	pin := fs.String("pin", "", "ota-ona PIN kodi")
	name := fs.String("child", "", "bola ismi")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if !isAdmin() {
		return errors.New("administrator sifatida ishga tushiring")
	}
	if serviceInstalled() {
		return errors.New("allaqachon o'rnatilgan")
	}
	if err := auth.ValidatePIN(*pin); err != nil {
		return err
	}
	if err := doInstall(*pin, *name); err != nil {
		return err
	}
	fmt.Println("OK: o'rnatildi")
	return nil
}

func step(s string) { fmt.Println("  •", s) }

func doInstall(pin, child string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	step("Fayllar nusxalanmoqda")
	if err := os.MkdirAll(winplat.ProgramDir(), 0o755); err != nil {
		return err
	}
	if !strings.EqualFold(filepath.Clean(self), filepath.Clean(winplat.ExePath())) {
		if err := copyFile(self, winplat.ExePath()); err != nil {
			return err
		}
	}
	step("Ma'lumotlar papkasi himoyalanmoqda")
	dir := winplat.DataDir()
	// Oldindan mavjud papka (masalan, bola yaratgan) ishonchsiz — o'chirib, qaytadan yaratamiz.
	if _, err := os.Stat(dir); err == nil {
		if err := os.RemoveAll(dir); err != nil {
			return fmt.Errorf("eski papkani o'chirib bo'lmadi: %w", err)
		}
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	// Egasi SYSTEM, faqat SYSTEM va Administratorlar (SID orqali — til mustaqil)
	if err := winplat.SecureDataDir(dir); err != nil {
		return fmt.Errorf("icacls: %w", err)
	}
	st, err := store.Open(dir)
	if err != nil {
		return err
	}
	c := st.Config()
	if strings.TrimSpace(child) != "" {
		c.ChildName = child
	}
	if err := st.SetConfig(c); err != nil {
		return err
	}
	h, err := auth.NewHash(pin)
	if err != nil {
		return err
	}
	if err := st.UpdateNow(func(s *store.State) { s.PIN = h; s.Guard = auth.Guard{}; s.Installed = time.Now() }); err != nil {
		return err
	}
	step("Xizmat ro'yxatdan o'tkazilmoqda")
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	s, err := m.CreateService(winplat.ServiceName, winplat.ExePath(), mgr.Config{
		DisplayName:  winplat.DisplayName,
		Description:  "Saytlar, o'yinlar va ekran vaqtini nazorat qiladi. O'chirish uchun ota-ona PIN kodi kerak.",
		StartType:    mgr.StartAutomatic,
		ErrorControl: mgr.ErrorNormal,
	})
	if err != nil {
		return err
	}
	defer s.Close()
	_ = s.SetRecoveryActions([]mgr.RecoveryAction{
		{Type: mgr.ServiceRestart, Delay: 2 * time.Second},
		{Type: mgr.ServiceRestart, Delay: 5 * time.Second},
		{Type: mgr.ServiceRestart, Delay: 10 * time.Second},
	}, 3600)
	_ = s.SetRecoveryActionsOnNonCrashFailures(true)
	step("Xizmat ishga tushirilmoqda")
	if err := s.Start(); err != nil {
		return err
	}
	registerUninstall()
	createShortcut()
	step("Tekshirilmoqda")
	if err := waitConsole(20 * time.Second); err != nil {
		return err
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".new"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	out.Close()
	_ = os.Remove(dst)
	return os.Rename(tmp, dst)
}

const uninstallKey = `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\Qalqon`

func registerUninstall() {
	k, _, err := registry.CreateKey(registry.LOCAL_MACHINE, uninstallKey, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	exe := winplat.ExePath()
	_ = k.SetStringValue("DisplayName", winplat.DisplayName)
	_ = k.SetStringValue("DisplayVersion", Version)
	_ = k.SetStringValue("Publisher", "Qalqon")
	_ = k.SetStringValue("DisplayIcon", exe)
	_ = k.SetStringValue("InstallLocation", winplat.ProgramDir())
	_ = k.SetStringValue("UninstallString", `"`+exe+`" uninstall`)
	_ = k.SetDWordValue("NoModify", 1)
	_ = k.SetDWordValue("NoRepair", 1)
}

func shortcutPath() string {
	pd := os.Getenv("ProgramData")
	return filepath.Join(pd, `Microsoft\Windows\Start Menu\Programs`, "Qalqon — ota-ona paneli.url")
}

func createShortcut() {
	content := "[InternetShortcut]\r\nURL=http://127.0.0.1:47800/\r\nIconFile=" + winplat.ExePath() + "\r\nIconIndex=0\r\n"
	_ = os.WriteFile(shortcutPath(), []byte(content), 0o644)
}

func waitConsole(d time.Duration) error {
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", consolePort), time.Second)
		if err == nil {
			c.Close()
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return errors.New("xizmat javob bermadi — qalqon.log faylini tekshiring")
}

func openConsole() error {
	u, _ := windows.UTF16PtrFromString(fmt.Sprintf("http://127.0.0.1:%d/", consolePort))
	verb, _ := windows.UTF16PtrFromString("open")
	return windows.ShellExecute(0, verb, u, nil, nil, windows.SW_SHOWNORMAL)
}

// ---------------- O'chirish ----------------

func uninstall(args []string) error {
	fs := flag.NewFlagSet("uninstall", flag.ContinueOnError)
	pin := fs.String("pin", "", "ota-ona PIN kodi")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *pin == "" {
		interactive = true
		banner()
		*pin = readSecret("O'chirish uchun ota-ona PIN kodini kiriting: ")
	}
	// PIN xizmat orqali tekshiriladi (urinishlar hisobi bilan) — administrator huquqi shart emas.
	if err := uninstallViaService(*pin); err == nil {
		fmt.Println("✓ PIN tasdiqlandi. Qalqon o'chirilmoqda...")
		for i := 0; i < 60 && serviceInstalled(); i++ {
			time.Sleep(500 * time.Millisecond)
		}
		if serviceInstalled() {
			return errors.New("xizmat hali o'chirilmadi, bir daqiqadan so'ng tekshiring")
		}
		fmt.Println("✓ Qalqon o'chirildi. Internet sozlamalari asl holiga qaytarildi.")
		return nil
	} else if !errors.Is(err, errServiceDown) {
		return err
	}
	// Xizmat ishlamayapti — administrator mahalliy tekshiruv bilan o'chira oladi.
	if !isAdmin() {
		return errors.New("xizmat ishlamayapti; administrator sifatida qayta urinib ko'ring")
	}
	st, err := store.Open(winplat.DataDir())
	if err != nil {
		return err
	}
	s := st.State()
	if l, d := s.Guard.Locked(time.Now()); l {
		return fmt.Errorf("juda ko'p xato urinish, %d daqiqa kuting", int(d.Minutes())+1)
	}
	if !s.PIN.Verify(*pin) {
		_ = st.UpdateNow(func(x *store.State) { x.Guard.Fail(time.Now()) })
		return errors.New("PIN noto'g'ri")
	}
	plat := winplat.New(winplat.DataDir())
	plat.RestoreAll()
	return uninstallFinish()
}

var errServiceDown = errors.New("xizmat ishlamayapti")

func uninstallViaService(pin string) error {
	jar, _ := cookiejar.New(nil)
	cl := &http.Client{Jar: jar, Timeout: 10 * time.Second, Transport: &http.Transport{Proxy: nil}}
	base := fmt.Sprintf("http://127.0.0.1:%d", consolePort)
	post := func(path, body string) (*http.Response, error) {
		req, _ := http.NewRequestWithContext(context.Background(), "POST", base+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Qalqon", "1")
		return cl.Do(req)
	}
	pj := jsonString(pin)
	r, err := post("/api/login", `{"pin":`+pj+`}`)
	if err != nil {
		return errServiceDown
	}
	b, _ := io.ReadAll(io.LimitReader(r.Body, 4096))
	r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("%s", apiErr(b))
	}
	r, err = post("/api/uninstall", `{"pin":`+pj+`}`)
	if err != nil {
		return err
	}
	b, _ = io.ReadAll(io.LimitReader(r.Body, 4096))
	r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("%s", apiErr(b))
	}
	return nil
}

func uninstallFinish() error {
	time.Sleep(time.Second)
	if m, err := mgr.Connect(); err == nil {
		if s, err := m.OpenService(winplat.ServiceName); err == nil {
			_, _ = s.Control(svc.Stop)
			for i := 0; i < 40; i++ {
				q, err := s.Query()
				if err != nil || q.State == svc.Stopped {
					break
				}
				time.Sleep(250 * time.Millisecond)
			}
			_ = s.Delete()
			s.Close()
		}
		m.Disconnect()
	}
	// Qolgan yordamchi jarayonlari (faqat Program Files'dagi nusxa; o'zimiz va o'chirishni boshlagan buyruq emas)
	winplat.KillOtherInstances(winplat.ExePath())
	plat := winplat.New(winplat.DataDir())
	plat.RestoreAll()
	_ = registry.DeleteKey(registry.LOCAL_MACHINE, uninstallKey)
	_ = os.Remove(shortcutPath())
	_ = os.RemoveAll(winplat.DataDir())
	// Ishlayotgan exe ni o'chirish uchun kechiktirilgan buyruq
	dir := winplat.ProgramDir()
	script := "for /L %i in (1,1,15) do (ping -n 2 127.0.0.1 >nul & rmdir /S /Q \"" + dir + "\" 2>nul & if not exist \"" + dir + "\" exit /b 0)"
	cmdExe := filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")
	cmd := exec.Command(cmdExe)
	// cmd.exe \" ekranlashni tushunmaydi — buyruq qatori xom holda beriladi
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x00000008 | 0x08000000, CmdLine: `"` + cmdExe + `" /C ` + script}
	_ = cmd.Start()
	return nil
}

// resetPIN — PIN unutilganda yoki bola panelni bloklab qo'yganda: faqat administrator.
func resetPIN() error {
	banner()
	if !isAdmin() {
		fmt.Println("Administrator ruxsati so'ralmoqda...")
		interactive = false
		return elevate([]string{"reset-pin"})
	}
	if !serviceInstalled() {
		return errors.New("Qalqon o'rnatilmagan")
	}
	var pin string
	for {
		pin = readSecret("Yangi ota-ona PIN kodi: ")
		if err := auth.ValidatePIN(pin); err != nil {
			fmt.Println("  ✗", err)
			continue
		}
		if readSecret("Takrorlang: ") != pin {
			fmt.Println("  ✗ mos emas")
			continue
		}
		break
	}
	h, err := auth.NewHash(pin)
	if err != nil {
		return err
	}
	b, _ := json.Marshal(h)
	p := filepath.Join(winplat.DataDir(), agent.PINResetFile)
	if err := os.WriteFile(p+".tmp", b, 0o600); err != nil {
		return err
	}
	if err := os.Rename(p+".tmp", p); err != nil {
		return err
	}
	for i := 0; i < 40; i++ {
		time.Sleep(500 * time.Millisecond)
		if _, err := os.Stat(p); os.IsNotExist(err) {
			fmt.Println("✓ PIN yangilandi, bloklash olib tashlandi.")
			return nil
		}
	}
	fmt.Println("PIN fayli yozildi; xizmat uni 15 soniya ichida qo'llaydi.")
	return nil
}

func status() error {
	fmt.Println("O'rnatilgan:", serviceInstalled())
	r, err := (&net.Resolver{PreferGo: true, Dial: func(ctx context.Context, n, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, n, "127.0.0.1:53")
	}}).LookupHost(context.Background(), "pornhub.com")
	fmt.Println("DNS filtr (pornhub.com):", r, err)
	return nil
}
