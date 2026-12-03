//go:build darwin

// Package macwindow adjusts native macOS window chrome that Wails has no
// public API for.
//
// It reaches past Wails into AppKit directly via NSWindow.standardWindowButton,
// which is public AppKit API, not a private one. Wails itself has no
// equivalent: see https://github.com/wailsapp/wails/issues/4227, open at the
// time this was written, where a maintainer confirms there is currently no
// supported way to reposition the traffic lights.
//
// Two adjustments share one captured baseline. NudgeTrafficLights lifts the
// buttons so they sit in this app's tab bar at 100% zoom. SetTrafficLightZoom
// scales that lifted frame with the webview's page zoom, which otherwise
// leaves the buttons at their full size while the tab bar around them shrinks.
package macwindow

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>
#import <math.h>

// Each button's natural, AppKit-assigned frame, captured once on first touch
// and never overwritten again.
//
// This is what makes every later reapplication idempotent. Without it,
// re-applying "add the nudge to whatever the frame says right now" — or,
// worse, scaling whatever the frame says right now — compounds: N
// reapplications drift the button N times further than intended, which is
// exactly what pushed every button off the top of the window the first time
// the nudge was written. Anchoring every application to the one original
// frame instead means any number of reapplications all land on the same spot.
typedef struct {
    BOOL captured;
    CGFloat x;
    CGFloat y;
    CGFloat width;
    CGFloat height;
    NSRect bounds;
} TrafficLightBase;

static TrafficLightBase gClose;
static TrafficLightBase gMiniaturize;
static TrafficLightBase gZoomButton;

// gDeltaY is the zoom-1 lift. gZoomFactor scales the lifted frame. Both are
// applied from the captured baseline, never from the frame a previous call
// left behind. gNudged stays false until that baseline can be captured, so a
// zoom that arrives first is remembered rather than captured off a frame we
// have already rewritten.
static CGFloat gDeltaY = 0;
static CGFloat gZoomFactor = 1;
static BOOL gNudged = NO;
static NSInteger gApplyGeneration = 0;

// scaleRectAboutTopLeft scales a zoom-1 rect about the top-left of a space.
//
// `space` is that space's bounds. `flipped` is the space's isFlipped: a
// flipped view has its origin at the top, so the inset from the top is
// `y - spaceY` rather than the distance from `spaceY + spaceH`. At zoom 1
// the result is the input rect, for either orientation. The Go test covers
// this; applyButton is what converts between the button and the content view.
static void scaleRectAboutTopLeft(CGFloat x, CGFloat y, CGFloat w, CGFloat h,
                                   CGFloat spaceX, CGFloat spaceY, CGFloat spaceW, CGFloat spaceH,
                                   CGFloat zoom, int flipped,
                                   CGFloat *outX, CGFloat *outY, CGFloat *outW, CGFloat *outH) {
    CGFloat newW = w * zoom;
    CGFloat newH = h * zoom;
    CGFloat newX = spaceX + (x - spaceX) * zoom;
    CGFloat newY;
    if (flipped) {
        CGFloat topInset = y - spaceY;
        newY = spaceY + topInset * zoom;
    } else {
        CGFloat topInset = (spaceY + spaceH) - (y + h);
        newY = (spaceY + spaceH) - topInset * zoom - newH;
    }
    *outX = newX;
    *outY = newY;
    *outW = newW;
    *outH = newH;
}

// captureButton records the button's current frame the first time it is
// seen. A later call leaves the record alone, even if AppKit or this file
// has since moved the button — that later frame is a result, not a baseline.
static void captureButton(NSButton *button, NSView *content, TrafficLightBase *base) {
    if (button == nil || base->captured || content == nil || button.superview == nil) {
        return;
    }
    NSRect frame = button.frame;
    if (frame.size.width < 1 || frame.size.height < 1 || content.bounds.size.height < 1) {
        return;
    }
    base->x = frame.origin.x;
    base->y = frame.origin.y;
    base->width = frame.size.width;
    base->height = frame.size.height;
    base->bounds = button.bounds;
    base->captured = YES;
}

