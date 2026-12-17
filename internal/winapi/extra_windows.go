package winapi

import (
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

var (
	version32 = syscall.NewLazyDLL("version.dll")

	pGetFileVersionInfoSizeW      = version32.NewProc("GetFileVersionInfoSizeW")
	pGetFileVersionInfoW          = version32.NewProc("GetFileVersionInfoW")
	pVerQueryValueW               = version32.NewProc("VerQueryValueW")
	pSHQueryUserNotificationState = shell32.NewProc("SHQueryUserNotificationState")
	pGetWindowRect                = user32.NewProc("GetWindowRect")
	pGetClassNameW                = user32.NewProc("GetClassNameW")
	pGetMonitorInfoW2             = user32.NewProc("GetMonitorInfoW")
	pGetLogicalDrives             = kernel32.NewProc("GetLogicalDrives")
)

// Registry roots.
const (
	HKCU = syscall.HKEY_CURRENT_USER
	HKLM = syscall.HKEY_LOCAL_MACHINE
)

// RegSubkeys lists the subkey names of root\path (read-only).
func RegSubkeys(root syscall.Handle, path string) []string {
	var k syscall.Handle
	if syscall.RegOpenKeyEx(root, U16(path), 0, syscall.KEY_READ, &k) != nil {
		return nil
	}
	defer syscall.RegCloseKey(k)
	var out []string
	for i := uint32(0); i < 4096; i++ {
		buf := make([]uint16, 256)
		n := uint32(len(buf))
		if syscall.RegEnumKeyEx(k, i, &buf[0], &n, nil, nil, nil, nil) != nil {
			break
		}
		out = append(out, syscall.UTF16ToString(buf[:n]))
	}
	return out
}

// RegStr reads a REG_SZ/REG_EXPAND_SZ value from root\path.
func RegStr(root syscall.Handle, path, name string) string {
	var k syscall.Handle
	if syscall.RegOpenKeyEx(root, U16(path), 0, syscall.KEY_READ, &k) != nil {
		return ""
	}
	defer syscall.RegCloseKey(k)
	buf := make([]uint16, 2048)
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

// ExeProductName reads ProductName (or FileDescription) from an exe's
// version resource. This reads the file on disk only.
func ExeProductName(path string) string {
	p := U16(path)
	size, _, _ := pGetFileVersionInfoSizeW.Call(uintptr(unsafe.Pointer(p)), 0)
	if size == 0 || size > 1<<20 {
		return ""
	}
	data := make([]byte, size)
	if r, _, _ := pGetFileVersionInfoW.Call(uintptr(unsafe.Pointer(p)), 0, size, uintptr(unsafe.Pointer(&data[0]))); r == 0 {
		return ""
	}
	query := func(sub string) (unsafe.Pointer, uint32) {
		var ptr unsafe.Pointer
		var n uint32
		r, _, _ := pVerQueryValueW.Call(uintptr(unsafe.Pointer(&data[0])), uintptr(unsafe.Pointer(U16(sub))), uintptr(unsafe.Pointer(&ptr)), uintptr(unsafe.Pointer(&n)))
		if r == 0 || ptr == nil || n == 0 {
			return nil, 0
		}
		return ptr, n
	}
	langs := []string{"040904b0", "040904e4", "000004b0"}
	if tp, n := query(`\VarFileInfo\Translation`); tp != nil && n >= 4 {
		t := (*[2]uint16)(tp)
		langs = append([]string{hex4(t[0]) + hex4(t[1])}, langs...)
	}
	for _, l := range langs {
		for _, field := range []string{"ProductName", "FileDescription"} {
			if sp, n := query(`\StringFileInfo\` + l + `\` + field); sp != nil {
				s := syscall.UTF16ToString(unsafe.Slice((*uint16)(sp), n))
				if s != "" {
					return s
				}
			}
		}
	}
	return ""
}

func hex4(v uint16) string {
	const h = "0123456789abcdef"
	return string([]byte{h[v>>12&0xF], h[v>>8&0xF], h[v>>4&0xF], h[v&0xF]})
}

// ForegroundFullscreenPID returns the PID of the foreground window when it is
// fullscreen: Windows reports a full-screen/D3D app, or the window covers its
// whole monitor (borderless). The desktop and taskbar are excluded.
func ForegroundFullscreenPID() uint32 {
	fg := ForegroundWindow()
	if fg == 0 {
		return 0
	}
	cls := make([]uint16, 64)
	pGetClassNameW.Call(fg, uintptr(unsafe.Pointer(&cls[0])), uintptr(len(cls)))
	switch syscall.UTF16ToString(cls) {
	case "Progman", "WorkerW", "Shell_TrayWnd", "Shell_SecondaryTrayWnd":
		return 0
	}
	if pSHQueryUserNotificationState.Find() == nil {
		var st uint32
		if r, _, _ := pSHQueryUserNotificationState.Call(uintptr(unsafe.Pointer(&st))); r == 0 && (st == 2 || st == 3) {
			return WindowPID(fg) // QUNS_BUSY / QUNS_RUNNING_D3D_FULL_SCREEN
		}
	}
	var wr RECT
	pGetWindowRect.Call(fg, uintptr(unsafe.Pointer(&wr)))
	mon, _, _ := pMonitorFromWindow.Call(fg, MONITOR_DEFAULTTONEAREST)
	mi := MONITORINFO{}
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	pGetMonitorInfoW2.Call(mon, uintptr(unsafe.Pointer(&mi)))
	m := mi.RcMonitor
	if wr.Left <= m.Left && wr.Top <= m.Top && wr.Right >= m.Right && wr.Bottom >= m.Bottom {
		return WindowPID(fg)
	}
	return 0
}

// FixedDrives returns drive roots like `C:\` that currently exist.
func FixedDrives() []string {
	mask, _, _ := pGetLogicalDrives.Call()
	var out []string
	for i := 0; i < 26; i++ {
		if mask&(1<<i) != 0 {
			out = append(out, string(rune('A'+i))+`:\`)
		}
	}
	return out
}

var (
	pFindWindowW  = user32.NewProc("FindWindowW")
	pMessageBoxW  = user32.NewProc("MessageBoxW")
	pRegDeleteKey = advapi32.NewProc("RegDeleteKeyW")
)

// FindWindow finds a top-level window by class name.
func FindWindow(class string) uintptr {
	r, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(U16(class))), 0)
	return r
}

// MessageBox shows a simple information dialog.
func MessageBox(title, text string) {
	pMessageBoxW.Call(0, uintptr(unsafe.Pointer(U16(text))), uintptr(unsafe.Pointer(U16(title))), 0x40 /*MB_ICONINFORMATION*/)
}

// Run starts a program with arguments (no shell, no elevation).
func Run(path, args string) error {
	var a *uint16 // nil: no arguments
	if args != "" {
		a = U16(args)
	}
	r, _, _ := pShellExecuteW.Call(0, uintptr(unsafe.Pointer(U16("open"))), uintptr(unsafe.Pointer(U16(path))), uintptr(unsafe.Pointer(a)), 0, SW_SHOWNORMAL)
	if r <= 32 {
		return syscall.Errno(r)
	}
	return nil
}

// RegWriteHKCU writes string and DWORD values under HKCU\path, creating it.
func RegWriteHKCU(path string, strs map[string]string, dwords map[string]uint32) error {
	var k syscall.Handle
	r, _, _ := pRegCreateKeyExW.Call(uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(U16(path))), 0, 0, 0,
		uintptr(syscall.KEY_WRITE), 0, uintptr(unsafe.Pointer(&k)), 0)
	if r != 0 {
		return syscall.Errno(r)
	}
	defer syscall.RegCloseKey(k)
	for name, v := range strs {
		u := syscall.StringToUTF16(v)
		pRegSetValueExW.Call(uintptr(k), uintptr(unsafe.Pointer(U16(name))), 0, syscall.REG_SZ, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)*2))
	}
	for name, v := range dwords {
		vv := v
		pRegSetValueExW.Call(uintptr(k), uintptr(unsafe.Pointer(U16(name))), 0, syscall.REG_DWORD, uintptr(unsafe.Pointer(&vv)), 4)
	}
	return nil
}

// RegDeleteHKCU deletes a leaf key under HKCU.
func RegDeleteHKCU(path string) {
	pRegDeleteKey.Call(uintptr(syscall.HKEY_CURRENT_USER), uintptr(unsafe.Pointer(U16(path))))
}

var (
	pGetDIBits            = gdi32.NewProc("GetDIBits")
	pGetCurrentProcess    = kernel32.NewProc("GetCurrentProcess")
	pK32GetProcessMemInfo = kernel32.NewProc("K32GetProcessMemoryInfo")
	pGetProcessTimes      = kernel32.NewProc("GetProcessTimes")
)

// BitmapPixels returns top-down 32-bit BGRA pixels of a bitmap.
func BitmapPixels(dc, bmp uintptr, w, h int32) []byte {
	bi := BITMAPINFOHEADER{BiWidth: w, BiHeight: -h, BiPlanes: 1, BiBitCount: 32}
	bi.BiSize = uint32(unsafe.Sizeof(bi))
	buf := make([]byte, int(w)*int(h)*4)
	if len(buf) == 0 {
		return buf
	}
	pGetDIBits.Call(dc, bmp, 0, uintptr(h), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&bi)), 0)
	return buf
}

// MemoryInfo returns this process's working set and private bytes.
func MemoryInfo() (workingSet, private uint64) {
	var pmc struct {
		Cb                         uint32
		PageFaultCount             uint32
		PeakWorkingSetSize         uintptr
		WorkingSetSize             uintptr
		QuotaPeakPagedPoolUsage    uintptr
		QuotaPagedPoolUsage        uintptr
		QuotaPeakNonPagedPoolUsage uintptr
		QuotaNonPagedPoolUsage     uintptr
		PagefileUsage              uintptr
		PeakPagefileUsage          uintptr
		PrivateUsage               uintptr
	}
	pmc.Cb = uint32(unsafe.Sizeof(pmc))
	h, _, _ := pGetCurrentProcess.Call()
	pK32GetProcessMemInfo.Call(h, uintptr(unsafe.Pointer(&pmc)), uintptr(pmc.Cb))
	return uint64(pmc.WorkingSetSize), uint64(pmc.PrivateUsage)
}

// CPUTime returns this process's total user+kernel CPU time in 100 ns units.
func CPUTime() uint64 {
	var c, e, k, u [2]uint32
	h, _, _ := pGetCurrentProcess.Call()
	pGetProcessTimes.Call(h, uintptr(unsafe.Pointer(&c)), uintptr(unsafe.Pointer(&e)), uintptr(unsafe.Pointer(&k)), uintptr(unsafe.Pointer(&u)))
	return (uint64(k[1])<<32 | uint64(k[0])) + (uint64(u[1])<<32 | uint64(u[0]))
}

// WindowsVersion returns e.g. "Windows 11 Pro 24H2 (build 26100)".
func WindowsVersion() string {
	k := `SOFTWARE\Microsoft\Windows NT\CurrentVersion`
	name := RegStr(HKLM, k, "ProductName")
	build := RegStr(HKLM, k, "CurrentBuild")
	disp := RegStr(HKLM, k, "DisplayVersion")
	if b := len(build); b > 0 && build >= "22000" && len(name) >= 10 && name[:10] == "Windows 10" {
		name = "Windows 11" + name[10:] // ProductName still says 10 on Windows 11
	}
	return name + " " + disp + " (build " + build + ")"
}

var pPeekMessageW = user32.NewProc("PeekMessageW")

// PumpPending dispatches queued messages without blocking.
func PumpPending() {
	var m MSG
	for {
		r, _, _ := pPeekMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, 1 /*PM_REMOVE*/)
		if r == 0 {
			return
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

var pGdipDrawLine = gdiplus.NewProc("GdipDrawLine")

// Polyline strokes connected segments with a round-capped pen.
var pGdipDrawLines = gdiplus.NewProc("GdipDrawLines")

// Lines strokes one connected polyline (rgb may carry alpha in the top byte).
func (g *Graphics) Lines(rgb uint32, width float64, pts []float32) {
	if len(pts) < 4 {
		return
	}
	var pen uintptr
	pGdipCreatePen1.Call(argb(rgb), F32(width), 2, uintptr(unsafe.Pointer(&pen)))
	pGdipDrawLines.Call(g.g, pen, uintptr(unsafe.Pointer(&pts[0])), uintptr(len(pts)/2))
	pGdipDeletePen.Call(pen)
}

func (g *Graphics) Polyline(rgb uint32, width float64, pts ...[2]float64) {
	var pen uintptr
	pGdipCreatePen1.Call(argb(rgb), F32(width), 2, uintptr(unsafe.Pointer(&pen)))
	for i := 1; i < len(pts); i++ {
		pGdipDrawLine.Call(g.g, pen, F32(pts[i-1][0]), F32(pts[i-1][1]), F32(pts[i][0]), F32(pts[i][1]))
	}
	pGdipDeletePen.Call(pen)
}

// Confirm asks a yes/no question; true = Yes.
func Confirm(title, text string) bool {
	r, _, _ := pMessageBoxW.Call(0, uintptr(unsafe.Pointer(U16(text))), uintptr(unsafe.Pointer(U16(title))), 0x4|0x20|0x100 /*YESNO|ICONQUESTION|DEFBUTTON2*/)
	return r == 6 // IDYES
}

var (
	pGdipAddPathLine     = gdiplus.NewProc("GdipAddPathLine")
	pGdipAddPathBezier   = gdiplus.NewProc("GdipAddPathBezier")
	pGdipStartPathFigure = gdiplus.NewProc("GdipStartPathFigure")
	pGdipCreatePath2     = gdiplus.NewProc("GdipCreatePath")
)

// PathCmd is one absolute vector command: 'M', 'L', 'C' (3 points) or 'Z'.
type PathCmd struct {
	Cmd byte
	Pts [][2]float64
}

// FillPath fills vector outlines (e.g. the brand wordmark), transformed by
// p' = (tx + x*scale, ty + y*scale), antialiased, non-zero winding.
func (g *Graphics) FillPath(rgb uint32, tx, ty, scale float64, cmds []PathCmd) {
	var p uintptr
	pGdipCreatePath2.Call(1 /*FillModeWinding*/, uintptr(unsafe.Pointer(&p)))
	X := func(v [2]float64) (uintptr, uintptr) { return F32(tx + v[0]*scale), F32(ty + v[1]*scale) }
	var cur [2]float64
	for _, c := range cmds {
		switch c.Cmd {
		case 'M':
			pGdipStartPathFigure.Call(p)
			cur = c.Pts[0]
		case 'L':
			x1, y1 := X(cur)
			x2, y2 := X(c.Pts[0])
			pGdipAddPathLine.Call(p, x1, y1, x2, y2)
			cur = c.Pts[0]
		case 'C':
			x1, y1 := X(cur)
			x2, y2 := X(c.Pts[0])
			x3, y3 := X(c.Pts[1])
			x4, y4 := X(c.Pts[2])
			pGdipAddPathBezier.Call(p, x1, y1, x2, y2, x3, y3, x4, y4)
			cur = c.Pts[2]
		case 'Z':
			pGdipClosePathFigure.Call(p)
		}
	}
	var br uintptr
	pGdipCreateSolidFill.Call(argb(rgb), uintptr(unsafe.Pointer(&br)))
	pGdipFillPath.Call(g.g, br, p)
	pGdipDeleteBrush.Call(br)
	pGdipDeletePath.Call(p)
}

var pGetCurrentPackageFullName = kernel32.NewProc("GetCurrentPackageFullName")

// IsPackaged reports whether AFKed is running from an MSIX package (the
// Microsoft Store build). Packaged builds don't self-install, don't write the
// Run key (the manifest's startup task handles startup) and uninstall via
// Windows.
func IsPackaged() bool {
	if pGetCurrentPackageFullName.Find() != nil {
		return false // Windows 7/8: never packaged
	}
	var n uint32
	r, _, _ := pGetCurrentPackageFullName.Call(uintptr(unsafe.Pointer(&n)), 0)
	return r != 15700 // APPMODEL_ERROR_NO_PACKAGE
}

// ExclusiveFullscreen reports whether a Direct3D exclusive-fullscreen app is
// running (Windows' QUNS_RUNNING_D3D_FULL_SCREEN). Nothing can be drawn over
// such a game, so AFKed must not keep forcing itself on top.
func ExclusiveFullscreen() bool {
	if pSHQueryUserNotificationState.Find() != nil {
		return false
	}
	var st uint32
	r, _, _ := pSHQueryUserNotificationState.Call(uintptr(unsafe.Pointer(&st)))
	return r == 0 && st == 3
}

// ---- GDI+ images ------------------------------------------------------------

var (
	pGdipCreateBitmapFromScan0 = gdiplus.NewProc("GdipCreateBitmapFromScan0")
	pGdipDisposeImage          = gdiplus.NewProc("GdipDisposeImage")
	pGdipDrawImageRectRect     = gdiplus.NewProc("GdipDrawImageRectRect")
	pGdipSetInterpolationMode  = gdiplus.NewProc("GdipSetInterpolationMode")
	pGdipSaveGraphics          = gdiplus.NewProc("GdipSaveGraphics")
	pGdipRestoreGraphics       = gdiplus.NewProc("GdipRestoreGraphics")
	pGdipSetClipPath           = gdiplus.NewProc("GdipSetClipPath")
)

// DrawImage draws premultiplied BGRA pixels (w×h) cover-fitted into the
// destination rectangle with rounded corners: the source is cropped to the
// destination's aspect ratio around its centre.
func (g *Graphics) DrawImage(bgra []byte, w, h int, x, y, dw, dh, radius float64) {
	if w <= 0 || h <= 0 || len(bgra) < w*h*4 || dw <= 0 || dh <= 0 {
		return
	}
	x, y, dw, dh = Snap(x, y, dw, dh) // whole pixels: crisp thumbnails and logos
	var bmp uintptr
	const pixelFormat32bppPARGB = 0x000E200B
	if r, _, _ := pGdipCreateBitmapFromScan0.Call(uintptr(w), uintptr(h), uintptr(w*4), pixelFormat32bppPARGB,
		uintptr(unsafe.Pointer(&bgra[0])), uintptr(unsafe.Pointer(&bmp))); r != 0 || bmp == 0 {
		return
	}
	defer pGdipDisposeImage.Call(bmp)
	// Cover fit.
	sw, sh := float64(w), float64(h)
	sx, sy := 0.0, 0.0
	if sw/sh > dw/dh {
		nw := sh * dw / dh
		sx, sw = (sw-nw)/2, nw
	} else {
		nh := sw * dh / dw
		sy, sh = (sh-nh)/2, nh
	}
	var state uint32
	pGdipSaveGraphics.Call(g.g, uintptr(unsafe.Pointer(&state)))
	path := g.roundPath(x, y, dw, dh, radius)
	pGdipSetClipPath.Call(g.g, path, 1 /*CombineModeIntersect*/)
	pGdipSetInterpolationMode.Call(g.g, 7 /*HighQualityBicubic*/)
	pGdipDrawImageRectRect.Call(g.g, bmp, F32(x), F32(y), F32(dw), F32(dh), F32(sx), F32(sy), F32(sw), F32(sh), 2 /*UnitPixel*/, 0, 0, 0)
	pGdipRestoreGraphics.Call(g.g, uintptr(state))
	pGdipDeletePath.Call(path)
	// GDI+ reads the pixels through the bitmap until it is drawn: keep the
	// Go memory alive to here (B136 hardening: the bitmap points into it).
	runtime.KeepAlive(bgra)
}

// ---- Global hotkey ------------------------------------------------------------

var (
	pRegisterHotKey   = user32.NewProc("RegisterHotKey")
	pUnregisterHotKey = user32.NewProc("UnregisterHotKey")
)

const (
	WM_HOTKEY    = 0x0312
	MOD_ALT      = 0x0001
	MOD_CONTROL  = 0x0002
	MOD_SHIFT    = 0x0004
	MOD_NOREPEAT = 0x4000
)

// RegisterHotKey registers a system-wide shortcut delivered as WM_HOTKEY to
// hwnd. It reads no keystrokes itself and never touches other processes.
func RegisterHotKey(hwnd uintptr, id int, mods, vk uint32) bool {
	r, _, _ := pRegisterHotKey.Call(hwnd, uintptr(id), uintptr(mods), uintptr(vk))
	return r != 0
}

func UnregisterHotKey(hwnd uintptr, id int) { pUnregisterHotKey.Call(hwnd, uintptr(id)) }

// ---- Crossfade ------------------------------------------------------------------

var (
	msimg32     = syscall.NewLazyDLL("msimg32.dll")
	pAlphaBlend = msimg32.NewProc("AlphaBlend")
)

// AlphaBlend draws src over dst with a constant opacity (0–255).
func AlphaBlend(dst uintptr, w, h int32, src uintptr, alpha uint8) {
	// BLENDFUNCTION{AC_SRC_OVER, 0, alpha, 0} packed little-endian.
	bf := uintptr(alpha) << 16
	pAlphaBlend.Call(dst, 0, 0, uintptr(w), uintptr(h), src, 0, 0, uintptr(w), uintptr(h), bf)
}

var pSystemParametersInfoW = user32.NewProc("SystemParametersInfoW")

// ReduceMotion reports whether Windows' "Show animations in Windows"
// (Settings › Accessibility › Visual effects) is off.
func ReduceMotion() bool {
	const spiGetClientAreaAnimation = 0x1042
	var on int32 = 1
	r, _, _ := pSystemParametersInfoW.Call(spiGetClientAreaAnimation, 0, uintptr(unsafe.Pointer(&on)), 0)
	return r != 0 && on == 0
}

const (
	WM_CHAR      = 0x0102
	WM_KEYUP     = 0x0101
	WM_KILLFOCUS = 0x0008
	VK_CONTROL   = 0x11
	VK_SHIFT     = 0x10
	VK_MENU      = 0x12 // Alt
	VK_LWIN      = 0x5B
	VK_RWIN      = 0x5C
	VK_ESCAPE    = 0x1B

	WM_SYSKEYDOWN  = 0x0104
	WM_MBUTTONDOWN = 0x0207
	WM_MBUTTONUP   = 0x0208
	IDC_SIZENS     = 32645
)

var pGetKeyState = user32.NewProc("GetKeyState")
var pGetAsyncKeyState = user32.NewProc("GetAsyncKeyState")

// CtrlHeld: Ctrl is down right now, whichever window has the keyboard
// (the overlay never takes focus from the game, so GetKeyState would miss it).
// KeyHeld: a key is down right now, whichever window has the keyboard.
func KeyHeld(vk int) bool {
	r, _, _ := pGetAsyncKeyState.Call(uintptr(vk))
	return r&0x8000 != 0
}

func CtrlHeld() bool {
	r, _, _ := pGetAsyncKeyState.Call(0x11) // VK_CONTROL
	return r&0x8000 != 0
}

// KeyDown reports whether a virtual key is held (for Ctrl+K).
func KeyDown(vk int) bool {
	r, _, _ := pGetKeyState.Call(uintptr(vk))
	return int16(r) < 0
}

const (
	WM_NCHITTEST     = 0x0084
	WM_EXITSIZEMOVE  = 0x0232
	WM_ENTERSIZEMOVE = 0x0231
	HTCAPTION        = 2
)

// WindowRect returns a window's screen rectangle.
func WindowRect(h uintptr) RECT {
	var r RECT
	pGetWindowRect.Call(h, uintptr(unsafe.Pointer(&r)))
	return r
}

// MonitorRectForWindow returns the full rectangle (physical px) of the
// monitor showing hwnd, or the primary monitor if hwnd is 0.
func MonitorRectForWindow(hwnd uintptr) RECT {
	var mon uintptr
	if hwnd != 0 {
		mon, _, _ = pMonitorFromWindow.Call(hwnd, MONITOR_DEFAULTTONEAREST)
	} else {
		mon, _, _ = pMonitorFromPoint.Call(0, MONITOR_DEFAULTTOPRIMARY)
	}
	mi := MONITORINFO{}
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	pGetMonitorInfoW2.Call(mon, uintptr(unsafe.Pointer(&mi)))
	return mi.RcMonitor
}

var (
	pEnumWindows        = user32.NewProc("EnumWindows")
	pGetWindow          = user32.NewProc("GetWindow")
	pGetWindowTextW     = user32.NewProc("GetWindowTextW")
	pIsIconic           = user32.NewProc("IsIconic")
	pSwitchToThisWindow = user32.NewProc("SwitchToThisWindow")
	enumCB              uintptr
	enumOut             []TopWindow
)

// TopWindow is a top-level window (for raising the player's Discord).
type TopWindow struct {
	Handle    uintptr
	PID       uint32
	Title     string
	Visible   bool
	Owned     bool
	Minimized bool
	Tool      bool // WS_EX_TOOLWINDOW: pop-ups, toasts (not an app's main window)
	Cloaked   bool // hidden by Windows (another desktop, suspended app)
	W, H      int32
}

var (
	pGetWindowLongPtrW     = user32.NewProc("GetWindowLongPtrW")
	pDwmGetWindowAttribute = syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmGetWindowAttribute")
)

func windowExtras(h uintptr) (tool, cloaked bool, w, hh int32) {
	gwlExStyle := -20
	ex, _, _ := pGetWindowLongPtrW.Call(h, uintptr(gwlExStyle))
	tool = ex&0x80 != 0 // WS_EX_TOOLWINDOW
	if pDwmGetWindowAttribute.Find() == nil {
		var c uint32
		if r, _, _ := pDwmGetWindowAttribute.Call(h, 14 /* DWMWA_CLOAKED */, uintptr(unsafe.Pointer(&c)), 4); r == 0 {
			cloaked = c != 0
		}
	}
	r := WindowRect(h)
	return tool, cloaked, r.Right - r.Left, r.Bottom - r.Top
}

// TopWindows lists top-level windows, front to back (Windows' z-order),
// (UI thread only: not reentrant).
func TopWindows() []TopWindow {
	if enumCB == 0 {
		enumCB = syscall.NewCallback(func(h, _ uintptr) uintptr {
			var buf [256]uint16
			n, _, _ := pGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&buf[0])), 256)
			owner, _, _ := pGetWindow.Call(h, 4) // GW_OWNER
			ic, _, _ := pIsIconic.Call(h)
			vis := IsWindowVisible(h)
			tw := TopWindow{Handle: h, PID: WindowPID(h), Title: syscall.UTF16ToString(buf[:n]), Visible: vis, Owned: owner != 0, Minimized: ic != 0}
			if vis {
				tw.Tool, tw.Cloaked, tw.W, tw.H = windowExtras(h)
			}
			enumOut = append(enumOut, tw)
			return 1
		})
	}
	enumOut = nil
	pEnumWindows.Call(enumCB, 0)
	out := enumOut
	enumOut = nil
	return out
}

// RaiseWindow restores a window if minimized and brings it to the front.
func RaiseWindow(h uintptr) {
	if r, _, _ := pIsIconic.Call(h); r != 0 {
		ShowWindow(h, 9) // SW_RESTORE
	}
	SetForegroundWindow(h)
	pSwitchToThisWindow.Call(h, 1) // Alt+Tab-style switch where focus rules refuse the above
}

var pPlaySoundW = syscall.NewLazyDLL("winmm.dll").NewProc("PlaySoundW")

// PlayWave plays an in-memory WAV once, asynchronously, through the default
// device at the OS mixer's level (no gain applied; no fallback beep).
// wav must stay alive while it plays (package-level data).
func PlayWave(wav []byte) bool {
	if len(wav) == 0 || pPlaySoundW.Find() != nil {
		return false
	}
	const sndAsync, sndNoDefault, sndMemory = 0x0001, 0x0002, 0x0004
	r, _, _ := pPlaySoundW.Call(uintptr(unsafe.Pointer(&wav[0])), 0, sndAsync|sndNoDefault|sndMemory)
	return r != 0
}

// QuietHours: Windows Focus assist / Do not disturb or presentation mode is
// on, so notifications stay silent. (A full-screen game alone doesn't count:
// that's where AFKed is meant to help.)
func QuietHours() bool {
	if pSHQueryUserNotificationState.Find() != nil {
		return false
	}
	var st int32
	if r, _, _ := pSHQueryUserNotificationState.Call(uintptr(unsafe.Pointer(&st))); r != 0 {
		return false
	}
	const qunsPresentationMode, qunsQuietTime = 4, 6
	return st == qunsPresentationMode || st == qunsQuietTime
}

var pGetDoubleClickTime = syscall.NewLazyDLL("user32.dll").NewProc("GetDoubleClickTime")

// DoubleClickTime: the player's double-click speed (Windows setting).
func DoubleClickTime() time.Duration {
	if pGetDoubleClickTime.Find() != nil {
		return 500 * time.Millisecond
	}
	ms, _, _ := pGetDoubleClickTime.Call()
	if ms == 0 {
		ms = 500
	}
	return time.Duration(ms) * time.Millisecond
}
