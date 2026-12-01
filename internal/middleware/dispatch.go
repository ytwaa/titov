package middleware

import "net/http"

type discardResponse struct {
	header http.Header
}

func (d *discardResponse) Header() http.Header {
	if d.header == nil {
		d.header = make(http.Header)
	}
	return d.header
}

func (d *discardResponse) Write(b []byte) (int, error) {
	return len(b), nil
}

func (d *discardResponse) WriteHeader(int) {}

func Dispatch(mux *http.ServeMux, notFound http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler, pattern := mux.Handler(r)
		if pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}
		probe := &statusWriter{ResponseWriter: &discardResponse{}, status: http.StatusOK}
		handler.ServeHTTP(probe, r)
		if probe.status == http.StatusMethodNotAllowed {
			handler.ServeHTTP(w, r)
			return
		}
		notFound.ServeHTTP(w, r)
	})
}