// applyButton moves one button to its nudged frame, scaled by the current
// zoom about the top-left of the content view.
//
// The content view is the right space to scale in: full-size content means
// it reaches the top-left of the window, which is also where page zoom
// scales the webview from. The button's own superview is only the title-bar
// strip, so a Y stored there cannot follow a zoom. Keeping the button's
// original bounds while shrinking its frame is what scales the glyph, not
// just the hit target — the drawing coordinate system stays the size AppKit
// laid out, and the view maps it into the smaller frame.
static void applyButton(NSButton *button, NSView *content, TrafficLightBase *base) {
    if (button == nil || content == nil) {
        return;
    }
    captureButton(button, content, base);
    if (!base->captured || button.superview == nil) {
        return;
    }

    CGFloat zoom = gZoomFactor;
    if (fabs(zoom - 1.0) <= 0.000001) {
        button.frame = NSMakeRect(base->x, base->y + gDeltaY, base->width, base->height);
        button.bounds = base->bounds;
        return;
    }

    NSRect designed = NSMakeRect(base->x, base->y + gDeltaY, base->width, base->height);
    NSRect inContent = [button.superview convertRect:designed toView:content];
    NSRect space = content.bounds;
    CGFloat sx, sy, sw, sh;
    scaleRectAboutTopLeft(inContent.origin.x, inContent.origin.y,
                          inContent.size.width, inContent.size.height,
                          space.origin.x, space.origin.y, space.size.width, space.size.height,
                          zoom, content.isFlipped ? 1 : 0,
                          &sx, &sy, &sw, &sh);
    button.frame = [content convertRect:NSMakeRect(sx, sy, sw, sh) toView:button.superview];
    button.bounds = base->bounds;
}

static void applyCurrent(NSWindow *window) {
    if (window == nil || !gNudged) {
        return;
    }
    NSView *content = window.contentView;
    applyButton([window standardWindowButton:NSWindowCloseButton], content, &gClose);
    applyButton([window standardWindowButton:NSWindowMiniaturizeButton], content, &gMiniaturize);
    applyButton([window standardWindowButton:NSWindowZoomButton], content, &gZoomButton);
}

// `assign`, not `weak`: cgo compiles Objective-C without ARC by default, and
// `weak` needs it. `assign` is the correct MRC-mode default here regardless
// — this observer and the window it points at both live for the app's
// entire lifetime, so there is no dangling-pointer window to worry about.
@interface PodSteerTrafficLightObserver : NSObject
@property (nonatomic, assign) NSWindow *window;
@end

@implementation PodSteerTrafficLightObserver
- (void)reapply:(NSNotification *)notification {
    NSWindow *window = self.window;
    if (window != nil) {
        applyCurrent(window);
    }
}
@end

static PodSteerTrafficLightObserver *gObserver = nil;

static NSWindow *trafficLightWindow(void) {
    for (NSWindow *candidate in [[NSApplication sharedApplication] windows]) {
        if ([candidate standardWindowButton:NSWindowCloseButton] != nil) {
            return candidate;
        }
    }
    return nil;
}

// scheduleReapply covers the layout passes that reset button frames after
// this file writes them. A newer nudge or zoom bumps the generation, and the
// blocks still waiting from the previous one do nothing — they would
// otherwise put the old zoom back.
static void scheduleReapply(NSWindow *window) {
    gApplyGeneration += 1;
    NSInteger generation = gApplyGeneration;
    for (NSInteger i = 1; i <= 6; i++) {
        int64_t delayNs = (int64_t)(i * 0.15 * (double)NSEC_PER_SEC);
        dispatch_after(dispatch_time(DISPATCH_TIME_NOW, delayNs), dispatch_get_main_queue(), ^{
            if (generation != gApplyGeneration || window == nil) {
                return;
            }
            applyCurrent(window);
        });
    }
}

static void installObserver(NSWindow *window) {
    if (gObserver == nil) {
        gObserver = [PodSteerTrafficLightObserver new];
    }
    gObserver.window = window;
    [[NSNotificationCenter defaultCenter] removeObserver:gObserver
                                                    name:NSWindowDidResizeNotification
                                                  object:window];
    [[NSNotificationCenter defaultCenter] addObserver:gObserver
                                             selector:@selector(reapply:)
                                                 name:NSWindowDidResizeNotification
                                               object:window];
}

