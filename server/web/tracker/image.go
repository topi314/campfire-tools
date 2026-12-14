package tracker

import (
	"bufio"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
)

func (h *handler) Image(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	imageID := r.PathValue("image_id")

	remoteImageURL := fmt.Sprintf("https://niantic-social-api.nianticlabs.com/images/%s", imageID)
	if query := r.URL.RawQuery; query != "" {
		remoteImageURL += "?" + query
	}

	rq, err := http.NewRequestWithContext(ctx, http.MethodGet, remoteImageURL, nil)
	if err != nil {
		http.Error(w, "Failed to create request: "+err.Error(), http.StatusInternalServerError)
		return
	}

	rs, err := h.HttpClient.Do(rq)
	if err != nil {
		http.Error(w, "Failed to fetch image: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rs.Body.Close()

	// Check if the response status is OK
	if rs.StatusCode != http.StatusOK {
		http.Error(w, "Failed to fetch image: "+rs.Status, rs.StatusCode)
		return
	}

	// Campfire stores its resized copies (?size=) without an image type, so they come back as
	// application/octet-stream, which browsers download instead of showing. Detect the type then.
	body := bufio.NewReader(rs.Body)
	contentType := rs.Header.Get("Content-Type")
	if !strings.HasPrefix(contentType, "image/") {
		head, _ := body.Peek(512)
		contentType = http.DetectContentType(head)
	}

	header := w.Header()
	header.Set("Content-Type", contentType)
	if contentLength := rs.Header.Get("Content-Length"); contentLength != "" {
		header.Set("Content-Length", contentLength)
	}
	header.Set("Cache-Control", "public, max-age=31536000") // Cache for 1 year

	if _, err = io.Copy(w, body); err != nil {
		if clientGone(err) {
			return
		}
		slog.ErrorContext(ctx, "Failed to write image to response", slog.Any("err", err))
		return
	}
}
