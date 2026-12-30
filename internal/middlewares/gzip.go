package middlewares

import (
	"compress/gzip"
	"net/http"
	"strings"
	"sync"
)

// gzipMinSize is the smallest JSON response worth compressing. Smaller ones fit in a packet anyway.
const gzipMinSize = 1024

var gzipWriters = sync.Pool{New: func() any {
	gz, _ := gzip.NewWriterLevel(nil, gzip.DefaultCompression)
	return gz
}}

// GzipJSON compresses JSON responses for clients that accept gzip. Other responses, like the website files, which
// are compressed already, downloads and images, pass through untouched.
func GzipJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !acceptsGzip(r) {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Add("Vary", "Accept-Encoding")
		gw := &gzipJSONWriter{ResponseWriter: w}
		defer gw.close()
		next.ServeHTTP(gw, r)
	})
}

func acceptsGzip(r *http.Request) bool {
	for _, part := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		name, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		if strings.EqualFold(strings.TrimSpace(name), "gzip") && strings.ReplaceAll(params, " ", "") != "q=0" {
			return true
		}
	}
	return false
}

// gzipJSONWriter holds back the status and the start of the body until it knows whether to compress: only JSON
// without an encoding of its own, and only once it is bigger than gzipMinSize.
type gzipJSONWriter struct {
	http.ResponseWriter
	status   int
	buf      []byte
	decided  bool
	compress bool
	gz       *gzip.Writer
}

func (w *gzipJSONWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
	h := w.Header()
	if !strings.HasPrefix(h.Get("Content-Type"), "application/json") || h.Get("Content-Encoding") != "" ||
		status == http.StatusNoContent || status == http.StatusNotModified {
		w.decide(false)
	}
}

func (w *gzipJSONWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	if !w.decided {
		w.buf = append(w.buf, b...)
		if len(w.buf) < gzipMinSize {
			return len(b), nil
		}
		w.decide(true)
		return len(b), nil
	}
	if w.compress {
		return w.gz.Write(b)
	}
	return w.ResponseWriter.Write(b)
}

// decide sends the status, and whatever was held back, compressed or not.
func (w *gzipJSONWriter) decide(compress bool) {
	if w.decided {
		return
	}
	w.decided = true
	w.compress = compress
	if compress {
		w.Header().Del("Content-Length")
		w.Header().Set("Content-Encoding", "gzip")
	}
	if w.status != 0 {
		w.ResponseWriter.WriteHeader(w.status)
	}
	if compress {
		w.gz = gzipWriters.Get().(*gzip.Writer)
		w.gz.Reset(w.ResponseWriter)
		if len(w.buf) > 0 {
			_, _ = w.gz.Write(w.buf)
		}
	} else if len(w.buf) > 0 {
		_, _ = w.ResponseWriter.Write(w.buf)
	}
	w.buf = nil
}

func (w *gzipJSONWriter) close() {
	w.decide(false)
	if w.gz != nil {
		_ = w.gz.Close()
		w.gz.Reset(nil)
		gzipWriters.Put(w.gz)
		w.gz = nil
	}
}

func (w *gzipJSONWriter) Flush() {
	w.decide(w.compress || len(w.buf) >= gzipMinSize)
	if w.gz != nil {
		_ = w.gz.Flush()
	}
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (w *gzipJSONWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
