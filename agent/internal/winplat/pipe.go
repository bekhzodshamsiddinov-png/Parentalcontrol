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
	create := func() (windows.Handle, error) {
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
		if err == nil {
			first = false
		}
		return h, err
	}
	var next windows.Handle
	for {
		h := next
		next = 0
		if h == 0 {
			var err error
			if h, err = create(); err != nil {
				p.Logf("pipe: %v", err)
				time.Sleep(5 * time.Second)
				continue
			}
		}
		if err := windows.ConnectNamedPipe(h, nil); err != nil && err != windows.ERROR_PIPE_CONNECTED {
			windows.CloseHandle(h)
			continue
		}
		// Keyingi nusxa darhol yaratiladi — pipe nomi hech qachon bo'sh qolmaydi (bola nomni egallab ololmaydi).
		next, _ = create()
		// Mijoz PID darhol tekshiriladi: faqat xizmat o'zi ishga tushirgan yordamchi bilan gaplashamiz.
		// Begona ulanishlar o'qilmasdan yopiladi (bloklovchi ReadFile bilan iplarni to'ldirib xizmatni qulatib bo'lmaydi).
		var pid uint32
		_ = windows.GetNamedPipeClientProcessId(h, &pid)
		if pid == 0 || pid != p.HelperPID() {
			_ = windows.DisconnectNamedPipe(h)
			windows.CloseHandle(h)
			continue
		}
		select {
		case pipeSem <- struct{}{}:
			go func() { defer func() { <-pipeSem }(); p.handlePipe(h, a) }()
		default:
			_ = windows.DisconnectNamedPipe(h)
			windows.CloseHandle(h)
		}
	}
}

var pipeSem = make(chan struct{}, 4)

func (p *Platform) handlePipe(h windows.Handle, a *agent.Agent) {
	defer windows.CloseHandle(h)
	defer windows.DisconnectNamedPipe(h)
	buf := make([]byte, 8192)
	var n uint32
	if err := windows.ReadFile(h, buf, &n, nil); err != nil || n == 0 {
		return
	}
	var req agent.HelperReq
	if json.Unmarshal(buf[:n], &req) != nil {
		return
	}
	resp := a.HandleHelper(req, true)
	out, _ := json.Marshal(resp)
	var w uint32
	_ = windows.WriteFile(h, out, &w, nil)
	_ = windows.FlushFileBuffers(h)
}
