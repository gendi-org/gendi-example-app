package httpx

import (
	"net/http"

	"github.com/klauspost/compress/gzhttp"
	"github.com/klauspost/compress/gzip"
)

func GzipHttpHandlerDecorator(h http.Handler) (http.Handler, error) {
	gzWrapper, err := gzhttp.NewWrapper(gzhttp.CompressionLevel(gzip.DefaultCompression))
	if err != nil {
		return nil, err
	}

	return gzWrapper(h), nil
}
