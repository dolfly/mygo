//go:build !js

package mygo

import (
	"slices"
	"testing"
	"testing/fstest"
)

// The frontend scheme defaults to "mygo" and can be changed before windows
// are created; changing it also changes the scheme pages resolve against and
// the schemes the app reports as its own.
func TestSetFrontendScheme(t *testing.T) {
	prev := frontendScheme
	t.Cleanup(func() { frontendScheme = prev })

	if got, err := resolveURL("/"); err != nil || got != "mygo://localhost/" {
		t.Fatalf("default: resolveURL(/) = %q, %v; want mygo://localhost/", got, err)
	}
	if !isAppScheme("mygo") {
		t.Fatal("default: isAppScheme(mygo) = false")
	}

	SetFrontendScheme("folio")
	if got, err := resolveURL("/"); err != nil || got != "folio://localhost/" {
		t.Errorf("resolveURL(/) = %q, %v; want folio://localhost/", got, err)
	}
	if got, err := resolveURL("/settings?tab=1"); err != nil || got != "folio://localhost/settings?tab=1" {
		t.Errorf("resolveURL(/settings?tab=1) = %q, %v", got, err)
	}
	if !isAppScheme("folio") {
		t.Error("isAppScheme(folio) = false")
	}
	if schemes := appSchemes(); !slices.Contains(schemes, "folio") {
		t.Errorf("appSchemes() = %v, want folio", schemes)
	}

	// The scheme is lower-cased, as URL schemes are case-insensitive.
	SetFrontendScheme("FOLIO")
	if got, err := resolveURL("/"); err != nil || got != "folio://localhost/" {
		t.Errorf("lower-cased: resolveURL(/) = %q, %v", got, err)
	}
}

// FrontendFS exposes the files SetFrontend stored so an app can serve them
// itself (e.g. through protocol.FileServer when it handles the frontend
// scheme with protocol.Handle).
func TestFrontendFS(t *testing.T) {
	prev := FrontendFS()
	t.Cleanup(func() { SetFrontend(prev) })

	SetFrontend(fstest.MapFS{"index.html": {Data: []byte("app")}})
	if got := FrontendFS(); got == nil {
		t.Fatal("FrontendFS() = nil after SetFrontend")
	}

	SetFrontend(nil)
	if got := FrontendFS(); got != nil {
		t.Fatalf("FrontendFS() = %v after SetFrontend(nil), want nil", got)
	}
}
