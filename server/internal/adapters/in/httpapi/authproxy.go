package httpapi

import (
	"net/http"
	"net/http/httputil"
	"net/url"
)

// FirebaseAuthProxy serves Firebase Auth's helper pages (/__/auth/handler,
// /__/auth/iframe, /__/firebase/init.json) from our own origin by proxying
// them to <project>.firebaseapp.com. With authDomain set to our host the
// sign-in flow stays first-party, so browsers that partition third-party
// storage (Safari, Chrome on mobile) don't lose the sign-in state.
// See: firebase.google.com/docs/auth/web/redirect-best-practices (option 3).
func FirebaseAuthProxy(firebaseHost string) http.Handler {
	target := &url.URL{Scheme: "https", Host: firebaseHost}
	return &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			r.Out.Host = firebaseHost
			r.Out.Header.Del("Cookie") // our cookies are none of Firebase's business
		},
	}
}
