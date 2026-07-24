package httpx

import "net/http"

// VersionHeaderDecorator stamps every response with the app version.
func VersionHeaderDecorator(inner http.Handler, version string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-App-Version", version)
		inner.ServeHTTP(w, r)
	})
}
