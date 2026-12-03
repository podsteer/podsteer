package wails

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"
)

func TestSetWindowZoomRejectsFactorsTheShortcutsCannotReach(t *testing.T) {
	t.Parallel()

	api := newTestSystemAPI(t)
	for _, factor := range []float64{0, -1, math.NaN(), math.Inf(1), 0.01, 100} {
		err := api.SetWindowZoom(factor)
		if err == nil {
			t.Fatalf("SetWindowZoom(%v) error = nil, want a refusal", factor)
		}
		if !strings.Contains(err.Error(), "outside") {
			t.Fatalf("SetWindowZoom(%v) error = %q, want a range refusal", factor, err)
		}
	}
}

func TestSetWindowZoomWithoutAWindowReportsIt(t *testing.T) {
	t.Parallel()

	// The frontend applies the stored level as it boots. Before the window
	// exists that has to be an error the caller can see, not a panic.
	api := newTestSystemAPI(t)
	err := api.SetWindowZoom(1)
	if err == nil {
		t.Fatal("SetWindowZoom(1) error = nil, want one when no window is open")
	}
	if strings.Contains(err.Error(), "outside") {
		t.Fatalf("SetWindowZoom(1) error = %q, want the missing window rather than a range refusal", err)
	}
}

func TestSetWindowZoomScalesTrafficLightsAfterTheWebviewAcceptsIt(t *testing.T) {
	t.Parallel()

	api := newTestSystemAPI(t)
	// No window is open in a test. Stand in for the webview so the call can
	// succeed and the scaler — the part under test — can be observed.
	api.app.webviewZoom = func(float64) error { return nil }
	var got []float64
	api.app.SetTrafficLightScaler(func(factor float64) { got = append(got, factor) })

	if err := api.SetWindowZoom(1); err != nil {
		t.Fatalf("SetWindowZoom(1) error = %v", err)
	}
	if err := api.SetWindowZoom(0.58); err != nil {
		t.Fatalf("SetWindowZoom(0.58) error = %v", err)
	}

	if want := []float64{1, 0.58}; !slices.Equal(got, want) {
		t.Fatalf("traffic-light zoom = %v, want %v", got, want)
	}
}

func TestSetWindowZoomDoesNotScaleTrafficLightsWhenTheWebviewRefuses(t *testing.T) {
	t.Parallel()

	api := newTestSystemAPI(t)
	api.app.webviewZoom = func(float64) error { return errors.New("webview refused") }
	var got []float64
	api.app.SetTrafficLightScaler(func(factor float64) { got = append(got, factor) })

	if err := api.SetWindowZoom(1); err == nil {
		t.Fatal("SetWindowZoom(1) error = nil, want the webview's refusal")
	}
	if len(got) != 0 {
		t.Fatalf("traffic-light zoom = %v, want no call when the webview did not zoom", got)
	}
}

func TestSetWindowZoomDoesNotScaleTrafficLightsForARefusedFactor(t *testing.T) {
	t.Parallel()

	api := newTestSystemAPI(t)
	calledZoom := false
	api.app.webviewZoom = func(float64) error {
		calledZoom = true
		return nil
	}
	var got []float64
	api.app.SetTrafficLightScaler(func(factor float64) { got = append(got, factor) })

	if err := api.SetWindowZoom(100); err == nil {
		t.Fatal("SetWindowZoom(100) error = nil, want a range refusal")
	}
	if calledZoom {
		t.Fatal("webview zoom was called for a factor the shortcuts cannot reach")
	}
	if len(got) != 0 {
		t.Fatalf("traffic-light zoom = %v, want no call for a refused factor", got)
	}
}

func TestSetWindowZoomWithoutAScalerDoesNothingExtra(t *testing.T) {
	t.Parallel()

	// Every platform but macOS installs nothing. The call must still succeed
	// once the webview has zoomed, because the frontend makes it on every boot.
	api := newTestSystemAPI(t)
	api.app.webviewZoom = func(float64) error { return nil }
	if err := api.SetWindowZoom(1); err != nil {
		t.Fatalf("SetWindowZoom(1) error = %v, want none when no scaler is installed", err)
	}
}

func TestSetWindowZoomAcceptsTheEndsOfTheRange(t *testing.T) {
	t.Parallel()

	api := newTestSystemAPI(t)
	// No window, so each fails for that reason — and not because the factor
	// was outside the range the shortcuts can reach.
	for _, factor := range []float64{windowZoomMin, 1, windowZoomMax} {
		err := api.SetWindowZoom(factor)
		if err == nil {
			t.Fatalf("SetWindowZoom(%v) error = nil, want the missing window", factor)
		}
		if strings.Contains(err.Error(), "outside") {
			t.Fatalf("SetWindowZoom(%v) error = %q, want the missing window rather than a range refusal", factor, err)
		}
	}
}
