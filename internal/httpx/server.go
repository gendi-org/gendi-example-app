package httpx

import "net/http"

func NewServer(listenAddr string, handler http.Handler) *http.Server {
	return &http.Server{Addr: listenAddr, Handler: handler}
}
