package winapi

import (
	"runtime"
	"runtime/debug"
	"syscall"
	"testing"
)

// B136, proven by a crash dump (CI crash-hunt run 49969100685): the message
// loop's MSG sat on the UI goroutine's stack (the ptr() helper hid it from
// escape analysis). DispatchMessage runs the window procedure, a Go
// callback on that same goroutine; when the callback grew the stack, Go
// moved it, and user32!DispatchMessageWorker then wrote into the MSG's old
// address ("mov [rbx+10h], r12", rbx = freed Go stack): heap corruption,
// then c0000005 in ntdll. This runs the loop with a window procedure that
// grows the stack on every message and frees memory back to Windows, as
// the overlay does when it hides.
var deep func(int) int

func init() {
	deep = func(n int) int {
		var pad [512]byte
		pad[n%512] = byte(n)
		if n == 0 {
			return int(pad[0])
		}
		return deep(n-1) + int(pad[n%512])
	}
}

func TestDispatchSurvivesStackGrowthInTheWindowProc(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const wmTest = 0x0400 + 7
	got := 0
	proc := syscall.NewCallback(func(h, msg, w, l uintptr) uintptr {
		if uint32(msg) == wmTest {
			got++
			_ = deep(2000 + got%7) // ~1 MB of frames: the goroutine stack must move
			debug.FreeOSMemory()   // the old stack goes back to Windows
			if got < 60 {
				PostMessage(h, wmTest, 0, 0)
			} else {
				PostQuitMessage(0)
			}
			return 0
		}
		return DefWindowProc(h, uint32(msg), w, l)
	})
	if err := RegisterClass("AFKedStackTest", proc); err != nil {
		t.Fatal(err)
	}
	h, err := CreateWindow(0, "AFKedStackTest", "", 0, 0, 0, 10, 10)
	if err != nil || h == 0 {
		t.Fatal(err)
	}
	defer DestroyWindow(h)
	// The app's own loop (MessageLoop), as AFKed runs it.
	PostMessage(h, wmTest, 0, 0)
	MessageLoop()
	if got != 60 {
		t.Fatalf("dispatched %d of 60", got)
	}
}
