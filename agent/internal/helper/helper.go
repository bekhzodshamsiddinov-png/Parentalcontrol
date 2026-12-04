//go:build windows

// Package helper — bola sessiyasida ishlaydigan yordamchi: qulf oynasi, ogohlantirishlar, vaqt so'rash.
package helper

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"qalqon/internal/agent"
)

type ui struct {
	mu        sync.Mutex
	resp      agent.HelperResp
	lastSeq   uint64
	overlay   windows.HWND
	toast     windows.HWND
	toastText string
	toastTill time.Time
	reqMsg    string
	buttons   []button
	warned    bool
	pipe      string
	demo      bool
}

type button struct {
	r       rect
	minutes int
}

var app = &ui{}

// Run — yordamchini ishga tushiradi (bloklovchi). pipe — xizmat pipe nomi.
func Run(pipe string, demo *agent.HelperResp) error {
	// Eslatma: mutex ishlatilmaydi — bola oldindan mutex yaratib yordamchini to'xtatib qo'ya olmasin.
	// Bitta nusxani xizmatning o'zi kafolatlaydi.
	pSetProcessDPIAware.Call()
	app.pipe = pipe
	if demo != nil {
		app.demo = true
		app.resp = *demo
	}
	var inst windows.Handle
	_ = windows.GetModuleHandleEx(0, nil, &inst)
	cur, _, _ := pLoadCursor.Call(0, idcArrow)
	for _, cls := range []string{"QalqonOverlay", "QalqonToast"} {
		wc := wndClassEx{WndProc: windows.NewCallback(wndProc), Instance: inst, Cursor: windows.Handle(cur), ClassName: utf16(cls)}
		wc.Size = uint32(unsafe.Sizeof(wc))
		pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	}
	x, y, w, h := virtualScreen()
	ov, _, _ := pCreateWindowEx.Call(wsExTopmost|wsExToolWindow, uintptr(unsafe.Pointer(utf16("QalqonOverlay"))), uintptr(unsafe.Pointer(utf16("Qalqon"))),
		wsPopup, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, uintptr(inst), 0)
	sw, sh := metric(smCXScreen), metric(smCYScreen)
	tw, th := int32(420), int32(110)
	ts, _, _ := pCreateWindowEx.Call(wsExTopmost|wsExToolWindow|wsExNoActivate, uintptr(unsafe.Pointer(utf16("QalqonToast"))), uintptr(unsafe.Pointer(utf16("Qalqon"))),
		wsPopup, uintptr(sw-tw-24), uintptr(sh-th-72), uintptr(tw), uintptr(th), 0, 0, uintptr(inst), 0)
	app.overlay, app.toast = windows.HWND(ov), windows.HWND(ts)
	pSetTimer.Call(ov, 1, 700, 0)  // qayta "eng ustida" qilish
	pSetTimer.Call(ov, 2, 3000, 0) // xizmatdan holat olish
	go poll()
	var m2 msg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m2)), 0, 0, 0)
		if int32(r) <= 0 {
			return nil
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m2)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m2)))
	}
}

func poll() {
	for {
		if !app.demo {
			req := agent.HelperReq{Type: "heartbeat", Idle: idleSeconds(), WsLocked: workstationLocked(), OverlayOK: overlayOK()}
			app.mu.Lock()
			req.LastSeq = app.lastSeq
			app.mu.Unlock()
			if resp, err := call(app.pipe, req); err == nil {
				app.mu.Lock()
				app.resp = resp
				for _, n := range resp.Notices {
					if n.Seq > app.lastSeq {
						app.lastSeq = n.Seq
						app.toastText = n.Text
						app.toastTill = time.Now().Add(6 * time.Second)
					}
				}
				if resp.Status.Warn && !app.warned {
					app.warned = true
					app.toastText = resp.Status.Message
					app.toastTill = time.Now().Add(10 * time.Second)
				}
				if !resp.Status.Warn {
					app.warned = false
				}
				app.mu.Unlock()
			}
		}
		pPostMessage.Call(uintptr(app.overlay), wmApp, 0, 0)
		time.Sleep(3 * time.Second)
	}
}

func call(pipe string, req agent.HelperReq) (agent.HelperResp, error) {
	var resp agent.HelperResp
	f, err := os.OpenFile(pipe, os.O_RDWR, 0)
	if err != nil {
		return resp, err
	}
	defer f.Close()
	// Server haqiqiy xizmat ekanini tekshiramiz (sessiya 0): bola soxta pipe server ochgan bo'lsa, gaplashmaymiz.
	var spid, ssid uint32
	if err := windows.GetNamedPipeServerProcessId(windows.Handle(f.Fd()), &spid); err != nil {
		return resp, err
	}
	if err := windows.ProcessIdToSessionId(spid, &ssid); err != nil || ssid != 0 {
		return resp, fmt.Errorf("pipe server ishonchsiz (PID %d)", spid)
	}
	b, _ := json.Marshal(req)
	if _, err := f.Write(b); err != nil {
		return resp, err
	}
	buf := make([]byte, 65536)
	n, err := f.Read(buf)
	if err != nil {
		return resp, err
	}
	err = json.Unmarshal(buf[:n], &resp)
	return resp, err
}