// nudgeTrafficLights shifts the close/miniaturize/zoom buttons of the app's
// (single) window by deltaY points, relative to wherever AppKit originally
// put them, and keeps them there. The current zoom, which may have been set
// before the buttons existed, is applied in the same pass.
//
// Dispatched onto the main queue because AppKit views may only be touched
// from the main thread, and this can be called from a Go goroutine that is
// not it.
static void nudgeTrafficLights(CGFloat deltaY) {
    dispatch_async(dispatch_get_main_queue(), ^{
        NSWindow *window = trafficLightWindow();
        if (window == nil) {
            return;
        }
        gDeltaY = deltaY;
        gNudged = YES;
        applyCurrent(window);
        installObserver(window);

        // A short burst of retries covers the layout pass (or passes) that
        // run just after startup and would otherwise undo the change above.
        // Safe to repeat: applyCurrent always targets the same captured
        // baseline, so this converges rather than compounds.
        scheduleReapply(window);
    });
}

// setTrafficLightZoom remembers the page-zoom factor and, once the baseline
// frame has been captured, scales the buttons to it. Before that capture it
// only remembers: writing a frame first would make the capture store the
// scaled one and every later zoom would drift.
static void setTrafficLightZoom(CGFloat zoom) {
    dispatch_async(dispatch_get_main_queue(), ^{
        if (!(zoom > 0.0) || isnan(zoom) || isinf(zoom)) {
            return;
        }
        gZoomFactor = zoom;
        if (!gNudged) {
            return;
        }
        NSWindow *window = trafficLightWindow();
        if (window == nil) {
            return;
        }
        applyCurrent(window);
        scheduleReapply(window);
    });
}
*/
import "C"

// NudgeTrafficLights shifts the traffic lights vertically by deltaY points,
// relative to wherever AppKit originally placed them, and keeps them there
// for the life of the window.
//
// AppKit centres them assuming a standard ~28pt title bar; this app draws
// its own, taller tab bar in its place, so left alone the lights read as
// sitting low within it. Positive moves them up the window (towards the top
// edge); negative moves them down — AppKit's view coordinate space is
// bottom-up, the reverse of CSS.
//
// Every reapplication (the retry burst right after startup, and every
// later resize) targets the same captured original position, so calling
// this — or letting it re-fire on its own — any number of times always
// converges on the same final spot rather than drifting further each time.
// Safe to call as soon as the window exists, which for Wails means from
// OnStartup — the buttons are created together with the window, before it
// is first shown.
//
// A page zoom that arrived before this capture is applied as part of it.
// The zoom scales this nudged frame; it does not replace the nudge.
func NudgeTrafficLights(deltaY float64) {
	C.nudgeTrafficLights(C.CGFloat(deltaY))
}

// SetTrafficLightZoom scales the traffic lights with the window's page zoom
// so they stay in the padding the tab bar reserves for them.
//
// Page zoom scales the web content from the top-left of the webview and does
// not touch AppKit's buttons, so a zoomed-out tab bar ends up shorter and
// narrower than the buttons and they sit on the sidebar. The rect that is
// scaled is the nudged zoom-1 frame, measured from that same top-left. At
// factor 1 the buttons are put back on that nudged frame, so the vertical
// nudge stays the whole of the 100% alignment.
//
// A call that lands before NudgeTrafficLights has captured the original
// frames stores the factor and lets that capture apply it. Capturing after a
// scaled frame had been written would lock the baseline to the wrong size.
// Safe to call from any goroutine; the AppKit work runs on the main queue.
// A non-positive factor is ignored.
func SetTrafficLightZoom(factor float64) {
	C.setTrafficLightZoom(C.CGFloat(factor))
}

// scaleRectAboutTopLeft is the zoom geometry applyButton uses once a rect is
// in content-view coordinates. It exists so the test can check the identity
// at 100% and the top-left scaling without an NSWindow.
func scaleRectAboutTopLeft(x, y, w, h, spaceX, spaceY, spaceW, spaceH, zoom float64, flipped bool) (float64, float64, float64, float64) {
	var outX, outY, outW, outH C.CGFloat
	flippedInt := C.int(0)
	if flipped {
		flippedInt = 1
	}
	C.scaleRectAboutTopLeft(
		C.CGFloat(x), C.CGFloat(y), C.CGFloat(w), C.CGFloat(h),
		C.CGFloat(spaceX), C.CGFloat(spaceY), C.CGFloat(spaceW), C.CGFloat(spaceH),
		C.CGFloat(zoom), flippedInt,
		&outX, &outY, &outW, &outH,
	)
	return float64(outX), float64(outY), float64(outW), float64(outH)
}
