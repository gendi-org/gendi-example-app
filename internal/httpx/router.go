package httpx

import "net/http"

func NewRouter(controllers []Controller) (http.Handler, error) {
	mux := http.NewServeMux()
	for _, c := range controllers {
		if err := c.Register(mux); err != nil {
			return nil, err
		}
	}
	return mux, nil
}
