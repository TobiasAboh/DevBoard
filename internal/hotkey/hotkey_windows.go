//go:build windows

package hotkey

import (
	"context"
	"fmt"
	"log"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	user32                 = syscall.NewLazyDLL("user32.dll")
	kernel32               = syscall.NewLazyDLL("kernel32.dll")
	procRegisterHotKey     = user32.NewProc("RegisterHotKey")
	procUnregisterHotKey   = user32.NewProc("UnregisterHotKey")
	procGetMessageW        = user32.NewProc("GetMessageW")
	procPostThreadMessageW = user32.NewProc("PostThreadMessageW")
	procGetCurrentThreadId = kernel32.NewProc("GetCurrentThreadId")
)

const (
	MOD_ALT      = 0x0001
	MOD_CONTROL  = 0x0002
	MOD_SHIFT    = 0x0004
	MOD_WIN      = 0x0008
	MOD_NOREPEAT = 0x4000

	WM_HOTKEY = 0x0312
	WM_QUIT   = 0x0012

	VK_V = 0x56 // Virtual key code for 'V'
	VK_M = 0x4D // Virtual key code for 'M'
)

type POINT struct {
	X, Y int32
}

type MSG struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
}

// Start begins a Windows message loop on a dedicated OS thread listening for global Alt+V and Alt+M.
func Start(ctx context.Context, onVerify Handler, onMiniboard ...Handler) *Listener {
	hotkeyCtx, cancel := context.WithCancel(ctx)
	listener := &Listener{cancel: cancel}

	var miniboardHandler Handler
	if len(onMiniboard) > 0 {
		miniboardHandler = onMiniboard[0]
	}

	ready := make(chan error, 1)

	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		tId, _, _ := procGetCurrentThreadId.Call()
		threadID := uint32(tId)
		hotkeyIDVerify := int32(1001)
		hotkeyIDMiniboard := int32(1002)

		// 1. Try registering Alt+V with MOD_NOREPEAT, fallback to plain MOD_ALT
		res, _, err := procRegisterHotKey.Call(0, uintptr(hotkeyIDVerify), uintptr(MOD_ALT|MOD_NOREPEAT), uintptr(VK_V))
		if res == 0 {
			res, _, err = procRegisterHotKey.Call(0, uintptr(hotkeyIDVerify), uintptr(MOD_ALT), uintptr(VK_V))
			if res == 0 {
				log.Printf("[GlobalHotkey] Warning: failed to register Alt+V hotkey: %v", err)
				ready <- fmt.Errorf("failed to register Alt+V hotkey: %w", err)
				return
			}
		}

		// 2. Try registering Alt+M for Miniboard toggle
		if miniboardHandler != nil {
			resM, _, errM := procRegisterHotKey.Call(0, uintptr(hotkeyIDMiniboard), uintptr(MOD_ALT|MOD_NOREPEAT), uintptr(VK_M))
			if resM == 0 {
				resM, _, errM = procRegisterHotKey.Call(0, uintptr(hotkeyIDMiniboard), uintptr(MOD_ALT), uintptr(VK_M))
				if resM == 0 {
					log.Printf("[GlobalHotkey] Warning: failed to register Alt+M hotkey: %v", errM)
				}
			}
		}

		log.Printf("[GlobalHotkey] System-wide shortcuts (Alt+V, Alt+M) registered successfully on thread %d", threadID)
		ready <- nil

		defer func() {
			procUnregisterHotKey.Call(0, uintptr(hotkeyIDVerify))
			if miniboardHandler != nil {
				procUnregisterHotKey.Call(0, uintptr(hotkeyIDMiniboard))
			}
			log.Printf("[GlobalHotkey] Unregistered global hotkeys")
		}()

		// Goroutine to post WM_QUIT when context is cancelled
		stopCh := make(chan struct{})
		go func() {
			select {
			case <-hotkeyCtx.Done():
				procPostThreadMessageW.Call(uintptr(threadID), uintptr(WM_QUIT), 0, 0)
			case <-stopCh:
			}
		}()
		defer close(stopCh)

		var msg MSG
		for {
			ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			// If GetMessage retrieves WM_QUIT, ret is 0. If error, ret is -1.
			if int32(ret) <= 0 {
				break
			}

			if msg.Message == WM_HOTKEY {
				switch int32(msg.WParam) {
				case hotkeyIDVerify:
					log.Printf("[GlobalHotkey] Alt+V pressed system-wide!")
					if onVerify != nil {
						go onVerify()
					}
				case hotkeyIDMiniboard:
					log.Printf("[GlobalHotkey] Alt+M pressed system-wide!")
					if miniboardHandler != nil {
						go miniboardHandler()
					}
				}
			}
		}
	}()

	// Wait briefly for registration confirmation
	select {
	case err := <-ready:
		if err != nil {
			log.Printf("[GlobalHotkey] Start error: %v", err)
		}
	case <-hotkeyCtx.Done():
	}

	return listener
}
