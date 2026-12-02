//go:build darwin && !purego

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa

#include <stdbool.h>
#include <dispatch/dispatch.h>
#import <Cocoa/Cocoa.h>

static void runOnMain(void (^work)(void)) {
    if ([NSThread isMainThread]) {
        work();
    } else {
        dispatch_sync(dispatch_get_main_queue(), work);
    }
}

// primeWindow puts the window on screen fully transparent and click-through
// without activating the app or taking key focus.
static void primeWindow(void* handle) {
    NSWindow* window = (NSWindow*)handle;
    if (window == nil) return;
    runOnMain(^{
        [window setAlphaValue:0.0];
        [window setIgnoresMouseEvents:YES];
        [window orderFrontRegardless];
    });
}

// unprimeWindow restores a primed window. When keepVisible is false the
// window is also taken off screen.
static void unprimeWindow(void* handle, bool keepVisible) {
    NSWindow* window = (NSWindow*)handle;
    if (window == nil) return;
    runOnMain(^{
        if (!keepVisible) {
            [window orderOut:nil];
        }
        [window setIgnoresMouseEvents:NO];
        [window setAlphaValue:1.0];
    });
}
*/
import "C"

import "unsafe"

// primeHiddenWindow shows the window invisibly so WebKit treats the page as
// visible while it boots.
func primeHiddenWindow(nativeWindow unsafe.Pointer) bool {
	if nativeWindow == nil {
		return false
	}
	C.primeWindow(nativeWindow)
	return true
}

// unprimeHiddenWindow restores a primed window, hiding it unless keepVisible.
func unprimeHiddenWindow(nativeWindow unsafe.Pointer, keepVisible bool) {
	C.unprimeWindow(nativeWindow, C.bool(keepVisible))
}
