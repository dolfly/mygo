package mygo

import (
	"io/fs"
	"net/url"
	"os"
	"strings"
	"sync"
)

// The app's frontend is its web UI. Windows load it with URLs without a
// scheme, such as "/" or "/settings" (see WindowOptions.URL), which resolve
// against:
//
//   - the dev server at devUrl (mygo.config.ts) while `mygo dev` runs the app;
//   - otherwise <frontendScheme>://localhost/ (mygo://localhost/ by default),
//     which serves the frontendDist files that `mygo build` embeds into the
//     app (see SetFrontend).
//
// The frontend scheme serves the frontend unless the app handles it itself
// with protocol.Handle (package github.com/egoist/mygo/protocol). It defaults
// to "mygo" and is changed with SetFrontendScheme.
var frontendScheme = "mygo"

var frontend struct {
	sync.Mutex
	fsys fs.FS
}

// SetFrontend serves fsys as the app's frontend under the frontend scheme.
// Paths
// without a file extension that match no file serve index.html, for
// client-side routing.
//
// `mygo build` calls it with the frontendDist files it embeds into the app,
// so apps rarely need to. Call it to ship a frontend without the mygo CLI,
// e.g. from an embed.FS.
func SetFrontend(fsys fs.FS) {
	frontend.Lock()
	frontend.fsys = fsys
	frontend.Unlock()
}

// SetFrontendScheme sets the URL scheme the app's frontend is served under,
// and therefore the origin of its pages. It defaults to "mygo". Call it
// before creating windows, alongside SetFrontend. The scheme is lower-cased;
// it must be a valid scheme name (letters, digits, '+', '-', '.') or pages
// fail to load.
func SetFrontendScheme(scheme string) {
	frontendScheme = strings.ToLower(scheme)
}

// FrontendFS returns the frontend files set with SetFrontend, or nil when
// none were set — e.g. while `mygo dev` serves them from the dev server. An
// app that registers a handler for the frontend scheme (protocol.Handle) can
// serve the files itself with protocol.FileServer(FrontendFS()).
func FrontendFS() fs.FS {
	frontend.Lock()
	fsys := frontend.fsys
	frontend.Unlock()
	return fsys
}

// devURL returns the dev server `mygo dev` points the app at, or "".
func devURL() string {
	if !IsDev() {
		return ""
	}
	return os.Getenv("MYGO_DEV_URL")
}

// resolveURL resolves a URL without a scheme against the frontend.
func resolveURL(raw string) (string, error) {
	ref, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	if ref.Scheme != "" {
		return raw, nil
	}
	base := frontendScheme + "://localhost/"
	if d := devURL(); d != "" {
		base = d
	}
	b, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	return b.ResolveReference(ref).String(), nil
}

// isDevOrigin reports whether origin ("scheme://host") is the dev server's.
func isDevOrigin(origin string) bool {
	d := devURL()
	if d == "" {
		return false
	}
	u, err := url.Parse(d)
	return err == nil && strings.EqualFold(u.Scheme+"://"+u.Host, origin)
}
