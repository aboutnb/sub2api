package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/requesttiming"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// RequestTiming records bounded metadata, without retaining request bodies or credentials.
func RequestTiming() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := strings.TrimRight(c.Request.URL.Path, "/")
		websocketUpgrade := c.Request.Method == http.MethodGet && strings.EqualFold(c.GetHeader("Upgrade"), "websocket") && (strings.HasSuffix(path, "/responses") || strings.HasSuffix(path, "/chat/completions"))
		geminiGeneration := strings.Contains(path, "/models/") && (strings.HasSuffix(path, ":generateContent") || strings.HasSuffix(path, ":streamGenerateContent"))
		if (!websocketUpgrade && c.Request.Method != http.MethodPost) || (!websocketUpgrade && !strings.HasSuffix(path, "/responses") && !strings.HasSuffix(path, "/responses/compact") && !strings.HasSuffix(path, "/chat/completions") && !strings.HasSuffix(path, "/messages") && !geminiGeneration) {
			c.Next()
			return
		}
		collector := requesttiming.New(time.Now(), c.Request.ContentLength)
		c.Request = c.Request.WithContext(requesttiming.With(c.Request.Context(), collector))
		c.Request.Body = collector.WrapBody(c.Request.Body)
		writer := &timingWriter{ResponseWriter: c.Writer, collector: collector}
		c.Writer = writer
		defer func() { collector.Finish(writer.Status(), c.Request.Context().Err() != nil) }()
		c.Next()
	}
}

type timingWriter struct {
	gin.ResponseWriter
	collector *requesttiming.Collector
}

func (w *timingWriter) Write(p []byte) (int, error) {
	start := time.Now()
	n, err := w.ResponseWriter.Write(p)
	w.collector.Written(start, n, err, false)
	return n, err
}

func (w *timingWriter) WriteString(s string) (int, error) {
	start := time.Now()
	n, err := w.ResponseWriter.WriteString(s)
	w.collector.Written(start, n, err, false)
	return n, err
}

func (w *timingWriter) Flush() { _ = w.FlushError() }
func (w *timingWriter) FlushError() error {
	start := time.Now()
	err := service.FlushGatewayResponse(w.ResponseWriter)
	w.collector.Written(start, 0, err, err == nil)
	return err
}
func (w *timingWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
