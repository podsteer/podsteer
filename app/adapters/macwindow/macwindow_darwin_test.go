//go:build darwin

package macwindow

import "testing"

func TestScaleRectAboutTopLeftIsIdentityAtZoom1(t *testing.T) {
	t.Parallel()

	// A button near the top of an 800pt-tall content view: 14 by 16, with
	// its top 24pt below the top edge. Bottom-up, so y = 800 - 24 - 16.
	const (
		x, y, w, h     = 12.0, 760.0, 14.0, 16.0
		spaceW, spaceH = 1000.0, 800.0
	)
	gotX, gotY, gotW, gotH := scaleRectAboutTopLeft(x, y, w, h, 0, 0, spaceW, spaceH, 1, false)
	if gotX != x || gotY != y || gotW != w || gotH != h {
		t.Fatalf("zoom 1 = (%v,%v,%v,%v), want the designed rect", gotX, gotY, gotW, gotH)
	}

	// The same inset in a flipped space, where y is already the top inset.
	gotX, gotY, gotW, gotH = scaleRectAboutTopLeft(12, 24, 14, 16, 0, 0, spaceW, spaceH, 1, true)
	if gotX != 12 || gotY != 24 || gotW != 14 || gotH != 16 {
		t.Fatalf("flipped zoom 1 = (%v,%v,%v,%v), want the designed rect", gotX, gotY, gotW, gotH)
	}
}

func TestScaleRectAboutTopLeftShrinksTowardTheTopLeft(t *testing.T) {
	t.Parallel()

	// Halving the zoom halves the distance from the top-left and the size.
	// The bottom-up y moves up: top inset 24 becomes 12, height 16 becomes
	// 8, so y = 800 - 12 - 8.
	gotX, gotY, gotW, gotH := scaleRectAboutTopLeft(12, 760, 14, 16, 0, 0, 1000, 800, 0.5, false)
	if gotX != 6 || gotY != 780 || gotW != 7 || gotH != 8 {
		t.Fatalf("zoom 0.5 = (%v,%v,%v,%v), want (6,780,7,8)", gotX, gotY, gotW, gotH)
	}

	gotX, gotY, gotW, gotH = scaleRectAboutTopLeft(12, 24, 14, 16, 0, 0, 1000, 800, 0.5, true)
	if gotX != 6 || gotY != 12 || gotW != 7 || gotH != 8 {
		t.Fatalf("flipped zoom 0.5 = (%v,%v,%v,%v), want (6,12,7,8)", gotX, gotY, gotW, gotH)
	}
}

func TestScaleRectAboutTopLeftGrowsAwayFromTheTopLeft(t *testing.T) {
	t.Parallel()

	// Doubling pushes the button down as the tab bar grows. Top inset 24
	// becomes 48, height 16 becomes 32, so y = 800 - 48 - 32.
	gotX, gotY, gotW, gotH := scaleRectAboutTopLeft(12, 760, 14, 16, 0, 0, 1000, 800, 2, false)
	if gotX != 24 || gotY != 720 || gotW != 28 || gotH != 32 {
		t.Fatalf("zoom 2 = (%v,%v,%v,%v), want (24,720,28,32)", gotX, gotY, gotW, gotH)
	}
}

func TestScaleRectAboutTopLeftUsesTheSpaceOrigin(t *testing.T) {
	t.Parallel()

	// A bounds origin that is not zero still scales the inset from the
	// space's own top-left, not from the global origin. Space top is
	// 10+800 = 810; the rect's top is 760+16 = 776; the inset is 34.
	gotX, gotY, gotW, gotH := scaleRectAboutTopLeft(22, 760, 14, 16, 10, 10, 1000, 800, 1, false)
	if gotX != 22 || gotY != 760 || gotW != 14 || gotH != 16 {
		t.Fatalf("zoom 1 with origin = (%v,%v,%v,%v), want the designed rect", gotX, gotY, gotW, gotH)
	}
	// Half inset is 17, half height is 8, y = 810 - 17 - 8 = 785.
	// Half left inset is (22-10)/2 = 6, x = 10+6 = 16.
	gotX, gotY, gotW, gotH = scaleRectAboutTopLeft(22, 760, 14, 16, 10, 10, 1000, 800, 0.5, false)
	if gotX != 16 || gotY != 785 || gotW != 7 || gotH != 8 {
		t.Fatalf("zoom 0.5 with origin = (%v,%v,%v,%v), want (16,785,7,8)", gotX, gotY, gotW, gotH)
	}
}
