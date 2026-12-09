package winapi

// Screen-reader support (founder list 2026-12-08, item 5). The overlay draws
// itself with GDI+, so assistive tech sees an empty window. This is a
// minimal UI Automation server-side provider for that window: it exposes a
// name ("AFKed briefing: <game>") and the visible text as help text, and
// raises a notification so Narrator/NVDA read each new briefing aloud.
// Pure syscall COM: a 7-entry IRawElementProviderSimple vtable built from
// Go callbacks (no cgo, no dependencies).

import (
	"sync"
	"syscall"
	"unsafe"
)

var (
	uiacore  = syscall.NewLazyDLL("uiautomationcore.dll")
	oleaut32 = syscall.NewLazyDLL("oleaut32.dll")

	pUiaReturnRawElementProvider = uiacore.NewProc("UiaReturnRawElementProvider")
	pUiaHostProviderFromHwnd     = uiacore.NewProc("UiaHostProviderFromHwnd")
	pUiaRaiseNotificationEvent   = uiacore.NewProc("UiaRaiseNotificationEvent")
	pUiaClientsAreListening      = uiacore.NewProc("UiaClientsAreListening")
	pSysAllocString              = oleaut32.NewProc("SysAllocString")
	pSysFreeString               = oleaut32.NewProc("SysFreeString")
)

const (
	WM_GETOBJECT    = 0x003D
	uiaRootObjectID = -25

	uiaNameProperty        = 30005
	uiaControlTypeProperty = 30003
	uiaHelpTextProperty    = 30013
	uiaIsContentProperty   = 30017
	uiaIsControlProperty   = 30016
	uiaWindowControlType   = 50032

	vtEmpty = 0
	vtI4    = 3
	vtBSTR  = 8
	vtBool  = 11

	sOK          = 0
	eNoInterface = 0x80004002
	ePointer     = 0x80004003
)

var (
	iidIUnknown = [16]byte{0, 0, 0, 0, 0, 0, 0, 0, 0xC0, 0, 0, 0, 0, 0, 0, 0x46}
	// IRawElementProviderSimple {d6dd68d1-86fd-4332-8666-9abedea2d24c}
	iidRawSimple = [16]byte{0xd1, 0x68, 0xdd, 0xd6, 0xfd, 0x86, 0x32, 0x43, 0x86, 0x66, 0x9a, 0xbe, 0xde, 0xa2, 0xd2, 0x4c}
)

// AccessibleWindow is the UIA provider for one window.
type AccessibleWindow struct {
	vtbl *[7]uintptr // must stay the first field: COM reads it at offset 0
	hwnd uintptr
	mu   sync.Mutex
	name string
	text string
}

var (
	uiaVtbl     [7]uintptr
	uiaVtblOnce sync.Once
	uiaLive     = map[uintptr]*AccessibleWindow{} // keeps providers reachable (COM holds raw pointers)
	uiaLiveMu   sync.Mutex
)

func uiaSelf(this uintptr) *AccessibleWindow {
	uiaLiveMu.Lock()
	defer uiaLiveMu.Unlock()
	return uiaLive[this]
}

func initUIAVtbl() {
	uiaVtbl = [7]uintptr{
		syscall.NewCallback(func(this, riid, out uintptr) uintptr { // QueryInterface
			if out == 0 {
				return ePointer
			}
			id := *(*[16]byte)(up(riid))
			if id == iidIUnknown || id == iidRawSimple {
				*(*uintptr)(up(out)) = this
				return sOK
			}
			*(*uintptr)(up(out)) = 0
			return eNoInterface
		}),
		syscall.NewCallback(func(this uintptr) uintptr { return 1 }), // AddRef: lives as long as its window
		syscall.NewCallback(func(this uintptr) uintptr { return 1 }), // Release
		syscall.NewCallback(func(this, out uintptr) uintptr { // get_ProviderOptions
			*(*uint32)(up(out)) = 0x1 | 0x20 // ServerSideProvider | UseComThreading
			return sOK
		}),
		syscall.NewCallback(func(this, pattern, out uintptr) uintptr { // GetPatternProvider
			*(*uintptr)(up(out)) = 0
			return sOK
		}),
		syscall.NewCallback(func(this, prop, out uintptr) uintptr { // GetPropertyValue
			v := (*[24]byte)(up(out))
			*v = [24]byte{}
			a := uiaSelf(this)
			if a == nil {
				return sOK
			}
			a.mu.Lock()
			name, text := a.name, a.text
			a.mu.Unlock()
			switch int32(prop) {
			case uiaNameProperty:
				setBSTR(v, name)
			case uiaHelpTextProperty:
				setBSTR(v, text)
			case uiaControlTypeProperty:
				*(*uint16)(unsafe.Pointer(&v[0])) = vtI4
				*(*int32)(unsafe.Pointer(&v[8])) = uiaWindowControlType
			case uiaIsContentProperty, uiaIsControlProperty:
				*(*uint16)(unsafe.Pointer(&v[0])) = vtBool
				*(*int16)(unsafe.Pointer(&v[8])) = -1 // VARIANT_TRUE
			}
			return sOK
		}),
		syscall.NewCallback(func(this, out uintptr) uintptr { // get_HostRawElementProvider
			a := uiaSelf(this)
			if a == nil {
				*(*uintptr)(up(out)) = 0
				return sOK
			}
			r, _, _ := pUiaHostProviderFromHwnd.Call(a.hwnd, out)
			return r
		}),
	}
}