func refresh() {
	app.mu.Lock()
	locked := app.resp.Status.Locked
	showToast := time.Now().Before(app.toastTill) && app.toastText != "" && !locked
	app.mu.Unlock()
	if locked {
		// Har safar to'liq geometriya va holat qayta o'rnatiladi (boshqa jarayon oynani surib/kichraytirib qo'ysa ham)
		if r, _, _ := pIsIconic.Call(uintptr(app.overlay)); r != 0 {
			pShowWindow.Call(uintptr(app.overlay), swRestore)
		}
		pShowWindow.Call(uintptr(app.overlay), swShow)
		// Shaffof/qatlamli qilib qo'yilgan bo'lsa, asl uslub qaytariladi
		pSetWindowLong.Call(uintptr(app.overlay), gwlExStyle, wsExTopmost|wsExToolWindow)
		x, y, w, h := virtualScreen()
		pSetWindowPos.Call(uintptr(app.overlay), hwndTopmost, uintptr(x), uintptr(y), uintptr(w), uintptr(h), swpShowWindow)
		pSetForeground.Call(uintptr(app.overlay))
		pInvalidateRect.Call(uintptr(app.overlay), 0, 0)
	} else {
		pShowWindow.Call(uintptr(app.overlay), swHide)
		app.mu.Lock()
		app.reqMsg = ""
		app.mu.Unlock()
	}
	if showToast {
		pShowWindow.Call(uintptr(app.toast), swShowNA)
		pSetWindowPos.Call(uintptr(app.toast), hwndTopmost, 0, 0, 0, 0, 0x0001|0x0002|swpNoActivate)
		pInvalidateRect.Call(uintptr(app.toast), 0, 0)
	} else {
		pShowWindow.Call(uintptr(app.toast), swHide)
	}
}

func virtualScreen() (x, y, w, h int32) {
	x, y, w, h = metric(smXVirtual), metric(smYVirtual), metric(smCXVirtual), metric(smCYVirtual)
	if w == 0 {
		x, y, w, h = 0, 0, metric(smCXScreen), metric(smCYScreen)
	}
	return
}

// overlayOK — qulf holatida oyna ko'rinib, butun ekranni qoplab turibdimi.
func overlayOK() bool {
	app.mu.Lock()
	locked := app.resp.Status.Locked
	app.mu.Unlock()
	if !locked {
		return true
	}
	if v, _, _ := pIsWindowVisible.Call(uintptr(app.overlay)); v == 0 {
		return false
	}
	if ic, _, _ := pIsIconic.Call(uintptr(app.overlay)); ic != 0 {
		return false
	}
	if ex, _, _ := pGetWindowLong.Call(uintptr(app.overlay), gwlExStyle); ex&(wsExLayered|wsExTransparent) != 0 {
		return false
	}
	var r rect
	pGetWindowRect.Call(uintptr(app.overlay), uintptr(unsafe.Pointer(&r)))
	x, y, w, h := virtualScreen()
	return r.Left <= x && r.Top <= y && r.Right >= x+w && r.Bottom >= y+h
}

// workstationLocked — Windows ekrani qulflangan (Win+L) bo'lsa kirish stoli ochilmaydi.
func workstationLocked() bool {
	d, _, _ := pOpenInputDesktop.Call(0, 0, 0x0100) // DESKTOP_SWITCHDESKTOP
	if d == 0 {
		return true
	}
	pCloseDesktop.Call(d)
	return false
}

func wndProc(hwnd windows.HWND, m uint32, wp, lp uintptr) uintptr {
	switch m {
	case wmTimer, wmApp:
		refresh()
		return 0
	case wmPaint:
		if hwnd == app.overlay {
			paintOverlay(hwnd)
		} else {
			paintToast(hwnd)
		}
		return 0
	case wmLButtonUp:
		if hwnd == app.overlay {
			x, y := int32(int16(lp&0xffff)), int32(int16((lp>>16)&0xffff))
			click(x, y)
		} else {
			app.mu.Lock()
			app.toastTill = time.Time{}
			app.mu.Unlock()
			refresh()
		}
		return 0
	case wmClose:
		return 0 // Alt+F4 ishlamaydi
	case wmSysCommand:
		if wp&0xFFF0 == 0xF060 { // SC_CLOSE
			return 0
		}
	}
	r, _, _ := pDefWindowProc.Call(uintptr(hwnd), uintptr(m), wp, lp)
	return r
}

func click(x, y int32) {
	app.mu.Lock()
	btns := app.buttons
	app.mu.Unlock()
	for _, b := range btns {
		if x >= b.r.Left && x <= b.r.Right && y >= b.r.Top && y <= b.r.Bottom {
			go func(min int) {
				msg := fmt.Sprintf("So'rov yuborildi: +%d daqiqa. Ota-onangiz javobini kuting.", min)
				if !app.demo {
					resp, err := call(app.pipe, agent.HelperReq{Type: "request", Minutes: min, Reason: "Qulf oynasidan so'rov"})
					if err != nil {
						msg = "Xizmat bilan aloqa yo'q"
					} else if resp.Error != "" {
						msg = resp.Error
					}
				}
				app.mu.Lock()
				app.reqMsg = msg
				app.mu.Unlock()
				pPostMessage.Call(uintptr(app.overlay), wmApp, 0, 0)
			}(b.minutes)
			return
		}
	}
}

