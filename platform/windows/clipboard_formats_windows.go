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
	"sync"
	"syscall"
	"time"
	"unsafe"

	"cbgo/clipboard"
)

const (
	biRGB              = 0
	biBitfields        = 3
	biAlphaBitfields   = 6
	bitmapInfoSize     = 40
	bitmapV5Size       = 124
	maxClipboardPixels = 100_000_000
	dropFilesSize      = 20 // sizeof(DROPFILES) on Windows (x64 and x86)
	lcsSRGB            = 0x73524742
	lcsGMImages        = 4
)

var (
	procRegisterClipboardFormat = user32.NewProc("RegisterClipboardFormatW")
	pngFormatOnce               sync.Once
	pngFormatID                 uintptr
	gifFormatOnce               sync.Once
	gifFormatID                 uintptr
)

func registeredPNGFormat() uintptr {
	pngFormatOnce.Do(func() {
		pngFormatID = registerClipboardFormatID("PNG")
	})
	return pngFormatID
}

func registeredGIFFormat() uintptr {
	gifFormatOnce.Do(func() {
		gifFormatID = registerClipboardFormatID("GIF")
	})
	return gifFormatID
}

func registerClipboardFormatID(name string) uintptr {
	utf16Name, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return 0
	}
	id, _, _ := procRegisterClipboardFormat.Call(uintptr(unsafe.Pointer(utf16Name)))
	return id
}

var pngSignature = []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}

// writeStoredImageClipboard publishes a stored image (any supported format) to
// the Windows clipboard. The "PNG" clipboard format always receives real PNG
// bytes, while CF_HDROP points at the stored file so pasting into a folder
// keeps the configured file format.
func isGIFHeader(data []byte) bool {
	return len(data) >= 6 && (bytes.Equal(data[:6], []byte("GIF87a")) || bytes.Equal(data[:6], []byte("GIF89a")))
}

// readGIFFromFiles returns the raw bytes of the first FileDrop entry whose
// content is a GIF, regardless of its file extension (chat apps may store
// animated GIFs as .jpg). Returns nil when none match.
func readGIFFromFiles(paths []string) []byte {
	for _, itemPath := range paths {
		file, err := os.Open(itemPath)
		if err != nil {
			continue
		}
		header := make([]byte, 6)
		_, readErr := file.Read(header)
		file.Close()
		if readErr != nil || !isGIFHeader(header) {
			continue
		}
		info, err := os.Stat(itemPath)
		if err != nil || info.Size() <= 0 || info.Size() > maxClipboardBytes {
			continue
		}
		data, err := os.ReadFile(itemPath)
		if err != nil || !isGIFHeader(data) {
			continue
		}
		return data
	}
	return nil
}

func writeStoredImageClipboard(hwnd uintptr, path string) error {
	if path == "" {
		return fmt.Errorf("image path is empty")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("open image: %w", err)
	}
	if isGIFHeader(raw) {
		if gifFormat := registeredGIFFormat(); gifFormat != 0 {
			dropData, err := makeDropFilesData(path)
			if err != nil {
				return err
			}
			return writeClipboardEntries(hwnd, []clipboardDataEntry{
				{format: gifFormat, name: "GIF", data: raw},
				{format: cfHDROP, name: "CF_HDROP", data: dropData},
			})
		}
	}
	img, err := clipboard.DecodeImage(bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("decode image: %w", err)
	}
	pngData := raw
	if !bytes.HasPrefix(raw, pngSignature) {
		var buffer bytes.Buffer
		if err := png.Encode(&buffer, img); err != nil {
			return fmt.Errorf("encode clipboard PNG data: %w", err)
		}
		pngData = buffer.Bytes()
	}
	dib, err := imageToDIB(img)
	if err != nil {
		return err
	}
	dibV5, err := imageToDIBV5(img)
	if err != nil {
		return err
	}
	dropData, err := makeDropFilesData(path)
	if err != nil {
		return err
	}
	pngFormat := registeredPNGFormat()
	if pngFormat == 0 {
		return fmt.Errorf("register PNG clipboard format failed")
	}
	return writeImageClipboard(hwnd, pngFormat, pngData, dib, dibV5, dropData)
}

