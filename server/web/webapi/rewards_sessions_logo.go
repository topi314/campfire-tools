package webapi

import (
	"context"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"log/slog"
	"math"
	"net/http"
	"sync"
	"time"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

const (
	// clubLogoSize is the size the club pictures are fetched in, like our own logo.
	clubLogoSize = 128
	// clubLogoTTL is how long a club picture is kept. The changing QR code is drawn every few seconds, and the picture
	// of a club rarely changes.
	clubLogoTTL = time.Hour
)

type clubLogo struct {
	img       image.Image
	fetchedAt time.Time
}

// clubLogos keeps the pictures of clubs for the QR codes of hand-out sessions, by club ID. A nil image is a club
// without a usable picture, which is kept too, so it isn't asked for again and again.
var clubLogos sync.Map

// handoutSessionLogo is the picture in the middle of the QR code of a session: the one of its club, or nil for ours.
func (h *handler) handoutSessionLogo(ctx context.Context, g dbsqlc.HandoutSession) image.Image {
	if g.ClubID == nil {
		return nil
	}
	if cached, ok := clubLogos.Load(*g.ClubID); ok {
		if logo := cached.(clubLogo); time.Since(logo.fetchedAt) < clubLogoTTL {
			return logo.img
		}
	}

	img, err := h.fetchClubLogo(ctx, *g.ClubID)
	if err != nil {
		slog.WarnContext(ctx, "Failed to fetch the club picture for a QR code, using ours", slog.String("club_id", *g.ClubID), slog.Any("err", err))
	}
	clubLogos.Store(*g.ClubID, clubLogo{img: img, fetchedAt: time.Now()})
	return img
}

func (h *handler) fetchClubLogo(ctx context.Context, clubID string) (image.Image, error) {
	club, err := h.DB.GetClub(ctx, clubID)
	if err != nil {
		return nil, fmt.Errorf("failed to get club: %w", err)
	}
	if club.Club.AvatarURL == "" {
		return nil, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	rq, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s?size=%d", club.Club.AvatarURL, clubLogoSize), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	rs, err := h.HttpClient.Do(rq)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch picture: %w", err)
	}
	defer rs.Body.Close()
	if rs.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("picture answered %d", rs.StatusCode)
	}

	img, _, err := image.Decode(http.MaxBytesReader(nil, rs.Body, 5<<20))
	if err != nil {
		return nil, fmt.Errorf("failed to decode picture: %w", err)
	}
	return roundLogo(img, clubLogoSize), nil
}

// roundLogo cuts the middle square out of a picture, scales it to size and makes it round, like club pictures look
// everywhere else. Campfire answers with pictures of any shape, which the QR code can't fit.
func roundLogo(img image.Image, size int) image.Image {
	b := img.Bounds()
	side := min(b.Dx(), b.Dy())
	square := image.Rect(0, 0, side, side).Add(image.Pt(b.Min.X+(b.Dx()-side)/2, b.Min.Y+(b.Dy()-side)/2))

	scaled := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(scaled, scaled.Bounds(), img, square, draw.Src, nil)

	out := image.NewRGBA(scaled.Bounds())
	draw.DrawMask(out, out.Bounds(), scaled, image.Point{}, circle{r: float64(size) / 2}, image.Point{}, draw.Over)
	return out
}

// circle is a round mask with soft edges, r wide around its middle.
type circle struct{ r float64 }

func (c circle) ColorModel() color.Model { return color.AlphaModel }
func (c circle) Bounds() image.Rectangle {
	d := int(c.r * 2)
	return image.Rect(0, 0, d, d)
}
func (c circle) At(x, y int) color.Color {
	dx, dy := float64(x)+0.5-c.r, float64(y)+0.5-c.r
	// One pixel of soft edge keeps the circle smooth.
	a := c.r - math.Sqrt(dx*dx+dy*dy) + 0.5
	return color.Alpha{A: uint8(255 * min(max(a, 0), 1))}
}
