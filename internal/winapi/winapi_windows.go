// Package winapi contains the small set of Win32 bindings AFKed needs,
// written against Go's standard library only (no third-party modules, no
// cgo). Everything here is read-only with respect to other processes: we
// list processes and read their image path, nothing more.
package winapi

import (
	"math"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")
	gdiplus  = syscall.NewLazyDLL("gdiplus.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")

	pRegisterClassExW          = user32.NewProc("RegisterClassExW")
	pCreateWindowExW           = user32.NewProc("CreateWindowExW")
	pDefWindowProcW            = user32.NewProc("DefWindowProcW")
	pDestroyWindow             = user32.NewProc("DestroyWindow")
	pShowWindow                = user32.NewProc("ShowWindow")
	pSetWindowPos              = user32.NewProc("SetWindowPos")
	pGetMessageW               = user32.NewProc("GetMessageW")
	pTranslateMessage          = user32.NewProc("TranslateMessage")
	pDispatchMessageW          = user32.NewProc("DispatchMessageW")
	pPostMessageW              = user32.NewProc("PostMessageW")
	pPostQuitMessage           = user32.NewProc("PostQuitMessage")
	pBeginPaint                = user32.NewProc("BeginPaint")
	pEndPaint                  = user32.NewProc("EndPaint")
	pInvalidateRect            = user32.NewProc("InvalidateRect")
	pLoadCursorW               = user32.NewProc("LoadCursorW")
	pSetCursor                 = user32.NewProc("SetCursor")
	pTrackMouseEvent           = user32.NewProc("TrackMouseEvent")
	pMonitorFromWindow         = user32.NewProc("MonitorFromWindow")
	pMonitorFromPoint          = user32.NewProc("MonitorFromPoint")
	pGetMonitorInfoW           = user32.NewProc("GetMonitorInfoW")
	pGetForegroundWindow       = user32.NewProc("GetForegroundWindow")
	pGetWindowThreadProcessId  = user32.NewProc("GetWindowThreadProcessId")
	pSetWindowRgn              = user32.NewProc("SetWindowRgn")
	pGetDpiForWindow           = user32.NewProc("GetDpiForWindow")
	pGetDpiForSystem           = user32.NewProc("GetDpiForSystem")
	pSetProcessDpiAwarenessCtx = user32.NewProc("SetProcessDpiAwarenessContext")
	pCreatePopupMenu           = user32.NewProc("CreatePopupMenu")
	pAppendMenuW               = user32.NewProc("AppendMenuW")
	pTrackPopupMenu            = user32.NewProc("TrackPopupMenu")
	pDestroyMenu               = user32.NewProc("DestroyMenu")
	pSetForegroundWindow       = user32.NewProc("SetForegroundWindow")
	pGetCursorPos              = user32.NewProc("GetCursorPos")
	pSetCapture                = user32.NewProc("SetCapture")
	pReleaseCapture            = user32.NewProc("ReleaseCapture")
	pCreateIconIndirect        = user32.NewProc("CreateIconIndirect")
	pSetTimer                  = user32.NewProc("SetTimer")
	pKillTimer                 = user32.NewProc("KillTimer")
	pIsWindowVisible           = user32.NewProc("IsWindowVisible")
	pGetDC                     = user32.NewProc("GetDC")
	pReleaseDC                 = user32.NewProc("ReleaseDC")
	pRegisterWindowMessageW    = user32.NewProc("RegisterWindowMessageW")

	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pDeleteDC               = gdi32.NewProc("DeleteDC")
	pBitBlt                 = gdi32.NewProc("BitBlt")
	pCreateFontW            = gdi32.NewProc("CreateFontW")
	pSetTextColor           = gdi32.NewProc("SetTextColor")
	pSetBkMode              = gdi32.NewProc("SetBkMode")
	pTextOutW               = gdi32.NewProc("TextOutW")
	pGetTextExtentPoint32W  = gdi32.NewProc("GetTextExtentPoint32W")
	pSetTextCharacterExtra  = gdi32.NewProc("SetTextCharacterExtra")
	pCreateRoundRectRgn     = gdi32.NewProc("CreateRoundRectRgn")
	pIntersectClipRect      = gdi32.NewProc("IntersectClipRect")
	pSaveDC                 = gdi32.NewProc("SaveDC")
	pRestoreDC              = gdi32.NewProc("RestoreDC")
	pCreateDIBSection       = gdi32.NewProc("CreateDIBSection")
	pCreateBitmap           = gdi32.NewProc("CreateBitmap")

	pGetModuleHandleW           = kernel32.NewProc("GetModuleHandleW")
	pQueryFullProcessImageNameW = kernel32.NewProc("QueryFullProcessImageNameW")
	pCreateMutexW               = kernel32.NewProc("CreateMutexW")

	pShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")
	pShellExecuteW    = shell32.NewProc("ShellExecuteW")

	pRegCreateKeyExW = advapi32.NewProc("RegCreateKeyExW")
	pRegSetValueExW  = advapi32.NewProc("RegSetValueExW")
	pRegDeleteValueW = advapi32.NewProc("RegDeleteValueW")

	pGdiplusStartup         = gdiplus.NewProc("GdiplusStartup")
	pGdipCreateFromHDC      = gdiplus.NewProc("GdipCreateFromHDC")
	pGdipDeleteGraphics     = gdiplus.NewProc("GdipDeleteGraphics")
	pGdipSetSmoothingMode   = gdiplus.NewProc("GdipSetSmoothingMode")
	pGdipSetPixelOffsetMode = gdiplus.NewProc("GdipSetPixelOffsetMode")
	pGdipCreateSolidFill    = gdiplus.NewProc("GdipCreateSolidFill")
	pGdipDeleteBrush        = gdiplus.NewProc("GdipDeleteBrush")
	pGdipCreatePath         = gdiplus.NewProc("GdipCreatePath")
	pGdipDeletePath         = gdiplus.NewProc("GdipDeletePath")
	pGdipAddPathArc         = gdiplus.NewProc("GdipAddPathArc")
	pGdipClosePathFigure    = gdiplus.NewProc("GdipClosePathFigure")
	pGdipFillPath           = gdiplus.NewProc("GdipFillPath")
	pGdipCreatePen1         = gdiplus.NewProc("GdipCreatePen1")
	pGdipDeletePen          = gdiplus.NewProc("GdipDeletePen")
	pGdipDrawPath           = gdiplus.NewProc("GdipDrawPath")
	pGdipFillRectangle      = gdiplus.NewProc("GdipFillRectangle")
	pGdipSetClipRectI       = gdiplus.NewProc("GdipSetClipRectI")
	pGdipResetClip          = gdiplus.NewProc("GdipResetClip")
	pGdipFlush              = gdiplus.NewProc("GdipFlush")

	pDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
)

