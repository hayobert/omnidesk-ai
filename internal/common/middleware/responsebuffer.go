package middleware

import (
	"bytes"
	"net/http"

	"github.com/gin-gonic/gin"
)

// responseBufferLimit bounds how much of a response is held back so the
// transaction can be committed before headers are flushed. Larger bodies
// (typically attachment downloads) are streamed through instead.
const responseBufferLimit = 256 << 10

// bufferedResponseWriter keeps a response in memory until release is called.
//
// It lets the tenant middleware commit (or replace with a 500) before the
// client sees a 2xx. Once the body exceeds the configured limit the writer
// switches to pass-through mode; a later commit failure can no longer change
// that response, but memory usage stays bounded.
type bufferedResponseWriter struct {
	gin.ResponseWriter
	buf    bytes.Buffer
	status int
	wrote  bool
	stream bool
}

func newBufferedResponseWriter(w gin.ResponseWriter) *bufferedResponseWriter {
	return &bufferedResponseWriter{ResponseWriter: w}
}

// WriteHeader records the status instead of flushing it to the client.
func (w *bufferedResponseWriter) WriteHeader(code int) {
	if w.stream {
		w.ResponseWriter.WriteHeader(code)
		return
	}
	w.status = code
	w.wrote = true
}

// Write buffers the body, switching to pass-through when it grows too large.
func (w *bufferedResponseWriter) Write(p []byte) (int, error) {
	if !w.wrote {
		w.status = http.StatusOK
		w.wrote = true
	}
	if w.stream {
		return w.ResponseWriter.Write(p)
	}
	n, _ := w.buf.Write(p)
	if w.buf.Len() > responseBufferLimit {
		w.flushBuffered()
		w.stream = true
	}
	return n, nil
}

// WriteString buffers a string body.
func (w *bufferedResponseWriter) WriteString(s string) (int, error) {
	return w.Write([]byte(s))
}

// Status returns the buffered status when one has been set.
func (w *bufferedResponseWriter) Status() int {
	if w.status != 0 {
		return w.status
	}
	return w.ResponseWriter.Status()
}

// Written reports whether a status or body has been recorded.
func (w *bufferedResponseWriter) Written() bool {
	return w.wrote || w.ResponseWriter.Written()
}

// Size returns the buffered body size, or the underlying size in stream mode.
func (w *bufferedResponseWriter) Size() int {
	if w.stream {
		return w.ResponseWriter.Size()
	}
	return w.buf.Len()
}

// WriteHeaderNow flushes the buffered status and body to the real writer.
func (w *bufferedResponseWriter) WriteHeaderNow() {
	if w.stream {
		w.ResponseWriter.WriteHeaderNow()
		return
	}
	w.flushBuffered()
	w.ResponseWriter.WriteHeaderNow()
}

// Flush forces the buffered response out before flushing the real writer.
func (w *bufferedResponseWriter) Flush() {
	if !w.stream {
		w.flushBuffered()
		w.stream = true
	}
	w.ResponseWriter.Flush()
}

// reset discards the buffered response so a failure can be written instead.
// Once streaming has started the response can no longer be replaced.
func (w *bufferedResponseWriter) reset() {
	if w.stream {
		return
	}
	w.buf.Reset()
	w.status = 0
	w.wrote = false
}

// release sends the buffered response to the real writer.
func (w *bufferedResponseWriter) release() {
	if w.stream {
		return
	}
	w.flushBuffered()
	w.ResponseWriter.WriteHeaderNow()
}

func (w *bufferedResponseWriter) flushBuffered() {
	if w.status != 0 {
		w.ResponseWriter.WriteHeader(w.status)
	}
	if w.buf.Len() > 0 {
		_, _ = w.ResponseWriter.Write(w.buf.Bytes())
		w.buf.Reset()
	}
}
