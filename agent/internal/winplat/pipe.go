//go:build windows

package winplat

import (
	"encoding/json"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"qalqon/internal/agent"
)

const PipeName = `\\.\pipe\qalqon-helper`

// Pipe: SYSTEM va adminlar to'liq, interaktiv foydalanuvchilar o'qish/yozish (yangi instance yarata olmaydi).
const pipeSDDL = "D:(A;;GA;;;SY)(A;;GA;;;BA)(A;;0x12019b;;;IU)"

// ServePipe — yordamchi bilan aloqa. Bloklovchi; alohida goroutine'da chaqiring.
func (p *Platform) ServePipe(a *agent.Agent) {
	name, _ := windows.UTF16PtrFromString(PipeName)
	first := true
	for {
		var sa *windows.SecurityAttributes
		if sd, err := windows.SecurityDescriptorFromString(pipeSDDL); err == nil {
			sa = &windows.SecurityAttributes{SecurityDescriptor: sd}
			sa.Length = uint32(unsafe.Sizeof(*sa))
		}
		flags := uint32(windows.PIPE_ACCESS_DUPLEX)
		if first {
			flags |= windows.FILE_FLAG_FIRST_PIPE_INSTANCE
		}
		h, err := windows.CreateNamedPipe(name, flags,
			windows.PIPE_TYPE_MESSAGE|windows.PIPE_READMODE_MESSAGE|windows.PIPE_WAIT|windows.PIPE_REJECT_REMOTE_CLIENTS,
			windows.PIPE_UNLIMITED_INSTANCES, 8192, 8192, 0, sa)
		if err != nil {
			p.Logf("pipe: %v", err)
			time.Sleep(5 * time.Second)
			continue
		}
		first = false
		if err := windows.ConnectNamedPipe(h, nil); err != nil && err != windows.ERROR_PIPE_CONNECTED {
			windows.CloseHandle(h)
			continue
		}
		go p.handlePipe(h, a)
	}
}

func (p *Platform) handlePipe(h windows.Handle, a *agent.Agent) {
	defer windows.CloseHandle(h)
	defer windows.DisconnectNamedPipe(h)
	var pid uint32
	_ = windows.GetNamedPipeClientProcessId(h, &pid)
	buf := make([]byte, 8192)
	var n uint32
	if err := windows.ReadFile(h, buf, &n, nil); err != nil || n == 0 {
		return
	}
	var req agent.HelperReq
	if json.Unmarshal(buf[:n], &req) != nil {
		return
	}
	trusted := pid != 0 && pid == p.HelperPID()
	resp := a.HandleHelper(req, trusted)
	out, _ := json.Marshal(resp)
	var w uint32
	_ = windows.WriteFile(h, out, &w, nil)
	_ = windows.FlushFileBuffers(h)
}
