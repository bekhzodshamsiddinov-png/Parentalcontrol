//go:build windows

package winplat

import (
	"errors"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"

	"qalqon/internal/policy"
)

func (p *Platform) Processes() ([]policy.Proc, error) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(snap)
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	if err := windows.Process32First(snap, &e); err != nil {
		return nil, err
	}
	self := windows.GetCurrentProcessId()
	var out []policy.Proc
	for {
		pid := e.ProcessID
		if pid > 4 && pid != self {
			var sess uint32
			if windows.ProcessIdToSessionId(pid, &sess) == nil && sess != 0 {
				out = append(out, policy.Proc{
					PID:     pid,
					Name:    strings.ToLower(windows.UTF16ToString(e.ExeFile[:])),
					Path:    strings.ToLower(imagePath(pid)),
					Session: sess,
				})
			}
		}
		if err := windows.Process32Next(snap, &e); err != nil {
			break
		}
	}
	return out, nil
}

func imagePath(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, 1024)
	n := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &n); err != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

func (p *Platform) Kill(pid uint32) error {
	if pid <= 4 || pid == windows.GetCurrentProcessId() {
		return errors.New("himoyalangan jarayon")
	}
	p.mu.Lock()
	hp := p.helper.pid
	p.mu.Unlock()
	if pid == hp {
		return errors.New("yordamchi")
	}
	h, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, pid)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	return windows.TerminateProcess(h, 1)
}
