//go:build windows

package helper

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32 = windows.NewLazySystemDLL("user32.dll")
	gdi32  = windows.NewLazySystemDLL("gdi32.dll")
	k32    = windows.NewLazySystemDLL("kernel32.dll")

	pRegisterClassEx    = user32.NewProc("RegisterClassExW")
	pCreateWindowEx     = user32.NewProc("CreateWindowExW")
	pDefWindowProc      = user32.NewProc("DefWindowProcW")
	pGetMessage         = user32.NewProc("GetMessageW")
	pTranslateMessage   = user32.NewProc("TranslateMessage")
	pDispatchMessage    = user32.NewProc("DispatchMessageW")
	pShowWindow         = user32.NewProc("ShowWindow")
	pSetWindowPos       = user32.NewProc("SetWindowPos")
	pInvalidateRect     = user32.NewProc("InvalidateRect")
	pBeginPaint         = user32.NewProc("BeginPaint")
	pEndPaint           = user32.NewProc("EndPaint")
	pFillRect           = user32.NewProc("FillRect")
	pDrawText           = user32.NewProc("DrawTextW")
	pGetSystemMetrics   = user32.NewProc("GetSystemMetrics")
	pSetTimer           = user32.NewProc("SetTimer")
	pLoadCursor         = user32.NewProc("LoadCursorW")
	pSetForeground      = user32.NewProc("SetForegroundWindow")
	pGetLastInputInfo   = user32.NewProc("GetLastInputInfo")
	pSetProcessDPIAware = user32.NewProc("SetProcessDPIAware")
	pGetClientRect      = user32.NewProc("GetClientRect")
	pPostMessage        = user32.NewProc("PostMessageW")
	pIsWindowVisible    = user32.NewProc("IsWindowVisible")
	pIsIconic           = user32.NewProc("IsIconic")
	pGetWindowRect      = user32.NewProc("GetWindowRect")
	pOpenInputDesktop   = user32.NewProc("OpenInputDesktop")
	pCloseDesktop       = user32.NewProc("CloseDesktop")
	pSetWindowLong      = user32.NewProc("SetWindowLongPtrW")
	pGetWindowLong      = user32.NewProc("GetWindowLongPtrW")
	pRoundRect          = gdi32.NewProc("RoundRect")
	pCreateSolidBrush   = gdi32.NewProc("CreateSolidBrush")
	pCreateFont         = gdi32.NewProc("CreateFontW")
	pSelectObject       = gdi32.NewProc("SelectObject")
	pSetTextColor       = gdi32.NewProc("SetTextColor")
	pSetBkMode          = gdi32.NewProc("SetBkMode")
	pDeleteObject       = gdi32.NewProc("DeleteObject")
	pCreatePen          = gdi32.NewProc("CreatePen")
	pGetTickCount       = k32.NewProc("GetTickCount")
)

const (
	wsPopup         = 0x80000000
	wsVisible       = 0x10000000
	wsExTopmost     = 0x00000008
	wsExToolWindow  = 0x00000080
	wsExNoActivate  = 0x08000000
	wsExLayered     = 0x00080000
	wsExTransparent = 0x00000020
	gwlExStyle      = ^uintptr(19) // -20

	wmDestroy    = 0x0002
	wmPaint      = 0x000F
	wmClose      = 0x0010
	wmTimer      = 0x0113
	wmLButtonUp  = 0x0202
	wmSysCommand = 0x0112
	wmApp        = 0x8000

	swHide        = 0
	swShowNA      = 8
	swShow        = 5
	swRestore     = 9
	hwndTopmost   = ^uintptr(0) // -1
	swpNoActivate = 0x0010
	swpShowWindow = 0x0040
	dtCenter      = 0x0001
	dtVCenter     = 0x0004
	dtWordBreak   = 0x0010
	dtSingleLine  = 0x0020
	dtNoPrefix    = 0x0800
	smXVirtual    = 76
	smYVirtual    = 77
	smCXVirtual   = 78
	smCYVirtual   = 79
	smCXScreen    = 0
	smCYScreen    = 1
	transparent   = 1
	idcArrow      = 32512
	idcHand       = 32649
)

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   windows.Handle
	Icon       windows.Handle
	Cursor     windows.Handle
	Background windows.Handle
	MenuName   *uint16
	ClassName  *uint16
	IconSm     windows.Handle
}

type point struct{ X, Y int32 }

type msg struct {
	Hwnd    windows.HWND
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type rect struct{ Left, Top, Right, Bottom int32 }

type paintStruct struct {
	Hdc         windows.Handle
	Erase       int32
	RcPaint     rect
	Restore     int32
	IncUpdate   int32
	RgbReserved [32]byte
}

type lastInputInfo struct {
	Size uint32
	Time uint32
}

func rgb(r, g, b byte) uintptr { return uintptr(r) | uintptr(g)<<8 | uintptr(b)<<16 }

func utf16(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }

func metric(i int) int32 { r, _, _ := pGetSystemMetrics.Call(uintptr(i)); return int32(r) }

func idleSeconds() int {
	li := lastInputInfo{Size: uint32(unsafe.Sizeof(lastInputInfo{}))}
	r, _, _ := pGetLastInputInfo.Call(uintptr(unsafe.Pointer(&li)))
	if r == 0 {
		return 0
	}
	now, _, _ := pGetTickCount.Call()
	return int((uint32(now) - li.Time) / 1000)
}

func font(size int32, weight int32) uintptr {
	f, _, _ := pCreateFont.Call(uintptr(-size), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(utf16("Segoe UI"))))
	return f
}

func drawText(hdc windows.Handle, s string, r *rect, f uintptr, color uintptr, flags uintptr) {
	old, _, _ := pSelectObject.Call(uintptr(hdc), f)
	pSetTextColor.Call(uintptr(hdc), color)
	pSetBkMode.Call(uintptr(hdc), transparent)
	u, _ := windows.UTF16FromString(s)
	pDrawText.Call(uintptr(hdc), uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(r)), flags|dtNoPrefix)
	pSelectObject.Call(uintptr(hdc), old)
}

func fill(hdc windows.Handle, r *rect, color uintptr) {
	b, _, _ := pCreateSolidBrush.Call(color)
	pFillRect.Call(uintptr(hdc), uintptr(unsafe.Pointer(r)), b)
	pDeleteObject.Call(b)
}

func roundRect(hdc windows.Handle, r rect, color uintptr, radius int32) {
	b, _, _ := pCreateSolidBrush.Call(color)
	pen, _, _ := pCreatePen.Call(0, 1, color)
	ob, _, _ := pSelectObject.Call(uintptr(hdc), b)
	op, _, _ := pSelectObject.Call(uintptr(hdc), pen)
	pRoundRect.Call(uintptr(hdc), uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom), uintptr(radius), uintptr(radius))
	pSelectObject.Call(uintptr(hdc), ob)
	pSelectObject.Call(uintptr(hdc), op)
	pDeleteObject.Call(b)
	pDeleteObject.Call(pen)
}
