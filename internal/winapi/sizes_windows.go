package winapi

import "unsafe"

// Compile-time guards: each line fails to build if a struct's size differs
// from the Windows x64 SDK definition. Wrong struct layouts are the most
// common source of silent Win32 failures, so we check them at build time.
var (
	_ [unsafe.Sizeof(NOTIFYICONDATAW{}) - 976]byte
	_ [976 - unsafe.Sizeof(NOTIFYICONDATAW{})]byte
	_ [unsafe.Sizeof(MSG{}) - 48]byte
	_ [48 - unsafe.Sizeof(MSG{})]byte
	_ [unsafe.Sizeof(WNDCLASSEXW{}) - 80]byte
	_ [80 - unsafe.Sizeof(WNDCLASSEXW{})]byte
	_ [unsafe.Sizeof(PAINTSTRUCT{}) - 72]byte
	_ [72 - unsafe.Sizeof(PAINTSTRUCT{})]byte
	_ [unsafe.Sizeof(MONITORINFO{}) - 40]byte
	_ [40 - unsafe.Sizeof(MONITORINFO{})]byte
	_ [unsafe.Sizeof(TRACKMOUSEEVENT{}) - 24]byte
	_ [24 - unsafe.Sizeof(TRACKMOUSEEVENT{})]byte
	_ [unsafe.Sizeof(ICONINFO{}) - 32]byte
	_ [32 - unsafe.Sizeof(ICONINFO{})]byte
	_ [unsafe.Sizeof(BITMAPINFOHEADER{}) - 40]byte
	_ [40 - unsafe.Sizeof(BITMAPINFOHEADER{})]byte
)