func setBSTR(v *[24]byte, s string) {
	if s == "" {
		return
	}
	b, _, _ := pSysAllocString.Call(uintptr(unsafe.Pointer(U16(s))))
	if b == 0 {
		return
	}
	*(*uint16)(unsafe.Pointer(&v[0])) = vtBSTR
	*(*uintptr)(unsafe.Pointer(&v[8])) = b
}

// NewAccessibleWindow makes the provider for hwnd. Nil when UI Automation
// isn't available (very old Windows): the overlay then works as before.
func NewAccessibleWindow(hwnd uintptr) *AccessibleWindow {
	if uiacore.Load() != nil || oleaut32.Load() != nil {
		return nil
	}
	uiaVtblOnce.Do(initUIAVtbl)
	a := &AccessibleWindow{vtbl: &uiaVtbl, hwnd: hwnd, name: "AFKed"}
	uiaLiveMu.Lock()
	uiaLive[uintptr(unsafe.Pointer(a))] = a
	uiaLiveMu.Unlock()
	return a
}

// Set updates what screen readers get: the window name and its text.
func (a *AccessibleWindow) Set(name, text string) {
	if a == nil {
		return
	}
	a.mu.Lock()
	a.name, a.text = name, text
	a.mu.Unlock()
}

// HandleGetObject answers WM_GETOBJECT for UI Automation clients.
func (a *AccessibleWindow) HandleGetObject(w, l uintptr) (uintptr, bool) {
	if a == nil || int32(l) != uiaRootObjectID {
		return 0, false
	}
	r, _, _ := pUiaReturnRawElementProvider.Call(a.hwnd, w, l, uintptr(unsafe.Pointer(a)))
	return r, true
}

// Announce asks screen readers to read text now (Windows 10 1709+). It
// does nothing when no assistive tech is listening.
func (a *AccessibleWindow) Announce(text string) error {
	if a == nil || text == "" || pUiaRaiseNotificationEvent.Find() != nil {
		return nil
	}
	if r, _, _ := pUiaClientsAreListening.Call(); r == 0 {
		return nil
	}
	s, _, _ := pSysAllocString.Call(uintptr(unsafe.Pointer(U16(text))))
	id, _, _ := pSysAllocString.Call(uintptr(unsafe.Pointer(U16("AFKed.briefing"))))
	defer pSysFreeString.Call(s)
	defer pSysFreeString.Call(id)
	// NotificationKind_Other (4), NotificationProcessing_ImportantMostRecent (1)
	r, _, _ := pUiaRaiseNotificationEvent.Call(uintptr(unsafe.Pointer(a)), 4, 1, s, id)
	if r != sOK {
		return syscall.Errno(r)
	}
	return nil
}

// SelfTestName calls the provider the way a client would (QueryInterface,
// then GetPropertyValue(Name)) and returns the name it reports. Used by the
// Windows self-test as evidence the COM plumbing works.
func (a *AccessibleWindow) SelfTestName() (string, bool) {
	if a == nil {
		return "", false
	}
	this := uintptr(unsafe.Pointer(a))
	var out uintptr
	if r, _, _ := syscall.SyscallN(uiaVtbl[0], this, uintptr(unsafe.Pointer(&iidRawSimple)), uintptr(unsafe.Pointer(&out))); r != sOK || out != this {
		return "", false
	}
	var v [24]byte
	syscall.SyscallN(uiaVtbl[5], this, uiaNameProperty, uintptr(unsafe.Pointer(&v)))
	if *(*uint16)(unsafe.Pointer(&v[0])) != vtBSTR {
		return "", false
	}
	b := *(*uintptr)(unsafe.Pointer(&v[8]))
	defer pSysFreeString.Call(b)
	var u []uint16
	for i := uintptr(0); i < 1<<15; i++ {
		c := *(*uint16)(up(b + i*2))
		if c == 0 {
			break
		}
		u = append(u, c)
	}
	return syscall.UTF16ToString(u), true
}

// up turns a pointer that Windows handed us as a uintptr back into one Go
// can dereference (COM out-parameters and BSTRs live outside the Go heap).
func up(p uintptr) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&p)) }
