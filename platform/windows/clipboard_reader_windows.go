//go:build windows

package windows

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/gif"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

	"cbgo/clipboard"
)

const (
	cfBitmap          = 2
	cfDIB             = 8
	cfUnicodeText     = 13
	cfDIBV5           = 17
	maxClipboardBytes = 256 * 1024 * 1024
)

type clipboardSnapshot struct {
	text        string
	imageData   []byte
	imageFormat uintptr
	imageIsPNG  bool
	gifData     []byte
	files       []string
}

type bitmap struct {
	bmType       int32
	bmWidth      int32
	bmHeight     int32
	bmWidthBytes int32
	bmPlanes     uint16
	bmBitsPixel  uint16
	bmBits       uintptr
}

var (
	procMultiByteToWideChar = kernel32.NewProc("MultiByteToWideChar")
	gdi32                   = syscall.NewLazyDLL("gdi32.dll")
	procGetObject           = gdi32.NewProc("GetObjectW")
	procGetDIBits           = gdi32.NewProc("GetDIBits")
	procGetDC               = user32.NewProc("GetDC")
	procReleaseDC           = user32.NewProc("ReleaseDC")
)

// capture only holds the Windows clipboard open while copying raw data into
// process-owned memory. Image decoding and file I/O happen after CloseClipboard.
func (l *ClipboardListener) capture(sequence uint32) bool {
	snapshot, err := readClipboardSnapshot(l.hwnd)
	if err != nil {
		return false
	}
	if l.recordingPaused() {
		return true
	}

	if len(snapshot.gifData) > 0 {
		config, err := gif.DecodeAll(bytes.NewReader(snapshot.gifData))
		if err != nil {
			log.Printf("decode GIF clipboard data failed (sequence=%d): %v", sequence, err)
		} else {
			path, err := saveRawImage(l.imageDir, snapshot.gifData, ".gif")
			if err != nil {
				log.Printf("save clipboard GIF failed (sequence=%d): %v", sequence, err)
			} else {
				log.Printf("clipboard GIF saved (sequence=%d, frames=%d, size=%dx%d)", sequence, len(config.Image), config.Config.Width, config.Config.Height)
				l.publishSavedImage(sequence, path, config.Config.Width, config.Config.Height)
			}
			return true
		}
	}

	if len(snapshot.imageData) == 0 && snapshot.text != "" {
		log.Printf("clipboard text (sequence=%d): %q", sequence, snapshot.text)
		l.emitRecord(clipboard.Item{
			ID: fmt.Sprintf("text-%d-%d", sequence, time.Now().UnixNano()), Type: clipboard.TextType,
			Preview: snapshot.text, Sequence: sequence, CapturedAt: time.Now().Format(time.RFC3339Nano),
		})
		return true
	}

	if len(snapshot.imageData) == 0 && snapshot.text == "" && len(snapshot.files) > 0 {
		log.Printf("clipboard files (sequence=%d): %d item(s)", sequence, len(snapshot.files))
		var totalSize int64
		for _, path := range snapshot.files {
			if info, err := os.Stat(path); err == nil {
				totalSize += info.Size()
			}
		}
		l.emitRecord(clipboard.Item{
			ID: fmt.Sprintf("file-%d-%d", sequence, time.Now().UnixNano()), Type: clipboard.FileType,
			Preview: fileListPreview(snapshot.files), Paths: snapshot.files, Size: totalSize, Sequence: sequence, CapturedAt: time.Now().Format(time.RFC3339Nano),
		})
		return true
	}

	if len(snapshot.imageData) == 0 {
		return true
	}

	img, err := decodeClipboardImage(snapshot)
	if err != nil {
		log.Printf("decode image clipboard data failed (sequence=%d, format=%d): %v", sequence, snapshot.imageFormat, err)
		return true
	}
	format := clipboard.FormatPNG
	if l.imageFormat != nil {
		format = clipboard.NormalizeImageFormat(l.imageFormat())
	}
	path, err := saveImage(l.imageDir, img, format)
	if err != nil {
		log.Printf("save clipboard image failed (sequence=%d): %v", sequence, err)
	} else {
		log.Printf("clipboard image saved (sequence=%d, format=%d, size=%dx%d, saved=%s)", sequence, snapshot.imageFormat, img.Bounds().Dx(), img.Bounds().Dy(), filepath.Ext(path))
		l.publishSavedImage(sequence, path, img.Bounds().Dx(), img.Bounds().Dy())
	}
	return true
}

