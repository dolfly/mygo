//go:build !js

package mygo

// TO tests (DO-792): pin the mechanism the folio desktop shell relies on —
// when an app registers its own handler for the frontend scheme
// (protocol.Handle), that handler wins over the built-in frontend serving
// (schemeHandler), and appSchemes() still lists the scheme exactly once.
// The fork's main mirrors upstream, so this guards folio's design against an
// upstream sync silently changing the precedence or the dedup.

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/egoist/mygo/internal/schemeserve"
	"github.com/egoist/mygo/protocol"
)

type fakeSchemeResponse struct {
	header map[string][]string
	status int
	body   strings.Builder
}

func (w *fakeSchemeResponse) Header() map[string][]string {
	if w.header == nil {
		w.header = map[string][]string{}
	}
	return w.header
}

func (w *fakeSchemeResponse) WriteHeader(status int) { w.status = status }

func (w *fakeSchemeResponse) Write(p []byte) (int, error) {
	return w.body.Write(p)
}

func (w *fakeSchemeResponse) Flush() {}

func invokeSchemeHandler(t *testing.T, scheme, rawurl string) *fakeSchemeResponse {
	t.Helper()
	h := schemeHandler(scheme)
	if h == nil {
		t.Fatalf("schemeHandler(%q) = nil", scheme)
	}
	w := &fakeSchemeResponse{}
	h(w, &schemeserve.Request{
		Context: context.Background(),
		Method:  http.MethodGet,
		URL:     rawurl,
	})
	return w
}

func TestFrontendSchemeAppHandlerPrecedence(t *testing.T) {
	prevScheme := frontendScheme
	prevFS := FrontendFS()
	t.Cleanup(func() { frontendScheme = prevScheme; SetFrontend(prevFS) })

	// A unique scheme no other test registers: protocol.Handle has no
	// unregister, and the registration must not leak into other tests'
	// expectations.
	SetFrontendScheme("toapp")
	SetFrontend(fstest.MapFS{
		"index.html":    {Data: []byte("spa-index")},
		"assets/app.js": {Data: []byte("console.log(1)")},
	})

	// Without an app handler, the frontend scheme serves SetFrontend's files.
	if w := invokeSchemeHandler(t, "toapp", "toapp://localhost/"); w.body.String() != "spa-index" {
		t.Fatalf("frontend fallback: body = %q, want spa-index", w.body.String())
	}

	// The app's own handler for the frontend scheme wins over the built-in
	// frontend serving (protocol.go's schemeHandler looks the app up first).
	if err := protocol.Handle("toapp", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "app-handled:"+r.URL.Path)
	})); err != nil {
		t.Fatalf("protocol.Handle: %v", err)
	}
	if w := invokeSchemeHandler(t, "toapp", "toapp://localhost/"); w.body.String() != "app-handled:/" {
		t.Fatalf("app handler precedence: body = %q, want app-handled:/", w.body.String())
	}
	if w := invokeSchemeHandler(t, "toapp", "toapp://localhost/api/books"); w.body.String() != "app-handled:/api/books" {
		t.Fatalf("app handler subpath: body = %q, want app-handled:/api/books", w.body.String())
	}

	// appSchemes() lists the frontend scheme exactly once even when the app
	// handles it: windows must not register the scheme twice.
	n := 0
	for _, s := range appSchemes() {
		if s == "toapp" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("appSchemes() lists toapp x%d, want x1: %v", n, appSchemes())
	}
}
