package server

import (
	"fmt"
	"path"
)

// ImageURL is where the image proxy of the website serves a Campfire picture, resized to size when it is above 0.
func ImageURL(imageURL string, size int) string {
	if imageURL == "" {
		return ""
	}

	imageURL = path.Join("/images", path.Base(imageURL))
	if size > 0 {
		imageURL = fmt.Sprintf("%s?size=%d", imageURL, size)
	}

	return imageURL
}