func (l *ClipboardListener) publishSavedImage(sequence uint32, path string, width, height int) {
	if l.recordingPaused() {
		return
	}
	l.suppressClipboardWriterUpdates()
	if err := writeStoredImageClipboard(l.hwnd, path); err != nil {
		log.Printf("write image back to clipboard failed (sequence=%d): %v", sequence, err)
	} else {
		// Extend the window after the write as well, because Windows may
		// deliver format notifications asynchronously.
		l.suppressClipboardWriterUpdates()
	}
	var size int64
	if info, err := os.Stat(path); err == nil {
		size = info.Size()
	}
	l.emitRecord(clipboard.Item{
		ID: fmt.Sprintf("image-%d-%d", sequence, time.Now().UnixNano()), Type: clipboard.ImageType,
		Preview: filepath.Base(path), Path: path, Width: width, Height: height, Size: size,
		Sequence: sequence, CapturedAt: time.Now().Format(time.RFC3339Nano),
	})
}

func decodeClipboardImage(snapshot clipboardSnapshot) (image.Image, error) {
	if snapshot.imageIsPNG {
		return png.Decode(bytes.NewReader(snapshot.imageData))
	}
	return decodeDIB(snapshot.imageData)
}

func (l *ClipboardListener) emitRecord(record clipboard.Item) {
	if l.onRecord == nil {
		return
	}
	if err := l.onRecord(record); err != nil {
		log.Printf("process clipboard item %s: %v", record.ID, err)
	}
}

func readClipboardSnapshot(hwnd uintptr) (clipboardSnapshot, error) {
	ok, _, _ := procOpenClipboard.Call(hwnd)
	if ok == 0 {
		return clipboardSnapshot{}, fmt.Errorf("OpenClipboard failed")
	}
	defer procCloseClipboard.Call()

	var snapshot clipboardSnapshot
	if format := registeredGIFFormat(); format != 0 {
		if available, _, _ := procIsClipboardFmt.Call(format); available != 0 {
			data, err := readClipboardBytes(format, 6)
			if err != nil {
				log.Printf("read GIF clipboard data failed: %v", err)
			} else {
				snapshot.gifData = data
			}
		}
	}
	if available, _, _ := procIsClipboardFmt.Call(cfUnicodeText); available != 0 {
		text, err := readUnicodeText()
		if err != nil {
			log.Printf("read clipboard text failed: %v", err)
		} else {
			snapshot.text = text
		}
	}

loop:
	for _, format := range []uintptr{cfDIBV5, cfDIB} {
		available, _, _ := procIsClipboardFmt.Call(format)
		if available == 0 {
			continue
		}
		data, err := readGlobalMemory(format)
		if err != nil {
			log.Printf("read image clipboard data failed (format=%d): %v", format, err)
			continue
		}
		snapshot.imageData = data
		snapshot.imageFormat = format
		break loop
	}
	if len(snapshot.imageData) == 0 {
		if format := registeredPNGFormat(); format != 0 {
			if available, _, _ := procIsClipboardFmt.Call(format); available != 0 {
				data, err := readClipboardBytes(format, 8)
				if err != nil {
					log.Printf("read PNG clipboard data failed: %v", err)
				} else {
					snapshot.imageData = data
					snapshot.imageFormat = format
					snapshot.imageIsPNG = true
				}
			}
		}
	}
	if len(snapshot.imageData) == 0 {
		if available, _, _ := procIsClipboardFmt.Call(cfBitmap); available != 0 {
			data, err := readBitmapAsDIB()
			if err != nil {
				log.Printf("read bitmap clipboard data failed: %v", err)
			} else {
				snapshot.imageData = data
				snapshot.imageFormat = cfBitmap
			}
		}
	}

	if available, _, _ := procIsClipboardFmt.Call(cfHDROP); available != 0 {
		files, err := readDropFiles()
		if err != nil {
			log.Printf("read file clipboard data failed: %v", err)
		} else {
			snapshot.files = files
			if len(snapshot.gifData) == 0 {
				snapshot.gifData = readGIFFromFiles(files)
			}
		}
	}
	return snapshot, nil
}

