package httpx

import "net/http"

type Controller interface {
	Register(mux *http.ServeMux) error
}