func imageToDIB(img image.Image) ([]byte, error) {
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("image dimensions are invalid")
	}
	rowStride := width * 4
	data := make([]byte, bitmapInfoSize+rowStride*height)
	binary.LittleEndian.PutUint32(data[0:4], bitmapInfoSize)
	binary.LittleEndian.PutUint32(data[4:8], uint32(width))
	binary.LittleEndian.PutUint32(data[8:12], uint32(height))
	binary.LittleEndian.PutUint16(data[12:14], 1)
	binary.LittleEndian.PutUint16(data[14:16], 32)
	for y := 0; y < height; y++ {
		srcY := bounds.Min.Y + height - 1 - y
		row := data[bitmapInfoSize+y*rowStride : bitmapInfoSize+(y+1)*rowStride]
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

func imageToDIBV5(img image.Image) ([]byte, error) {
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("image dimensions are invalid")
	}
	rowStride := width * 4
	data := make([]byte, bitmapV5Size+rowStride*height)
	binary.LittleEndian.PutUint32(data[0:4], bitmapV5Size)
	binary.LittleEndian.PutUint32(data[4:8], uint32(width))
	binary.LittleEndian.PutUint32(data[8:12], uint32(height))
	binary.LittleEndian.PutUint16(data[12:14], 1)
	binary.LittleEndian.PutUint16(data[14:16], 32)
	binary.LittleEndian.PutUint32(data[16:20], biBitfields)
	binary.LittleEndian.PutUint32(data[20:24], uint32(rowStride*height))
	binary.LittleEndian.PutUint32(data[40:44], 0x00FF0000)
	binary.LittleEndian.PutUint32(data[44:48], 0x0000FF00)
	binary.LittleEndian.PutUint32(data[48:52], 0x000000FF)
	binary.LittleEndian.PutUint32(data[52:56], 0xFF000000)
	binary.LittleEndian.PutUint32(data[56:60], lcsSRGB)
	binary.LittleEndian.PutUint32(data[108:112], lcsGMImages)
	for y := 0; y < height; y++ {
		srcY := bounds.Min.Y + height - 1 - y
		row := data[bitmapV5Size+y*rowStride : bitmapV5Size+(y+1)*rowStride]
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

// makeDropFilesData creates the DROPFILES payload for one or more paths.
func makeDropFilesData(paths ...string) ([]byte, error) {
	if len(paths) == 0 {
		return nil, fmt.Errorf("file list is empty")
	}
	var encoded [][]uint16
	totalUnits := 0
	for _, itemPath := range paths {
		if itemPath == "" {
			continue
		}
		absPath, err := filepath.Abs(itemPath)
		if err != nil {
			return nil, fmt.Errorf("resolve file path: %w", err)
		}
		utf16Path, err := syscall.UTF16FromString(absPath)
		if err != nil {
			return nil, fmt.Errorf("encode file path: %w", err)
		}
		encoded = append(encoded, utf16Path)
		totalUnits += len(utf16Path)
	}
	if len(encoded) == 0 {
		return nil, fmt.Errorf("file list is empty")
	}
	totalUnits++

	data := make([]byte, dropFilesSize+totalUnits*2)
	binary.LittleEndian.PutUint32(data[0:4], dropFilesSize)
	binary.LittleEndian.PutUint32(data[16:20], 1)
	offset := dropFilesSize
	for _, utf16Path := range encoded {
		for _, value := range utf16Path {
			binary.LittleEndian.PutUint16(data[offset:], value)
			offset += 2
		}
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

func saveRawImage(dir string, data []byte, ext string) (string, error) {
	if dir == "" {
		return "", fmt.Errorf("image directory is empty")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	name := fmt.Sprintf("clipboard-%s%s", time.Now().Format("20060102-150405.000000000"), ext)
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	return path, nil
}

func saveImage(dir string, img image.Image, format string) (string, error) {
	normalized := clipboard.NormalizeImageFormat(format)
	var buf bytes.Buffer
	if err := clipboard.EncodeImage(&buf, img, normalized); err != nil {
		return "", err
	}
	return saveRawImage(dir, buf.Bytes(), clipboard.ImageFileExtension(normalized))
}
