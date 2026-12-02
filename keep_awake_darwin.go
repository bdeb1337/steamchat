//go:build darwin && !purego

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework WebKit

#include <stdbool.h>
#include <dispatch/dispatch.h>
#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>
#import <objc/message.h>
#import <objc/runtime.h>

// setFeature sets a WebKit feature flag (+[WKPreferences _features], keyed by
// name) through the private -[WKPreferences _setEnabled:forFeature:]. It
// does nothing if this WebKit lacks the API or the flag.
static bool setFeature(WKPreferences* prefs, NSString* key, BOOL enabled) {
    SEL listSel = NSSelectorFromString(@"_features");
    SEL setSel = NSSelectorFromString(@"_setEnabled:forFeature:");
    if (![[WKPreferences class] respondsToSelector:listSel] || ![prefs respondsToSelector:setSel]) {
        return false;
    }
    NSArray* features = ((NSArray* (*)(id, SEL))objc_msgSend)([WKPreferences class], listSel);
    for (id feature in features) {
        if ([[feature valueForKey:@"key"] isEqualToString:key]) {
            ((void (*)(id, SEL, BOOL, id))objc_msgSend)(prefs, setSel, enabled, feature);
            return true;
        }
    }
    return false;
}

// keepAwakeFeatures stops RunningBoard from throttling and then suspending
// a hidden page's WebContent process (about four minutes after the window is
// hidden), which lets Steam's connection lapse. WebKit reads these flags when
// a web view is created; setting them later has no effect. Returns a bit per
// flag applied.
static int keepAwakeFeatures(WKPreferences* prefs) {
    int applied = 0;
    if (setFeature(prefs, @"BackgroundWebContentRunningBoardThrottlingEnabled", NO)) applied |= 1;
    if (setFeature(prefs, @"ShouldTakeNearSuspendedAssertions", YES)) applied |= 2;
    if (setFeature(prefs, @"ShouldDropNearSuspendedAssertionAfterDelay", NO)) applied |= 4;
    if (setFeature(prefs, @"PageVisibilityBasedProcessSuppressionEnabled", NO)) applied |= 8;
    if (setFeature(prefs, @"HiddenPageDOMTimerThrottlingEnabled", NO)) applied |= 16;
    return applied;
}

static IMP originalWebViewInit = NULL;
static int webViewInitFeatures = -1;

static id webViewInitKeepAwake(id self, SEL cmd, NSRect frame, WKWebViewConfiguration* configuration) {
    if (configuration != nil) {
        webViewInitFeatures = keepAwakeFeatures(configuration.preferences);
    }
    return ((id (*)(id, SEL, NSRect, WKWebViewConfiguration*))originalWebViewInit)(self, cmd, frame, configuration);
}

// installWebViewKeepAwake swaps -[WKWebView initWithFrame:configuration:] so
// every web view the app creates starts with keepAwakeFeatures applied.
// Wails creates its web views internally, so this is the way in.
static bool installWebViewKeepAwake(void) {
    if (originalWebViewInit != NULL) return true;
    Method m = class_getInstanceMethod([WKWebView class], @selector(initWithFrame:configuration:));
    if (m == NULL) return false;
    originalWebViewInit = method_setImplementation(m, (IMP)webViewInitKeepAwake);
    return true;
}

static int lastWebViewInitFeatures(void) {
    return webViewInitFeatures;
}

static id appNapActivity = nil;

// disableAppNap keeps App Nap from slowing the app while every window is
// hidden. Idle system sleep is still allowed.
static void disableAppNap(void) {
    if (appNapActivity != nil) return;
    appNapActivity = [[[NSProcessInfo processInfo]
        beginActivityWithOptions:NSActivityUserInitiatedAllowingIdleSystemSleep
                          reason:@"steamchat keeps Steam chat connected while hidden"] retain];
}

static WKWebView* findWebView(NSView* view) {
    if (view == nil) return nil;
    if ([view isKindOfClass:[WKWebView class]]) return (WKWebView*)view;
    for (NSView* subview in [view subviews]) {
        WKWebView* found = findWebView(subview);
        if (found != nil) return found;
    }
    return nil;
}

// setInactiveSchedulingPolicyNone sets the public macOS 14+ policy on the
// window's web view.
static bool setInactiveSchedulingPolicyNone(void* handle) {
    NSWindow* window = (NSWindow*)handle;
    if (window == nil) return false;
    __block bool applied = false;
    void (^work)(void) = ^{
        WKWebView* webView = findWebView([window contentView]);
        if (webView == nil) return;
        if (@available(macOS 14.0, *)) {
            webView.configuration.preferences.inactiveSchedulingPolicy = WKInactiveSchedulingPolicyNone;
            applied = true;
        }
    };
    if ([NSThread isMainThread]) {
        work();
    } else {
        dispatch_sync(dispatch_get_main_queue(), work);
    }
    return applied;
}
*/
import "C"

import (
	"log"
	"unsafe"
)

// keepAwakeFlagsAll is every bit keepAwakeFeatures can set.
const keepAwakeFlagsAll = 0x1f

// installWebViewKeepAwakeHook must run before any window is created.
func installWebViewKeepAwakeHook() {
	if !bool(C.installWebViewKeepAwake()) {
		log.Printf("steamchat: web view keep-awake hook unavailable")
	}
}

// keepHiddenPageScheduled reports the creation-time keep-awake flags, sets
// the public inactive scheduling policy, and turns App Nap off.
func keepHiddenPageScheduled(nativeWindow unsafe.Pointer) {
	C.disableAppNap()
	flags := int(C.lastWebViewInitFeatures())
	policy := bool(C.setInactiveSchedulingPolicyNone(nativeWindow))
	switch {
	case flags == keepAwakeFlagsAll:
		log.Printf("steamchat: hidden page kept awake (WebKit flags set at creation, policy none=%v, App Nap off)", policy)
	case flags < 0:
		log.Printf("steamchat: keep-awake hook did not run; a hidden chat page may be suspended")
	default:
		log.Printf("steamchat: keep-awake flags partly applied (%#x of %#x); a hidden chat page may be suspended", flags, keepAwakeFlagsAll)
	}
}