// Window messages and constants.
const (
	WM_DESTROY        = 0x0002
	WM_PAINT          = 0x000F
	WM_CLOSE          = 0x0010
	WM_ERASEBKGND     = 0x0014
	WM_SHOWWINDOW     = 0x0018
	WM_SETCURSOR      = 0x0020
	WM_MOUSEACTIVATE  = 0x0021
	WM_TIMER          = 0x0113
	WM_KEYDOWN        = 0x0100
	WM_MOUSEMOVE      = 0x0200
	WM_LBUTTONDOWN    = 0x0201
	WM_CAPTURECHANGED = 0x0215
	WM_LBUTTONUP      = 0x0202
	WM_RBUTTONUP      = 0x0205
	WM_MOUSEWHEEL     = 0x020A
	WM_MOUSELEAVE     = 0x02A3
	WM_DPICHANGED     = 0x02E0
	WM_CONTEXTMENU    = 0x007B
	WM_NULL           = 0x0000
	WM_COMMAND        = 0x0111
	WM_APP            = 0x8000

	WS_POPUP         = 0x80000000
	WS_EX_TOPMOST    = 0x00000008
	WS_EX_TOOLWINDOW = 0x00000080
	WS_EX_NOACTIVATE = 0x08000000

	SW_HIDE           = 0
	SW_SHOWNORMAL     = 1
	SW_SHOWNOACTIVATE = 4

	SWP_NOSIZE        = 0x0001
	SWP_NOMOVE        = 0x0002
	SWP_NOACTIVATE    = 0x0010
	SWP_SHOWWINDOW    = 0x0040
	SWP_NOOWNERZORDER = 0x0200

	MA_NOACTIVATE = 3
	TME_LEAVE     = 0x00000002
	IDC_ARROW     = 32512
	IDC_HAND      = 32649
	IDC_SIZEWE    = 32644
	HTCLIENT      = 1

	MONITOR_DEFAULTTONEAREST = 2
	MONITOR_DEFAULTTOPRIMARY = 1

	MF_STRING       = 0x0000
	MF_GRAYED       = 0x0001
	MF_CHECKED      = 0x0008
	MF_SEPARATOR    = 0x0800
	TPM_RETURNCMD   = 0x0100
	TPM_RIGHTBUTTON = 0x0002
	TPM_BOTTOMALIGN = 0x0020

	NIM_ADD      = 0
	NIM_MODIFY   = 1
	NIM_DELETE   = 2
	NIF_MESSAGE  = 0x01
	NIF_ICON     = 0x02
	NIF_TIP      = 0x04
	NIF_INFO     = 0x10
	NIIF_NONE    = 0x00
	NIIF_NOSOUND = 0x10

	ERROR_ALREADY_EXISTS = 183
)

// HWND_TOPMOST as a uintptr (-1).
var HWND_TOPMOST = ^uintptr(0)

type POINT struct{ X, Y int32 }
type RECT struct{ Left, Top, Right, Bottom int32 }

type MSG struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
	Private uint32
}