func readBitmapAsDIB() ([]byte, error) {
	hBitmap, _, _ := procGetClipboardData.Call(cfBitmap)
	if hBitmap == 0 {
		return nil, fmt.Errorf("GetClipboardData returned null")
	}
	var bm bitmap
	if copied, _, _ := procGetObject.Call(hBitmap, unsafe.Sizeof(bm), uintptr(unsafe.Pointer(&bm))); copied == 0 {
		return nil, fmt.Errorf("GetObjectW failed")
	}
	if bm.bmWidth <= 0 || bm.bmHeight <= 0 {
		return nil, fmt.Errorf("invalid bitmap dimensions: %dx%d", bm.bmWidth, bm.bmHeight)
	}
	width, height := int(bm.bmWidth), int(bm.bmHeight)
	if int64(width)*int64(height) > maxClipboardPixels {
		return nil, fmt.Errorf("bitmap is too large: %dx%d", width, height)
	}
	rowStride := width * 4
	data := make([]byte, bitmapInfoSize+rowStride*height)
	binary.LittleEndian.PutUint32(data[0:4], bitmapInfoSize)
	binary.LittleEndian.PutUint32(data[4:8], uint32(width))
	binary.LittleEndian.PutUint32(data[8:12], uint32(height))
	binary.LittleEndian.PutUint16(data[12:14], 1)
	binary.LittleEndian.PutUint16(data[14:16], 32)
	binary.LittleEndian.PutUint32(data[20:24], uint32(rowStride*height))

	hdc, _, _ := procGetDC.Call(0)
	if hdc == 0 {
		return nil, fmt.Errorf("GetDC failed")
	}
	defer procReleaseDC.Call(0, hdc)
	scanLines, _, _ := procGetDIBits.Call(
		hdc,
		hBitmap,
		0,
		uintptr(height),
		uintptr(unsafe.Pointer(&data[bitmapInfoSize])),
		uintptr(unsafe.Pointer(&data[0])),
		0,
	)
	if scanLines == 0 {
		return nil, fmt.Errorf("GetDIBits failed")
	}
	return data, nil
}

func readClipboardBytes(format uintptr, minSize uintptr) ([]byte, error) {
	h, _, _ := procGetClipboardData.Call(format)
	if h == 0 {
		return nil, fmt.Errorf("GetClipboardData returned null")
	}
	ptr, _, _ := procGlobalLock.Call(h)
	if ptr == 0 {
		return nil, fmt.Errorf("GlobalLock returned null")
	}
	defer procGlobalUnlock.Call(h)
	size, _, _ := procGlobalSize.Call(h)
	if size < minSize || size > maxClipboardBytes {
		return nil, fmt.Errorf("invalid clipboard data size: %d", size)
	}
	data := make([]byte, int(size))
	copy(data, unsafe.Slice((*byte)(unsafe.Pointer(ptr)), int(size)))
	return data, nil
}

func fileListPreview(paths []string) string {
	if len(paths) == 0 {
		return ""
	}
	name := filepath.Base(paths[0])
	if len(paths) == 1 {
		return name
	}
	return fmt.Sprintf("%s 等 %d 个文件", name, len(paths))
}

func readDropFiles() ([]string, error) {
	h, _, _ := procGetClipboardData.Call(cfHDROP)
	if h == 0 {
		return nil, fmt.Errorf("GetClipboardData returned null")
	}
	ptr, _, _ := procGlobalLock.Call(h)
	if ptr == 0 {
		return nil, fmt.Errorf("GlobalLock returned null")
	}
	defer procGlobalUnlock.Call(h)
	size, _, _ := procGlobalSize.Call(h)
	if size < dropFilesSize || size > maxClipboardBytes {
		return nil, fmt.Errorf("invalid file list size: %d", size)
	}
	data := make([]byte, int(size))
	copy(data, unsafe.Slice((*byte)(unsafe.Pointer(ptr)), int(size)))
	return parseDropFilesData(data)
}

