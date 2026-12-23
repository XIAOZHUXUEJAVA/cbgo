package clipboard

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"strings"
)

const (
	FormatPNG  = "png"
	FormatJPEG = "jpeg"
	FormatBMP  = "bmp"
	FormatGIF  = "gif"

	DefaultImageFormat = FormatPNG

	jpegQuality = 90

	bmpFileHeaderSize = 14
	bmpInfoHeaderSize = 40
	maxBMPPixels      = 100_000_000
)

// NormalizeImageFormat maps user or persisted values to a supported format and
// falls back to PNG for unknown values.
func NormalizeImageFormat(format string) string {
	if normalized, ok := ParseImageFormat(format); ok {
		return normalized
	}
	return DefaultImageFormat
}

// ParseImageFormat validates a requested image format.
func ParseImageFormat(format string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case FormatPNG:
		return FormatPNG, true
	case FormatJPEG, "jpg":
		return FormatJPEG, true
	case FormatBMP:
		return FormatBMP, true
	case FormatGIF:
		return FormatGIF, true
	default:
		return "", false
	}
}

// ImageFileExtension returns the file extension including the leading dot.
func ImageFileExtension(format string) string {
	switch NormalizeImageFormat(format) {
	case FormatJPEG:
		return ".jpg"
	case FormatBMP:
		return ".bmp"
	case FormatGIF:
		return ".gif"
	default:
		return ".png"
	}
}

// EncodeImage writes img in the requested format. Formats without alpha
// support are composited onto a white background.
func EncodeImage(w io.Writer, img image.Image, format string) error {
	switch NormalizeImageFormat(format) {
	case FormatJPEG:
		return jpeg.Encode(w, flattenOnWhite(img), &jpeg.Options{Quality: jpegQuality})
	case FormatBMP:
		return encodeBMP(w, flattenOnWhite(img))
	case FormatGIF:
		return gif.Encode(w, img, nil)
	default:
		return png.Encode(w, img)
	}
}

// DecodeImage decodes any image format supported for stored clipboard images.
func DecodeImage(r io.Reader) (image.Image, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("read image: %w", err)
	}
	if len(data) >= 2 && data[0] == 'B' && data[1] == 'M' {
		return decodeBMP(data)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}
	return img, nil
}

func flattenOnWhite(src image.Image) *image.RGBA {
	bounds := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), src, bounds.Min, draw.Over)
	return dst
}

func encodeBMP(w io.Writer, img image.Image) error {
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width <= 0 || height <= 0 {
		return fmt.Errorf("bmp: invalid image dimensions")
	}
	rowStride := (width*3 + 3) &^ 3
	imageSize := rowStride * height

	header := make([]byte, bmpFileHeaderSize+bmpInfoHeaderSize)
	header[0], header[1] = 'B', 'M'
	binary.LittleEndian.PutUint32(header[2:6], uint32(len(header)+imageSize))
	binary.LittleEndian.PutUint32(header[10:14], uint32(len(header)))
	binary.LittleEndian.PutUint32(header[14:18], bmpInfoHeaderSize)
	binary.LittleEndian.PutUint32(header[18:22], uint32(width))
	binary.LittleEndian.PutUint32(header[22:26], uint32(height))
	binary.LittleEndian.PutUint16(header[26:28], 1)
	binary.LittleEndian.PutUint16(header[28:30], 24)
	binary.LittleEndian.PutUint32(header[34:38], uint32(imageSize))
	if _, err := w.Write(header); err != nil {
		return fmt.Errorf("write BMP header: %w", err)
	}

	row := make([]byte, rowStride)
	for y := height - 1; y >= 0; y-- {
		for i := range row {
			row[i] = 0
		}
		for x := 0; x < width; x++ {
			r, g, b, _ := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			row[x*3] = uint8(b >> 8)
			row[x*3+1] = uint8(g >> 8)
			row[x*3+2] = uint8(r >> 8)
		}
		if _, err := w.Write(row); err != nil {
			return fmt.Errorf("write BMP pixels: %w", err)
		}
	}
	return nil
}

func decodeBMP(data []byte) (image.Image, error) {
	if len(data) < bmpFileHeaderSize+bmpInfoHeaderSize {
		return nil, fmt.Errorf("bmp: header is too small")
	}
	pixelOffset := int(binary.LittleEndian.Uint32(data[10:14]))
	headerSize := int(binary.LittleEndian.Uint32(data[14:18]))
	if headerSize < bmpInfoHeaderSize || bmpFileHeaderSize+headerSize > len(data) {
		return nil, fmt.Errorf("bmp: unsupported header size %d", headerSize)
	}
	width := int(int32(binary.LittleEndian.Uint32(data[18:22])))
	rawHeight := int32(binary.LittleEndian.Uint32(data[22:26]))
	if width <= 0 || rawHeight == 0 {
		return nil, fmt.Errorf("bmp: invalid dimensions %dx%d", width, rawHeight)
	}
	height := int(rawHeight)
	topDown := height < 0
	if topDown {
		height = -height
	}
	if int64(width)*int64(height) > maxBMPPixels {
		return nil, fmt.Errorf("bmp: image is too large: %dx%d", width, height)
	}
	bpp := int(binary.LittleEndian.Uint16(data[28:30]))
	compression := binary.LittleEndian.Uint32(data[30:34])
	if (bpp != 24 && bpp != 32) || compression != 0 {
		return nil, fmt.Errorf("bmp: unsupported bit depth %d or compression %d", bpp, compression)
	}
	bytesPerPixel := bpp / 8
	rowStride := ((width*bpp + 31) / 32) * 4
	if pixelOffset < bmpFileHeaderSize+headerSize || pixelOffset+rowStride*height > len(data) {
		return nil, fmt.Errorf("bmp: pixel data is truncated")
	}

	out := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		srcY := y
		if !topDown {
			srcY = height - 1 - y
		}
		row := data[pixelOffset+srcY*rowStride : pixelOffset+(srcY+1)*rowStride]
		for x := 0; x < width; x++ {
			pixel := row[x*bytesPerPixel:]
			alpha := uint8(255)
			if bpp == 32 && pixel[3] != 0 {
				alpha = pixel[3]
			}
			out.SetNRGBA(x, y, color.NRGBA{R: pixel[2], G: pixel[1], B: pixel[0], A: alpha})
		}
	}
	return out, nil
}
