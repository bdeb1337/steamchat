//go:build darwin && !purego

package platform

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework WebKit

#include <dispatch/dispatch.h>
#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>

extern void websiteDataCleared(void);

// clearAllWebsiteData removes every kind of website data (cookies, local and
// session storage, IndexedDB, caches, service workers) from the default data
// store, which every web view in the app uses. websiteDataCleared runs when
// WebKit is done.
static void clearAllWebsiteData(void) {
    dispatch_async(dispatch_get_main_queue(), ^{
        WKWebsiteDataStore* store = [WKWebsiteDataStore defaultDataStore];
        [store removeDataOfTypes:[WKWebsiteDataStore allWebsiteDataTypes]
                   modifiedSince:[NSDate distantPast]
               completionHandler:^{ websiteDataCleared(); }];
    });
}
*/
import "C"

import (
	"errors"
	"sync"
	"time"
)

var (
	websiteDataMu   sync.Mutex
	websiteDataDone chan struct{}
)

//export websiteDataCleared
func websiteDataCleared() {
	if websiteDataDone != nil {
		close(websiteDataDone)
	}
}

const CanClearWebsiteData = true

// ClearWebsiteData wipes all web view data, which signs Steam out. It must not
// be called on the main thread: it waits for WebKit's main-thread completion.
func ClearWebsiteData() error {
	websiteDataMu.Lock()
	defer websiteDataMu.Unlock()
	done := make(chan struct{})
	websiteDataDone = done
	C.clearAllWebsiteData()
	select {
	case <-done:
		return nil
	case <-time.After(15 * time.Second):
		return errors.New("WebKit did not finish clearing data within 15 s")
	}
}