func parseDropFilesData(data []byte) ([]string, error) {
	if len(data) < dropFilesSize {
		return nil, fmt.Errorf("DROPFILES header is too small")
	}
	offset := int(binary.LittleEndian.Uint32(data[0:4]))
	if offset < dropFilesSize || offset > len(data) {
		return nil, fmt.Errorf("invalid DROPFILES offset: %d", offset)
	}
	wide := binary.LittleEndian.Uint32(data[16:20]) != 0
	var paths []string
	if wide {
		paths = parseWideFileList(data[offset:])
	} else {
		paths = parseAnsiFileList(data[offset:])
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("file list is empty")
	}
	return paths, nil
}

func parseWideFileList(payload []byte) []string {
	var paths []string
	var current []uint16
	for i := 0; i+1 < len(payload); i += 2 {
		value := binary.LittleEndian.Uint16(payload[i : i+2])
		if value != 0 {
			current = append(current, value)
			continue
		}
		if len(current) == 0 {
			return paths
		}
		paths = append(paths, syscall.UTF16ToString(current))
		current = current[:0]
	}
	if len(current) > 0 {
		paths = append(paths, syscall.UTF16ToString(current))
	}
	return paths
}

func parseAnsiFileList(payload []byte) []string {
	var paths []string
	start := 0
	for i, value := range payload {
		if value != 0 {
			continue
		}
		if i == start {
			return paths
		}
		if decoded := decodeAnsi(payload[start:i]); decoded != "" {
			paths = append(paths, decoded)
		}
		start = i + 1
	}
	if start < len(payload) {
		if decoded := decodeAnsi(payload[start:]); decoded != "" {
			paths = append(paths, decoded)
		}
	}
	return paths
}

func decodeAnsi(data []byte) string {
	if len(data) == 0 {
		return ""
	}
	ptr := uintptr(unsafe.Pointer(&data[0]))
	length := uintptr(len(data))
	size, _, _ := procMultiByteToWideChar.Call(0, 0, ptr, length, 0, 0)
	if size == 0 {
		return ""
	}
	buf := make([]uint16, int(size))
	procMultiByteToWideChar.Call(0, 0, ptr, length, uintptr(unsafe.Pointer(&buf[0])), size)
	return syscall.UTF16ToString(buf)
}

func readUnicodeText() (string, error) {
	h, _, _ := procGetClipboardData.Call(cfUnicodeText)
	if h == 0 {
		return "", fmt.Errorf("GetClipboardData returned null")
	}
	ptr, _, _ := procGlobalLock.Call(h)
	if ptr == 0 {
		return "", fmt.Errorf("GlobalLock returned null")
	}
	defer procGlobalUnlock.Call(h)
	size, _, _ := procGlobalSize.Call(h)
	if size == 0 || size > maxClipboardBytes {
		return "", fmt.Errorf("invalid text size: %d", size)
	}
	values := unsafe.Slice((*uint16)(unsafe.Pointer(ptr)), int(size/2))
	return syscall.UTF16ToString(values), nil
}

func readGlobalMemory(format uintptr) ([]byte, error) {
	h, _, _ := procGetClipboardData.Call(format)
	if h == 0 {
		return nil, fmt.Errorf("GetClipboardData returned null")
	}
	ptr, _, _ := procGlobalLock.Call(h)
	if ptr == 0 {
		return nil, fmt.Errorf("GlobalLock returned null")
	}
	defer procGlobalUnlock.Call(h)
	size, _, _ := procGlobalSize.Call(h)
	if size < 40 || size > maxClipboardBytes {
		return nil, fmt.Errorf("invalid DIB size: %d", size)
	}
	data := make([]byte, int(size))
	copy(data, unsafe.Slice((*byte)(unsafe.Pointer(ptr)), int(size)))
	return data, nil
}
