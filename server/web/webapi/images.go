package webapi

import (
	"bufio"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
)

// liveImageHost has the pictures of Campfire's live events.
const liveImageHost = "social.nianticlabs.com"

// LiveImageURL returns where our server has a picture of a Campfire live event, or an empty string for any other picture.
func LiveImageURL(imageURL string) string {
	u, err := url.Parse(imageURL)
	if err != nil || u.Host != liveImageHost {
		return ""
	}
	name, ok := strings.CutPrefix(u.EscapedPath(), "/images/")
	if !ok {
		return ""
	}
	return "/images/live/" + name
}

func (h *handler) getImage(w http.ResponseWriter, r *http.Request) {
	imageID := r.PathValue("image_id")

	remoteImageURL := fmt.Sprintf("https://niantic-social-api.nianticlabs.com/images/%s", imageID)
	if query := r.URL.RawQuery; query != "" {
		remoteImageURL += "?" + query
	}

	h.proxyImage(w, r, remoteImageURL)
}

// LiveImage returns a picture of a Campfire live event. They come from our server, because a browser doesn't export
// videos with pictures from others.
func (h *handler) getLiveImage(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !fs.ValidPath(name) {
		http.NotFound(w, r)
		return
	}
	remote := url.URL{Scheme: "https", Host: "social.nianticlabs.com", Path: "/images/" + name}
	h.proxyImage(w, r, remote.String())
}

func (h *handler) proxyImage(w http.ResponseWriter, r *http.Request, remoteImageURL string) {
	ctx := r.Context()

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
