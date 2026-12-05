package routes

import (
	"bytes"
	"net/http"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// Bound buffering; streams and oversized results retain their original delivery.
// A download failure must never turn a paid generation into an automatic retry.
type creativeImageWriter struct {
	http.ResponseWriter
	body        bytes.Buffer
	status      int
	passthrough bool
	committed   bool
}

func (w *creativeImageWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *creativeImageWriter) CloseNotify() <-chan bool {
	if notifier, ok := w.ResponseWriter.(interface{ CloseNotify() <-chan bool }); ok {
		return notifier.CloseNotify()
	}
	return make(chan bool)
}

func (w *creativeImageWriter) WriteHeader(code int) {
	if w.status != 0 {
		return
	}
	w.status = code
	w.Header().Set("Cache-Control", "no-store")
	if code < 200 || code >= 300 || !strings.Contains(w.Header().Get("Content-Type"), "application/json") {
		w.passthrough = true
		w.ResponseWriter.WriteHeader(code)
		w.committed = true
	}
}

func (w *creativeImageWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	if !w.passthrough && w.body.Len()+len(p) > 64<<20 {
		w.passThrough()
	}
	if w.passthrough {
		return w.ResponseWriter.Write(p)
	}
	return w.body.Write(p)
}

func (w *creativeImageWriter) Flush() {
	// JSON whitespace heartbeats must keep flowing without bypassing the final
	// image conversion. SSE and oversized responses use passthrough instead.
	if !w.passthrough && strings.Contains(w.Header().Get("Content-Type"), "application/json") {
		if len(bytes.TrimSpace(w.body.Bytes())) != 0 {
			return
		}
		w.commit()
		_, _ = w.ResponseWriter.Write(w.body.Bytes())
		w.body.Reset()
	} else {
		w.passThrough()
	}
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (w *creativeImageWriter) commit() {
	if w.committed {
		return
	}
	if w.status == 0 {
		w.status = http.StatusOK
	}
	w.Header().Del("Content-Length")
	w.Header().Del("ETag")
	w.ResponseWriter.WriteHeader(w.status)
	w.committed = true
}

func (w *creativeImageWriter) passThrough() {
	if !w.passthrough {
		w.passthrough = true
		w.commit()
		_, _ = w.ResponseWriter.Write(w.body.Bytes())
		w.body.Reset()
	}
}

func serveCreativeGateway(gateway http.Handler, writer http.ResponseWriter, req *http.Request) {
	path := req.URL.Path
	if !strings.HasPrefix(path, "/v1/images/") {
		gateway.ServeHTTP(writer, req)
		return
	}
	w := &creativeImageWriter{ResponseWriter: writer}
	gateway.ServeHTTP(w, req)
	if w.passthrough {
		return
	}
	body, err := service.InlineCreativeImages(req.Context(), w.body.Bytes())
	if err != nil {
		// Keep originals already recovered from a partially unavailable batch.
		// The converter retains source URLs for items it could not persist.
		writer.Header().Set("X-Image-Persistence", "source-only")
	}
	writer.Header().Del("Content-Length")
	writer.Header().Del("ETag")
	writer.Header().Set("Cache-Control", "no-store")
	w.commit()
	_, _ = writer.Write(body)
}