type WNDCLASSEXW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type PAINTSTRUCT struct {
	Hdc         uintptr
	FErase      int32
	RcPaint     RECT
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

type MONITORINFO struct {
	CbSize    uint32
	RcMonitor RECT
	RcWork    RECT
	DwFlags   uint32
}

type TRACKMOUSEEVENT struct {
	CbSize      uint32
	DwFlags     uint32
	HwndTrack   uintptr
	DwHoverTime uint32
}

type NOTIFYICONDATAW struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         [16]byte
	HBalloonIcon     uintptr
}

type ICONINFO struct {
	FIcon    int32
	XHotspot uint32
	YHotspot uint32
	HbmMask  uintptr
	HbmColor uintptr
}

type BITMAPINFOHEADER struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

// U16 converts a Go string to a NUL-terminated UTF-16 pointer.
func U16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

// (No ptr() helper: a pointer converted to uintptr outside the Call
// expression lets the compiler keep the value on the goroutine stack and
// lets the GC forget it, so a call that re-enters Go (DispatchMessage
// running the window procedure) can have its argument moved or freed
// under it. B136: user32!DispatchMessageWorker wrote into the old MSG
// after a callback grew the stack. Always convert inside the Call.)

// F32 encodes a float32 argument. Go's Windows syscall path mirrors the
// first four integer argument registers into XMM0-3, so float parameters
// (e.g. GDI+ REAL) can be passed as their bit pattern.
func F32(f float64) uintptr { return uintptr(math.Float32bits(float32(f))) }

// ---- user32 --------------------------------------------------------------

func GetModuleHandle() uintptr { h, _, _ := pGetModuleHandleW.Call(0); return h }

func RegisterClass(name string, wndProc uintptr) error {
	wc := WNDCLASSEXW{
		LpfnWndProc:   wndProc,
		HInstance:     GetModuleHandle(),
		HCursor:       LoadCursor(IDC_ARROW),
		LpszClassName: U16(name),
	}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	if r, _, err := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return err
	}
	return nil
}

func CreateWindow(exStyle uint32, class, title string, style uint32, x, y, w, h int32) (uintptr, error) {
	r, _, err := pCreateWindowExW.Call(uintptr(exStyle), uintptr(unsafe.Pointer(U16(class))), uintptr(unsafe.Pointer(U16(title))),
		uintptr(style), uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, GetModuleHandle(), 0)
	if r == 0 {
		return 0, err
	}
	return r, nil
}

func DefWindowProc(hwnd uintptr, msg uint32, w, l uintptr) uintptr {
	r, _, _ := pDefWindowProcW.Call(hwnd, uintptr(msg), w, l)
	return r
}

func DestroyWindow(h uintptr)                         { pDestroyWindow.Call(h) }
func ShowWindow(h uintptr, cmd int)                   { pShowWindow.Call(h, uintptr(cmd)) }
func PostMessage(h uintptr, msg uint32, w, l uintptr) { pPostMessageW.Call(h, uintptr(msg), w, l) }
func PostQuitMessage(code int)                        { pPostQuitMessage.Call(uintptr(code)) }
func InvalidateRect(h uintptr)                        { pInvalidateRect.Call(h, 0, 0) }

// InvalidateArea: repaint only this part of the window (device pixels).
func InvalidateArea(h uintptr, l, t, r, b int32) {
	rc := RECT{l, t, r, b}
	pInvalidateRect.Call(h, uintptr(unsafe.Pointer(&rc)), 0)
}
func SetCursor(c uintptr)               { pSetCursor.Call(c) }
func SetCapture(hwnd uintptr)           { pSetCapture.Call(hwnd) }
func ReleaseCapture()                   { pReleaseCapture.Call() }
func SetForegroundWindow(h uintptr)     { pSetForegroundWindow.Call(h) }
func IsWindowVisible(h uintptr) bool    { r, _, _ := pIsWindowVisible.Call(h); return r != 0 }
func SetTimer(h, id uintptr, ms uint32) { pSetTimer.Call(h, id, uintptr(ms), 0) }
func KillTimer(h, id uintptr)           { pKillTimer.Call(h, id) }

func SetWindowPos(h, after uintptr, x, y, w, hh int32, flags uint32) {
	pSetWindowPos.Call(h, after, uintptr(x), uintptr(y), uintptr(w), uintptr(hh), uintptr(flags))
}

func LoadCursor(id uintptr) uintptr { r, _, _ := pLoadCursorW.Call(0, id); return r }

