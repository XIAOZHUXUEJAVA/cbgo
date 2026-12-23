package storage

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"

	"cbgo/clipboard"
)

const thumbnailMaxDimension = 256

// thumbnailSemaphore bounds concurrent thumbnail decoding so a list refresh
// does not decode many full-size screenshots at once.
var thumbnailSemaphore = make(chan struct{}, 2)

// Thumbnail returns a small PNG representation of a stored image record. The
// result is cached in memory for the lifetime of the process.
func (s *Store) Thumbnail(id string) ([]byte, error) {
	if s == nil {
		return nil, fmt.Errorf("store is not initialized")
	}
	s.thumbMu.Lock()
	if data, ok := s.thumbs[id]; ok {
		s.thumbMu.Unlock()
		return data, nil
	}
	s.thumbMu.Unlock()

	path, err := s.ImagePath(id)
	if err != nil {
		return nil, err
	}

	thumbnailSemaphore <- struct{}{}
	defer func() { <-thumbnailSemaphore }()

	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read clipboard image: %w", err)
	}
	img, err := clipboard.DecodeImage(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("decode clipboard image: %w", err)
	}
	scaled := scaleDownImage(img, thumbnailMaxDimension)

	var buffer bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := encoder.Encode(&buffer, scaled); err != nil {
		return nil, fmt.Errorf("encode clipboard thumbnail: %w", err)
	}
	thumbnail := buffer.Bytes()

	s.thumbMu.Lock()
	if s.thumbs == nil {
		s.thumbs = make(map[string][]byte)
	}
	s.thumbs[id] = thumbnail
	s.thumbMu.Unlock()
	return thumbnail, nil
}

func scaleDownImage(src image.Image, maxDimension int) image.Image {
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width <= 0 || height <= 0 || maxDimension <= 0 {
		return src
	}
	longest := width
	if height > longest {
		longest = height
	}
	if longest <= maxDimension {
		return src
	}

	scale := float64(maxDimension) / float64(longest)
	targetWidth := int(math.Round(float64(width) * scale))
	targetHeight := int(math.Round(float64(height) * scale))
	if targetWidth < 1 {
		targetWidth = 1
	}
	if targetHeight < 1 {
		targetHeight = 1
	}

	dst := image.NewRGBA(image.Rect(0, 0, targetWidth, targetHeight))
	for y := 0; y < targetHeight; y++ {
		srcY0 := y * height / targetHeight
		srcY1 := (y + 1) * height / targetHeight
		if srcY1 <= srcY0 {
			srcY1 = srcY0 + 1
		}
		for x := 0; x < targetWidth; x++ {
			srcX0 := x * width / targetWidth
			srcX1 := (x + 1) * width / targetWidth
			if srcX1 <= srcX0 {
				srcX1 = srcX0 + 1
			}
			var r, g, b, a uint64
			var count uint64
			for sy := srcY0; sy < srcY1; sy++ {
				for sx := srcX0; sx < srcX1; sx++ {
					cr, cg, cb, ca := src.At(bounds.Min.X+sx, bounds.Min.Y+sy).RGBA()
					r += uint64(cr)
					g += uint64(cg)
					b += uint64(cb)
					a += uint64(ca)
					count++
				}
			}
			if count == 0 {
				continue
			}
			dst.SetRGBA(x, y, color.RGBA{
				R: uint8((r / count) >> 8),
				G: uint8((g / count) >> 8),
				B: uint8((b / count) >> 8),
				A: uint8((a / count) >> 8),
			})
		}
	}
	return dst
}