func paintOverlay(hwnd windows.HWND) {
	var ps paintStruct
	hdc, _, _ := pBeginPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))
	defer pEndPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))
	dc := windows.Handle(hdc)
	var cr rect
	pGetClientRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&cr)))
	fill(dc, &cr, rgb(30, 27, 75))
	// asosiy monitor markazi
	sw, sh := metric(smCXScreen), metric(smCYScreen)
	ox, oy := -metric(smXVirtual), -metric(smYVirtual)
	cx, cy := ox+sw/2, oy+sh/2
	app.mu.Lock()
	st := app.resp.Status
	child := app.resp.Child
	reqMsg := app.reqMsg
	pending := app.resp.Pending
	app.mu.Unlock()
	title := "Kompyuter qulflangan"
	icon := "🔒"
	switch st.Reason {
	case "bedtime":
		title, icon = "Uxlash vaqti", "🌙"
	case "limit":
		title, icon = "Bugungi vaqt tugadi", "⏰"
	case "paused":
		title, icon = "Tanaffus", "⏸"
	}
	card := rect{cx - 360, cy - 230, cx + 360, cy + 230}
	roundRect(dc, card, rgb(255, 255, 255), 36)
	big, mid, small := font(64, 400), font(34, 700), font(20, 400)
	defer pDeleteObject.Call(big)
	defer pDeleteObject.Call(mid)
	defer pDeleteObject.Call(small)
	r := rect{card.Left, card.Top + 28, card.Right, card.Top + 110}
	drawText(dc, icon, &r, big, rgb(79, 70, 229), dtCenter|dtSingleLine|dtVCenter)
	r = rect{card.Left + 30, card.Top + 115, card.Right - 30, card.Top + 165}
	name := title
	if child != "" {
		name = child + ", " + lower1(title)
	}
	drawText(dc, name, &r, mid, rgb(15, 23, 42), dtCenter|dtSingleLine|dtVCenter)
	r = rect{card.Left + 50, card.Top + 170, card.Right - 50, card.Top + 250}
	drawText(dc, st.Message, &r, small, rgb(71, 85, 105), dtCenter|dtWordBreak)
	var btns []button
	if st.Reason == "limit" || st.Reason == "paused" {
		labels := []int{15, 30, 60}
		bw, gap := int32(200), int32(16)
		total := int32(len(labels))*bw + int32(len(labels)-1)*gap
		bx := cx - total/2
		by := card.Top + 280
		for i, mnt := range labels {
			br := rect{bx + int32(i)*(bw+gap), by, bx + int32(i)*(bw+gap) + bw, by + 56}
			roundRect(dc, br, rgb(99, 102, 241), 18)
			t := br
			drawText(dc, fmt.Sprintf("+%d daqiqa so'rash", mnt), &t, small, rgb(255, 255, 255), dtCenter|dtSingleLine|dtVCenter)
			btns = append(btns, button{r: br, minutes: mnt})
		}
		info := reqMsg
		if info == "" && pending > 0 {
			info = fmt.Sprintf("Kutilayotgan so'rovlar: %d", pending)
		}
		if info != "" {
			r = rect{card.Left + 30, by + 70, card.Right - 30, by + 110}
			drawText(dc, info, &r, small, rgb(5, 150, 105), dtCenter|dtWordBreak)
		}
	}
	r = rect{card.Left, card.Bottom - 44, card.Right, card.Bottom - 14}
	drawText(dc, "Qalqon — ota-ona nazorati", &r, small, rgb(148, 163, 184), dtCenter|dtSingleLine)
	app.mu.Lock()
	app.buttons = btns
	app.mu.Unlock()
}

func lower1(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	if r[0] >= 'A' && r[0] <= 'Z' {
		r[0] += 32
	}
	return string(r)
}

func paintToast(hwnd windows.HWND) {
	var ps paintStruct
	hdc, _, _ := pBeginPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))
	defer pEndPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))
	dc := windows.Handle(hdc)
	var cr rect
	pGetClientRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&cr)))
	fill(dc, &cr, rgb(15, 23, 42))
	accent := rect{0, 0, 6, cr.Bottom}
	fill(dc, &accent, rgb(99, 102, 241))
	t, s := font(19, 700), font(17, 400)
	defer pDeleteObject.Call(t)
	defer pDeleteObject.Call(s)
	app.mu.Lock()
	text := app.toastText
	app.mu.Unlock()
	r := rect{22, 14, cr.Right - 16, 40}
	drawText(dc, "🛡 Qalqon", &r, t, rgb(165, 180, 252), dtSingleLine)
	r = rect{22, 44, cr.Right - 16, cr.Bottom - 10}
	drawText(dc, text, &r, s, rgb(255, 255, 255), dtWordBreak)
}
