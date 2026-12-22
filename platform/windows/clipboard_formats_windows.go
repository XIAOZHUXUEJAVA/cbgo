//go:build windows

package windows

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

const (
	biRGB              = 0
	biBitfields        = 3
	biAlphaBitfields   = 6
	maxClipboardPixels = 100_000_000
	dropFilesSize      = 20 // sizeof(DROPFILES) on Windows (x64 and x86)
)

func writePNGClipboard(hwnd uintptr, path string) error {
	if path == "" {
		return fmt.Errorf("image path is empty")
	}
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open image: %w", err)
	}
	defer file.Close()
	img, err := png.Decode(file)
	if err != nil {
		return fmt.Errorf("decode image: %w", err)
	}
	dib, err := imageToDIB(img)
	if err != nil {
		return err
	}
	return writeImageClipboard(hwnd, dib, cfDIB, path)
}

func imageToDIB(img image.Image) ([]byte, error) {
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("image dimensions are invalid")
	}
	rowStride := width * 4
	data := make([]byte, 40+rowStride*height)
	binary.LittleEndian.PutUint32(data[0:4], 40)
	binary.LittleEndian.PutUint32(data[4:8], uint32(width))
	binary.LittleEndian.PutUint32(data[8:12], uint32(height))
	binary.LittleEndian.PutUint16(data[12:14], 1)
	binary.LittleEndian.PutUint16(data[14:16], 32)
	for y := 0; y < height; y++ {
		srcY := bounds.Min.Y + height - 1 - y
		row := data[40+y*rowStride : 40+(y+1)*rowStride]
		for x := 0; x < width; x++ {
			r, g, b, a := img.At(bounds.Min.X+x, srcY).RGBA()
			row[x*4] = uint8(b >> 8)
			row[x*4+1] = uint8(g >> 8)
			row[x*4+2] = uint8(r >> 8)
			row[x*4+3] = uint8(a >> 8)
		}
	}
	return data, nil
}

// makeDropFilesData creates the DROPFILES payload used by Explorer when an image is pasted as a file.
func makeDropFilesData(imagePath string) ([]byte, error) {
	path, err := filepath.Abs(imagePath)
	if err != nil {
		return nil, fmt.Errorf("resolve image path: %w", err)
	}
	utf16Path, err := syscall.UTF16FromString(path)
	if err != nil {
		return nil, fmt.Errorf("encode image path: %w", err)
	}
	utf16Path = append(utf16Path, 0)

	data := make([]byte, dropFilesSize+len(utf16Path)*2)
	binary.LittleEndian.PutUint32(data[0:4], dropFilesSize)
	binary.LittleEndian.PutUint32(data[16:20], 1)
	for i, value := range utf16Path {
		binary.LittleEndian.PutUint16(data[dropFilesSize+i*2:], value)
	}
	return data, nil
}
func decodeDIB(data []byte) (*image.RGBA, error) {
	if len(data) < 40 {
		return nil, fmt.Errorf("DIB header is too small")
	}
	headerSize := int(binary.LittleEndian.Uint32(data[0:4]))
	if headerSize < 40 || headerSize > len(data) {
		return nil, fmt.Errorf("unsupported DIB header size: %d", headerSize)
	}
	width := int(int32(binary.LittleEndian.Uint32(data[4:8])))
	rawHeight := int32(binary.LittleEndian.Uint32(data[8:12]))
	if width <= 0 || rawHeight == 0 {
		return nil, fmt.Errorf("invalid DIB dimensions: %dx%d", width, rawHeight)
	}
	height := int(rawHeight)
	topDown := height < 0
	if topDown {
		height = -height
	}
	if int64(width)*int64(height) > maxClipboardPixels {
		return nil, fmt.Errorf("image is too large: %dx%d", width, height)
	}
	bitCount := int(binary.LittleEndian.Uint16(data[14:16]))
	compression := binary.LittleEndian.Uint32(data[16:20])
	if bitCount != 24 && bitCount != 32 {
		return nil, fmt.Errorf("unsupported DIB bit depth: %d", bitCount)
	}
	if compression != biRGB && compression != biBitfields && compression != biAlphaBitfields {
		return nil, fmt.Errorf("unsupported DIB compression: %d", compression)
	}
	bytesPerPixel := bitCount / 8
	rowStride := ((width*bitCount + 31) / 32) * 4
	pixelOffset := headerSize
	var redMask, greenMask, blueMask, alphaMask uint32
	if bitCount == 32 && compression != biRGB {
		if headerSize >= 56 {
			redMask = binary.LittleEndian.Uint32(data[40:44])
			greenMask = binary.LittleEndian.Uint32(data[44:48])
			blueMask = binary.LittleEndian.Uint32(data[48:52])
			alphaMask = binary.LittleEndian.Uint32(data[52:56])
		} else if len(data) >= headerSize+12 {
			redMask = binary.LittleEndian.Uint32(data[headerSize : headerSize+4])
			greenMask = binary.LittleEndian.Uint32(data[headerSize+4 : headerSize+8])
			blueMask = binary.LittleEndian.Uint32(data[headerSize+8 : headerSize+12])
			pixelOffset += 12
			if compression == biAlphaBitfields && len(data) >= pixelOffset+4 {
				alphaMask = binary.LittleEndian.Uint32(data[pixelOffset : pixelOffset+4])
				pixelOffset += 4
			}
		}
	}
	required := pixelOffset + rowStride*height
	if required > len(data) {
		return nil, fmt.Errorf("DIB pixel data is truncated: need %d bytes, have %d", required, len(data))
	}

	out := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		srcY := y
		if !topDown {
			srcY = height - 1 - y
		}
		row := data[pixelOffset+srcY*rowStride : pixelOffset+(srcY+1)*rowStride]
		for x := 0; x < width; x++ {
			pixel := row[x*bytesPerPixel:]
			var r, g, b, a uint8
			if bitCount == 24 {
				b, g, r, a = pixel[0], pixel[1], pixel[2], 255
			} else if compression == biRGB {
				b, g, r, a = pixel[0], pixel[1], pixel[2], 255
			} else {
				value := binary.LittleEndian.Uint32(pixel[:4])
				r = component(value, redMask)
				g = component(value, greenMask)
				b = component(value, blueMask)
				a = 255
				if alphaMask != 0 {
					a = component(value, alphaMask)
				}
			}
			out.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: a})
		}
	}
	return out, nil
}

func component(value, mask uint32) uint8 {
	if mask == 0 {
		return 0
	}
	shift := uint(0)
	for ((mask >> shift) & 1) == 0 {
		shift++
	}
	max := mask >> shift
	componentValue := (value & mask) >> shift
	return uint8((uint64(componentValue) * 255) / uint64(max))
}

func savePNG(dir string, img image.Image) (string, error) {
	if dir == "" {
		return "", fmt.Errorf("image directory is empty")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	name := fmt.Sprintf("clipboard-%s.png", time.Now().Format("20060102-150405.000000000"))
	path := filepath.Join(dir, name)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		return "", err
	}
	return path, nil
}