// MessageLoop runs the thread's message loop until WM_QUIT.
func MessageLoop() {
	var m MSG
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func BeginPaint(h uintptr, ps *PAINTSTRUCT) uintptr {
	r, _, _ := pBeginPaint.Call(h, uintptr(unsafe.Pointer(ps)))
	return r
}
func EndPaint(h uintptr, ps *PAINTSTRUCT) { pEndPaint.Call(h, uintptr(unsafe.Pointer(ps))) }

// TrackMouseLeaveNC asks for WM_NCMOUSELEAVE when the pointer leaves the
// window's non-client part (a drag area that answers HTCAPTION).
func TrackMouseLeaveNC(h uintptr) {
	t := TRACKMOUSEEVENT{DwFlags: TME_LEAVE | 0x10 /* TME_NONCLIENT */, HwndTrack: h}
	t.CbSize = uint32(unsafe.Sizeof(t))
	pTrackMouseEvent.Call(uintptr(unsafe.Pointer(&t)))
}

// WM_NCMOUSEMOVE / WM_NCMOUSELEAVE: the pointer over / leaving a window's
// non-client (drag) area.
const (
	WM_NCMOUSEMOVE  = 0x00A0
	WM_NCMOUSELEAVE = 0x02A2
)

func TrackMouseLeave(h uintptr) {
	t := TRACKMOUSEEVENT{DwFlags: TME_LEAVE, HwndTrack: h}
	t.CbSize = uint32(unsafe.Sizeof(t))
	pTrackMouseEvent.Call(uintptr(unsafe.Pointer(&t)))
}

// WorkAreaForWindow returns the work area of the monitor showing hwnd (or
// the primary monitor if hwnd is 0).
func WorkAreaForWindow(hwnd uintptr) RECT {
	var mon uintptr
	if hwnd != 0 {
		mon, _, _ = pMonitorFromWindow.Call(hwnd, MONITOR_DEFAULTTONEAREST)
	} else {
		mon, _, _ = pMonitorFromPoint.Call(0, MONITOR_DEFAULTTOPRIMARY)
	}
	mi := MONITORINFO{}
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	pGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi)))
	return mi.RcWork
}

func ForegroundWindow() uintptr { r, _, _ := pGetForegroundWindow.Call(); return r }

func WindowPID(h uintptr) uint32 {
	var pid uint32
	pGetWindowThreadProcessId.Call(h, uintptr(unsafe.Pointer(&pid)))
	return pid
}

// SetRoundRegion clips a window to a rounded rectangle (Windows 10 fallback).
func SetRoundRegion(h uintptr, w, hh, r int32) {
	rgn, _, _ := pCreateRoundRectRgn.Call(0, 0, uintptr(w+1), uintptr(hh+1), uintptr(r), uintptr(r))
	pSetWindowRgn.Call(h, rgn, 1) // system owns rgn afterwards
}

// TryDwmRoundCorners asks Windows 11 to round the window and colour its
// border. Returns false on Windows 10, where the caller uses a region.
func TryDwmRoundCorners(h uintptr, borderBGR uint32) bool {
	if pDwmSetWindowAttribute.Find() != nil {
		return false
	}
	pref := uint32(2) // DWMWCP_ROUND
	r, _, _ := pDwmSetWindowAttribute.Call(h, 33, uintptr(unsafe.Pointer(&pref)), 4)
	if r != 0 {
		return false
	}
	pDwmSetWindowAttribute.Call(h, 34, uintptr(unsafe.Pointer(&borderBGR)), 4) // DWMWA_BORDER_COLOR
	return true
}

// EnablePerMonitorDPI opts into per-monitor-v2 DPI awareness (crisp text).
func EnablePerMonitorDPI() {
	if pSetProcessDpiAwarenessCtx.Find() == nil {
		pSetProcessDpiAwarenessCtx.Call(^uintptr(3)) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 (-4)
	}
}

// DPI returns the window DPI (96 = 100%).
func DPI(h uintptr) uint32 {
	if h != 0 && pGetDpiForWindow.Find() == nil {
		if r, _, _ := pGetDpiForWindow.Call(h); r != 0 {
			return uint32(r)
		}
	}
	if pGetDpiForSystem.Find() == nil {
		if r, _, _ := pGetDpiForSystem.Call(); r != 0 {
			return uint32(r)
		}
	}
	return 96
}

func CursorPos() POINT { var p POINT; pGetCursorPos.Call(uintptr(unsafe.Pointer(&p))); return p }

// MenuItem describes a popup menu entry; ID 0 with Text "" is a separator.
type MenuItem struct {
	ID      uint32
	Text    string
	Checked bool
	Grayed  bool
	Sub     []MenuItem // non-empty = submenu
}

func buildMenu(items []MenuItem) uintptr {
	m, _, _ := pCreatePopupMenu.Call()
	for _, it := range items {
		if it.Text == "" {
			pAppendMenuW.Call(m, MF_SEPARATOR, 0, 0)
			continue
		}
		f := uintptr(MF_STRING)
		if it.Checked {
			f |= MF_CHECKED
		}
		if it.Grayed {
			f |= MF_GRAYED
		}
		id := uintptr(it.ID)
		if len(it.Sub) > 0 {
			f |= 0x0010 // MF_POPUP
			id = buildMenu(it.Sub)
		}
		pAppendMenuW.Call(m, f, id, uintptr(unsafe.Pointer(U16(it.Text))))
	}
	return m
}

