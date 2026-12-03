//go:build !darwin

// Package macwindow adjusts native macOS window chrome that Wails has no
// public API for. See macwindow_darwin.go for what it actually does; this
// file is the no-op every other platform gets, so callers never need a
// runtime.GOOS check of their own.
package macwindow

// NudgeTrafficLights does nothing outside macOS — there are no traffic
// lights to nudge.
func NudgeTrafficLights(_ float64) {}

// SetTrafficLightZoom does nothing outside macOS — there are no traffic
// lights to keep aligned with the page zoom.
func SetTrafficLightZoom(_ float64) {}

// SetKeepRunningWhenHidden does nothing outside macOS, where neither App Nap
// nor WebKit's hidden-page suspension exists.
func SetKeepRunningWhenHidden(_ bool) {}
