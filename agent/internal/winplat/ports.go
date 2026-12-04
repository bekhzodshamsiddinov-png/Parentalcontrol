//go:build windows

package winplat

import (
	"os/exec"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
)

// KillPortSquatters — xizmat portlarini (53, 47800) egallab olgan foydalanuvchi jarayonlarini to'xtatadi.
// Bola xizmat qayta ishga tushayotgan 2 soniyada o'z DNS/panel serverini ochib qo'yishining oldini oladi.
func KillPortSquatters(ports ...int) []uint32 {
	cmd := exec.Command(sys32("netstat.exe"), "-ano")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	self := windows.GetCurrentProcessId()
	var killed []uint32
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) < 4 {
			continue
		}
		local := f[1]
		i := strings.LastIndex(local, ":")
		if i < 0 {
			continue
		}
		port, err := strconv.Atoi(local[i+1:])
		if err != nil {
			continue
		}
		match := false
		for _, p := range ports {
			match = match || p == port
		}
		if !match {
			continue
		}
		pid64, err := strconv.ParseUint(f[len(f)-1], 10, 32)
		if err != nil {
			continue
		}
		pid := uint32(pid64)
		var sess uint32
		if pid <= 4 || pid == self || windows.ProcessIdToSessionId(pid, &sess) != nil || sess == 0 {
			continue // tizim xizmatlariga tegilmaydi
		}
		if h, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, pid); err == nil {
			if windows.TerminateProcess(h, 1) == nil {
				killed = append(killed, pid)
			}
			windows.CloseHandle(h)
		}
	}
	return killed
}

// KillOtherInstances — o'chirishda: Program Files'dagi qalqon.exe nusxalarini (yordamchi) to'xtatadi.
func KillOtherInstances(exePath string) {
	p := &Platform{}
	procs, err := p.Processes()
	if err != nil {
		return
	}
	want := strings.ToLower(exePath)
	for _, pr := range procs {
		if pr.Path == want {
			if h, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, pr.PID); err == nil {
				_ = windows.TerminateProcess(h, 0)
				windows.CloseHandle(h)
			}
		}
	}
}