// PopupMenu shows a context menu at the cursor and returns the chosen ID.
func PopupMenu(owner uintptr, items []MenuItem) uint32 {
	m := buildMenu(items)
	defer pDestroyMenu.Call(m) // destroys submenus too
	p := CursorPos()
	SetForegroundWindow(owner) // required so the menu closes when clicking elsewhere
	r, _, _ := pTrackPopupMenu.Call(m, TPM_RETURNCMD|TPM_RIGHTBUTTON|TPM_BOTTOMALIGN, uintptr(p.X), uintptr(p.Y), 0, owner, 0)
	PostMessage(owner, WM_NULL, 0, 0)
	return uint32(r)
}

// ContextMenu shows a right-click menu with its top-left at the cursor
// (owner already has the keyboard) and returns the chosen ID, 0 if none.
func ContextMenu(owner uintptr, items []MenuItem) uint32 {
	m := buildMenu(items)
	defer pDestroyMenu.Call(m)
	p := CursorPos()
	r, _, _ := pTrackPopupMenu.Call(m, TPM_RETURNCMD|TPM_RIGHTBUTTON, uintptr(p.X), uintptr(p.Y), 0, owner, 0)
	PostMessage(owner, WM_NULL, 0, 0)
	return uint32(r)
}

func RegisterWindowMessage(name string) uint32 {
	r, _, _ := pRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(U16(name))))
	return uint32(r)
}

// ---- gdi32 ---------------------------------------------------------------

func CreateCompatibleDC(dc uintptr) uintptr { r, _, _ := pCreateCompatibleDC.Call(dc); return r }
func CreateCompatibleBitmap(dc uintptr, w, h int32) uintptr {
	r, _, _ := pCreateCompatibleBitmap.Call(dc, uintptr(w), uintptr(h))
	return r
}
func SelectObject(dc, o uintptr) uintptr { r, _, _ := pSelectObject.Call(dc, o); return r }
func DeleteObject(o uintptr)             { pDeleteObject.Call(o) }
func DeleteDC(dc uintptr)                { pDeleteDC.Call(dc) }
func BitBlt(dst uintptr, x, y, w, h int32, src uintptr) {
	pBitBlt.Call(dst, uintptr(x), uintptr(y), uintptr(w), uintptr(h), src, 0, 0, 0x00CC0020) // SRCCOPY
}

// BitBltFrom copies w×h pixels from src at (sx, sy) to dst at (x, y).
func BitBltFrom(dst uintptr, x, y, w, h int32, src uintptr, sx, sy int32) {
	pBitBlt.Call(dst, uintptr(x), uintptr(y), uintptr(w), uintptr(h), src, uintptr(sx), uintptr(sy), 0x00CC0020) // SRCCOPY
}
func GetDC(h uintptr) uintptr       { r, _, _ := pGetDC.Call(h); return r }
func ReleaseDC(h, dc uintptr)       { pReleaseDC.Call(h, dc) }
func SaveDC(dc uintptr) int32       { r, _, _ := pSaveDC.Call(dc); return int32(r) }
func RestoreDC(dc uintptr, s int32) { pRestoreDC.Call(dc, uintptr(s)) }
func IntersectClipRect(dc uintptr, l, t, r, b int32) {
	pIntersectClipRect.Call(dc, uintptr(l), uintptr(t), uintptr(r), uintptr(b))
}

// CreateFont makes a ClearType font of the given pixel height and weight.
func CreateFont(face string, px int32, weight int) uintptr {
	r, _, _ := pCreateFontW.Call(uintptr(-px), 0, 0, 0, uintptr(weight), 0, 0, 0,
		1 /*DEFAULT_CHARSET*/, 0, 0, 5 /*CLEARTYPE_QUALITY*/, 0, uintptr(unsafe.Pointer(U16(face))))
	return r
}

func SetTextColor(dc uintptr, bgr uint32) { pSetTextColor.Call(dc, uintptr(bgr)) }
func SetBkTransparent(dc uintptr)         { pSetBkMode.Call(dc, 1) }
func SetCharExtra(dc uintptr, px int32)   { pSetTextCharacterExtra.Call(dc, uintptr(px)) }

func TextOut(dc uintptr, x, y int32, s string) {
	u := syscall.StringToUTF16(s)
	if len(u) <= 1 {
		return
	}
	pTextOutW.Call(dc, uintptr(x), uintptr(y), uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1))
}

func TextWidth(dc uintptr, s string) int32 {
	u := syscall.StringToUTF16(s)
	if len(u) <= 1 {
		return 0
	}
	var sz struct{ Cx, Cy int32 }
	pGetTextExtentPoint32W.Call(dc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&sz)))
	return sz.Cx
}

