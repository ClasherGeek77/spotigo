// reopenguard: the Dock-click fix for the Chrome clone inside Spotigo.app (macOS only).
//
// Why it exists: when the Dock icon of a running app is clicked, macOS sends it a "reopen" event and Chrome's
// AppController answers in -applicationShouldHandleReopen:hasVisibleWindows:. Chrome only counts visible *tabbed*
// windows as real windows, so with only the standalone app window open it opens a New Tab window next to it.
// Chrome 128 has no setting for this, so this library replaces that one handler: it restores and focuses the
// existing window and never creates one.
//
// How it is loaded: the Go launcher starts Chrome with DYLD_INSERT_LIBRARIES pointing at this library (the clone is
// ad-hoc signed without the hardened runtime, so macOS honours it). It only acts in the browser process, removes the
// variable so Chrome's helper processes do not inherit it, and leaves the Chrome binaries on disk untouched.
//
// Build: scripts/build-app.sh (clang -dynamiclib). Nothing here is used on Linux or Windows.

#import <Cocoa/Cocoa.h>
#import <objc/runtime.h>
#include <stdlib.h>

static NSString *const kChromeAppDelegateClass = @"AppController";
static const NSTimeInterval kInstallRetryDelay = 0.25;
static const int kInstallRetryLimit = 400;

// isBrowserProcess is false for Chrome's renderer, GPU and utility helpers, which all carry --type=.
static BOOL isBrowserProcess(void) {
  for (NSString *argument in [[NSProcessInfo processInfo] arguments]) {
    if ([argument hasPrefix:@"--type="]) {
      return NO;
    }
  }
  return YES;
}

// handleReopen replaces Chrome's handler. Returning NO tells AppKit that the event was handled.
static BOOL handleReopen(id self, SEL command, NSApplication *application, BOOL hasVisibleWindows) {
  NSWindow *windowToShow = nil;
  for (NSWindow *window in [application windows]) {
    if ([window isMiniaturized]) {
      [window deminiaturize:nil];
    }
    if (windowToShow == nil && [window canBecomeMainWindow]) {
      windowToShow = window;
    }
  }
  [application activateIgnoringOtherApps:YES];
  [windowToShow makeKeyAndOrderFront:nil];
  return NO;
}

// installReopenGuard swaps the handler once Chrome has loaded its AppController class. It returns whether it did.
static BOOL installReopenGuard(void) {
  Class delegateClass = NSClassFromString(kChromeAppDelegateClass);
  if (delegateClass == Nil) {
    return NO;
  }
  SEL reopen = @selector(applicationShouldHandleReopen:hasVisibleWindows:);
  Method method = class_getInstanceMethod(delegateClass, reopen);
  if (method == NULL) {
    return NO;
  }
  method_setImplementation(method, (IMP)handleReopen);
  return YES;
}

// installWhenReady retries on the main queue, because Chrome's framework is loaded after this library.
static void installWhenReady(int attemptsLeft) {
  if (installReopenGuard()) {
    return;
  }
  if (attemptsLeft <= 0) {
    return;
  }
  dispatch_after(dispatch_time(DISPATCH_TIME_NOW, (int64_t)(kInstallRetryDelay * NSEC_PER_SEC)),
                 dispatch_get_main_queue(), ^{
                   installWhenReady(attemptsLeft - 1);
                 });
}

__attribute__((constructor)) static void spotigoReopenGuardInit(void) {
  if (!isBrowserProcess()) {
    return;
  }
  unsetenv("DYLD_INSERT_LIBRARIES");
  dispatch_async(dispatch_get_main_queue(), ^{
    installWhenReady(kInstallRetryLimit);
  });
}