// CreateIconRGBA builds an HICON from straight-alpha RGBA pixels (w*h*4).
func CreateIconRGBA(w, h int, rgba []byte) uintptr {
	bi := BITMAPINFOHEADER{BiWidth: int32(w), BiHeight: -int32(h), BiPlanes: 1, BiBitCount: 32}
	bi.BiSize = uint32(unsafe.Sizeof(bi))
	var bits unsafe.Pointer
	hbm, _, _ := pCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hbm == 0 || bits == nil {
		return 0
	}
	dst := unsafe.Slice((*byte)(bits), w*h*4)
	for i := 0; i < w*h; i++ { // RGBA -> premultiplied BGRA
		r, g, b, a := rgba[i*4], rgba[i*4+1], rgba[i*4+2], rgba[i*4+3]
		dst[i*4+0] = byte(uint32(b) * uint32(a) / 255)
		dst[i*4+1] = byte(uint32(g) * uint32(a) / 255)
		dst[i*4+2] = byte(uint32(r) * uint32(a) / 255)
		dst[i*4+3] = a
	}
	mask, _, _ := pCreateBitmap.Call(uintptr(w), uintptr(h), 1, 1, 0)
	ii := ICONINFO{FIcon: 1, HbmMask: mask, HbmColor: hbm}
	icon, _, _ := pCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	DeleteObject(hbm)
	DeleteObject(mask)
	return icon
}

// ---- GDI+ (antialiased shapes) --------------------------------------------

var gdipToken uintptr

// GdiplusInit starts GDI+ once per process.
func GdiplusInit() bool {
	in := struct {
		Version                  uint32
		DebugEventCallback       uintptr
		SuppressBackgroundThread int32
		SuppressExternalCodecs   int32
	}{Version: 1}
	r, _, _ := pGdiplusStartup.Call(uintptr(unsafe.Pointer(&gdipToken)), uintptr(unsafe.Pointer(&in)), 0)
	return r == 0
}

// Graphics wraps a GDI+ graphics bound to an HDC.
type Graphics struct{ g uintptr }

func NewGraphics(dc uintptr) *Graphics {
	var g uintptr
	if r, _, _ := pGdipCreateFromHDC.Call(dc, uintptr(unsafe.Pointer(&g))); r != 0 {
		return nil
	}
	pGdipSetSmoothingMode.Call(g, 4)   // AntiAlias
	pGdipSetPixelOffsetMode.Call(g, 4) // Half
	return &Graphics{g: g}
}

func (g *Graphics) Close() { pGdipDeleteGraphics.Call(g.g) }
func (g *Graphics) Flush() { pGdipFlush.Call(g.g, 1) }
func (g *Graphics) Clip(x, y, w, h int32) {
	pGdipSetClipRectI.Call(g.g, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0)
}
func (g *Graphics) ResetClip() { pGdipResetClip.Call(g.g) }

func argb(rgb uint32) uintptr {
	if rgb>>24 != 0 {
		return uintptr(rgb) // caller supplied alpha
	}
	return uintptr(0xFF000000 | rgb)
}

func (g *Graphics) roundPath(x, y, w, h, r float64) uintptr {
	var p uintptr
	pGdipCreatePath.Call(0, uintptr(unsafe.Pointer(&p)))
	if r*2 > w {
		r = w / 2
	}
	if r*2 > h {
		r = h / 2
	}
	d := r * 2
	if d <= 0.5 {
		d = 0.5
	}
	pGdipAddPathArc.Call(p, F32(x), F32(y), F32(d), F32(d), F32(180), F32(90))
	pGdipAddPathArc.Call(p, F32(x+w-d), F32(y), F32(d), F32(d), F32(270), F32(90))
	pGdipAddPathArc.Call(p, F32(x+w-d), F32(y+h-d), F32(d), F32(d), F32(0), F32(90))
	pGdipAddPathArc.Call(p, F32(x), F32(y+h-d), F32(d), F32(d), F32(90), F32(90))
	pGdipClosePathFigure.Call(p)
	return p
}

// FillRoundRect fills (and optionally strokes) a rounded rectangle.
func (g *Graphics) FillRoundRect(x, y, w, h, r float64, fill uint32, border uint32, hasBorder bool) {
	// Sharpness (founder, 2026-12-10): edges on whole device pixels, and
	// the 1px border on pixel centres, so it is one crisp pixel instead of
	// two half-strength ones (most visible at 125% / 150% scaling).
	x, y, w, h = Snap(x, y, w, h)
	p := g.roundPath(x, y, w, h, r)
	var br uintptr
	pGdipCreateSolidFill.Call(argb(fill), uintptr(unsafe.Pointer(&br)))
	pGdipFillPath.Call(g.g, br, p)
	pGdipDeleteBrush.Call(br)
	pGdipDeletePath.Call(p)
	if hasBorder && w > 1 && h > 1 {
		bp := g.roundPath(x+0.5, y+0.5, w-1, h-1, math.Max(0, r-0.5))
		var pen uintptr
		pGdipCreatePen1.Call(argb(border), F32(1), 2 /*UnitPixel*/, uintptr(unsafe.Pointer(&pen)))
		pGdipDrawPath.Call(g.g, pen, bp)
		pGdipDeletePen.Call(pen)
		pGdipDeletePath.Call(bp)
	}
}

// Snap rounds a rectangle's edges to whole device pixels (keeping at least
// one pixel), so fills and lines never land on half pixels.
func Snap(x, y, w, h float64) (float64, float64, float64, float64) {
	l, t := math.Round(x), math.Round(y)
	r, b := math.Round(x+w), math.Round(y+h)
	if r <= l {
		r = l + 1
	}
	if b <= t {
		b = t + 1
	}
	return l, t, r - l, b - t
}

// FillRect fills an axis-aligned rectangle.
func (g *Graphics) FillRect(x, y, w, h float64, fill uint32) {
	x, y, w, h = Snap(x, y, w, h)
	var br uintptr
	pGdipCreateSolidFill.Call(argb(fill), uintptr(unsafe.Pointer(&br)))
	pGdipFillRectangle.Call(g.g, br, F32(x), F32(y), F32(w), F32(h))
	pGdipDeleteBrush.Call(br)
}

// ---- kernel32 / processes ---------------------------------------------------

// ProcessEntry is one running process.
type ProcessEntry struct {
	PID uint32
	Exe string
}

// Processes lists running processes via a Toolhelp snapshot.
func Processes() ([]ProcessEntry, error) {
	h, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer syscall.CloseHandle(h)
	var pe syscall.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	if err := syscall.Process32First(h, &pe); err != nil {
		return nil, err
	}
	out := make([]ProcessEntry, 0, 256)
	for {
		out = append(out, ProcessEntry{PID: pe.ProcessID, Exe: syscall.UTF16ToString(pe.ExeFile[:])})
		if syscall.Process32Next(h, &pe) != nil {
			break
		}
	}
	return out, nil
}

// ProcessPath returns a process's full image path using the minimum access
// right (PROCESS_QUERY_LIMITED_INFORMATION). "" if not permitted.
func ProcessPath(pid uint32) string {
	h, err := syscall.OpenProcess(0x1000, false, pid)
	if err != nil {
		return ""
	}
	defer syscall.CloseHandle(h)
	buf := make([]uint16, 1024)
	n := uint32(len(buf))
	r, _, _ := pQueryFullProcessImageNameW.Call(uintptr(h), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:n])
}

// SingleInstance returns false if another AFKed is already running.
func SingleInstance(name string) bool {
	h, _, err := pCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(U16(name))))
	if h == 0 {
		return true // can't tell; don't block startup
	}
	if errno, ok := err.(syscall.Errno); ok && errno == ERROR_ALREADY_EXISTS {
		return false
	}
	return true // handle intentionally kept open for process lifetime
}

// ---- registry ---------------------------------------------------------------

// RegString reads a REG_SZ under HKEY_CURRENT_USER.
func RegString(path, name string) string {
	var k syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, U16(path), 0, syscall.KEY_READ, &k) != nil {
		return ""
	}
	defer syscall.RegCloseKey(k)
	buf := make([]uint16, 1024)
	n := uint32(len(buf) * 2)
	var typ uint32
	if syscall.RegQueryValueEx(k, U16(name), nil, &typ, (*byte)(unsafe.Pointer(&buf[0])), &n) != nil {
		return ""
	}
	if typ != syscall.REG_SZ && typ != syscall.REG_EXPAND_SZ {
		return ""
	}
	return syscall.UTF16ToString(buf[:n/2])
}

// RegDWORD reads a REG_DWORD under HKEY_CURRENT_USER (0 if missing).
func RegDWORD(path, name string) uint32 {
	var k syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, U16(path), 0, syscall.KEY_READ, &k) != nil {
		return 0
	}
	defer syscall.RegCloseKey(k)
	var v, typ uint32
	n := uint32(4)
	if syscall.RegQueryValueEx(k, U16(name), nil, &typ, (*byte)(unsafe.Pointer(&v)), &n) != nil || typ != syscall.REG_DWORD {
		return 0
	}
	return v
}

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

// SetAutostart adds or removes AFKed from the current user's startup
// programs (HKCU Run key; no admin rights needed).
func SetAutostart(name, command string, on bool) error {
	var k syscall.Handle
	r, _, _ := pRegCreateKeyExW.Call(uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(U16(runKey))), 0, 0, 0,
		uintptr(syscall.KEY_WRITE|syscall.KEY_READ), 0, uintptr(unsafe.Pointer(&k)), 0)
	if r != 0 {
		return syscall.Errno(r)
	}
	defer syscall.RegCloseKey(k)
	if !on {
		pRegDeleteValueW.Call(uintptr(k), uintptr(unsafe.Pointer(U16(name))))
		return nil
	}
	v := syscall.StringToUTF16(command)
	r, _, _ = pRegSetValueExW.Call(uintptr(k), uintptr(unsafe.Pointer(U16(name))), 0, syscall.REG_SZ,
		uintptr(unsafe.Pointer(&v[0])), uintptr(len(v)*2))
	if r != 0 {
		return syscall.Errno(r)
	}
	return nil
}

// AutostartCommand returns the registered startup command ("" if none).
func AutostartCommand(name string) string { return RegString(runKey, name) }

// ---- shell ------------------------------------------------------------------

// OpenURL opens a URL or folder with the default handler.
func OpenURL(target string) error {
	r, _, _ := pShellExecuteW.Call(0, uintptr(unsafe.Pointer(U16("open"))), uintptr(unsafe.Pointer(U16(target))), 0, 0, SW_SHOWNORMAL)
	if r <= 32 {
		return syscall.Errno(r)
	}
	return nil
}

// NotifyIcon calls Shell_NotifyIconW.
func NotifyIcon(msg uint32, nid *NOTIFYICONDATAW) bool {
	nid.CbSize = uint32(unsafe.Sizeof(*nid))
	r, _, _ := pShellNotifyIconW.Call(uintptr(msg), uintptr(unsafe.Pointer(nid)))
	return r != 0
}

// CopyUTF16 copies s into a fixed buffer, truncating and NUL-terminating.
func CopyUTF16(dst []uint16, s string) {
	u := syscall.StringToUTF16(s)
	if len(u) > len(dst) {
		u = u[:len(dst)]
		u[len(u)-1] = 0
	}
	copy(dst, u)
}

// ShowInExplorer opens Explorer with the file selected.
func ShowInExplorer(path string) error {
	r, _, _ := pShellExecuteW.Call(0, uintptr(unsafe.Pointer(U16("open"))), uintptr(unsafe.Pointer(U16("explorer.exe"))),
		uintptr(unsafe.Pointer(U16(`/select,"`+path+`"`))), 0, SW_SHOWNORMAL)
	if r <= 32 {
		return syscall.Errno(r)
	}
	return nil
}

// RegBinary reads a REG_BINARY under HKEY_CURRENT_USER (nil if missing).
func RegBinary(path, name string) []byte {
	var k syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, U16(path), 0, syscall.KEY_READ, &k) != nil {
		return nil
	}
	defer syscall.RegCloseKey(k)
	buf := make([]byte, 64)
	n := uint32(len(buf))
	var typ uint32
	if syscall.RegQueryValueEx(k, U16(name), nil, &typ, &buf[0], &n) != nil || typ != syscall.REG_BINARY {
		return nil
	}
	return buf[:n]
}

// StartupApproval is Windows' own on/off for a startup entry (Task Manager ›
// Startup apps, Settings › Apps › Startup): nil when never toggled.
func StartupApproval(name string) []byte {
	return RegBinary(`Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`, name)
}

// NewDIB: a 32-bit top-down DIB section of w×h selected into a memory DC,
// for drawing off screen (share images). pix is BGRA, premultiplied.
func NewDIB(w, h int) (dc uintptr, pix []byte, release func()) {
	bi := BITMAPINFOHEADER{BiWidth: int32(w), BiHeight: -int32(h), BiPlanes: 1, BiBitCount: 32}
	bi.BiSize = uint32(unsafe.Sizeof(bi))
	var bits unsafe.Pointer
	hbm, _, _ := pCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hbm == 0 || bits == nil {
		return 0, nil, func() {}
	}
	dc = CreateCompatibleDC(0)
	old := SelectObject(dc, hbm)
	pix = unsafe.Slice((*byte)(bits), w*h*4)
	return dc, pix, func() {
		SelectObject(dc, old)
		DeleteObject(hbm)
		DeleteDC(dc)
	}
}

var (
	pGetErrorMode = kernel32.NewProc("GetErrorMode")
	pSetErrorMode = kernel32.NewProc("SetErrorMode")
)

// ReportNativeFaults lets Windows Error Reporting record a crash in native
// code: the Go runtime sets SEM_NOGPFAULTERRORBOX at start, so an access
// violation inside a system DLL ended AFKed with no Application Error
// record (QA v0.94.0 B136). Errors Go handles itself are unchanged.
func ReportNativeFaults() {
	const semNoGPFaultErrorBox = 0x0002
	m, _, _ := pGetErrorMode.Call()
	if m&semNoGPFaultErrorBox != 0 {
		pSetErrorMode.Call(m &^ semNoGPFaultErrorBox)
	}
}

var (
	user32x          = syscall.NewLazyDLL("user32.dll")
	pGetGuiResources = user32x.NewProc("GetGuiResources")
	pGetCurrentProc  = syscall.NewLazyDLL("kernel32.dll").NewProc("GetCurrentProcess")
)

// GuiResources: this process's GDI and USER object counts (Windows stops
// handing out more at 10,000 each).
func GuiResources() (gdi, user int) {
	p, _, _ := pGetCurrentProc.Call()
	g, _, _ := pGetGuiResources.Call(p, 0)
	u, _, _ := pGetGuiResources.Call(p, 1)
	return int(g), int(u)
}
