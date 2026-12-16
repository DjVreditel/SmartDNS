package system

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/png"
	"unsafe"

	"golang.org/x/sys/windows"
)

const iconSize = 48

var (
	user32          = windows.NewLazySystemDLL("user32.dll")
	gdi32           = windows.NewLazySystemDLL("gdi32.dll")
	procExtractIcon = user32.NewProc("PrivateExtractIconsW")
	procIconInfo    = user32.NewProc("GetIconInfo")
	procDestroyIcon = user32.NewProc("DestroyIcon")
	procGetDC       = user32.NewProc("GetDC")
	procReleaseDC   = user32.NewProc("ReleaseDC")
	procGetDIBits   = gdi32.NewProc("GetDIBits")
	procDelete      = gdi32.NewProc("DeleteObject")

	errNoIcon = errors.New("no icon")
)

type iconInfo struct {
	_     [12]byte
	mask  windows.Handle
	color windows.Handle
}

type bitmapHeader struct {
	size          uint32
	width, height int32
	planes, bits  uint16
	_             [24]byte
}

func ProgramIcon(path string) (string, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return "", err
	}
	var icon windows.Handle
	var id uint32
	if n, _, _ := procExtractIcon.Call(uintptr(unsafe.Pointer(name)), 0, iconSize, iconSize, uintptr(unsafe.Pointer(&icon)), uintptr(unsafe.Pointer(&id)), 1, 0); n != 1 || icon == 0 {
		return "", errNoIcon
	}
	defer procDestroyIcon.Call(uintptr(icon))
	var info iconInfo
	if ok, _, _ := procIconInfo.Call(uintptr(icon), uintptr(unsafe.Pointer(&info))); ok == 0 {
		return "", errNoIcon
	}
	defer procDelete.Call(uintptr(info.mask))
	if info.color == 0 {
		return "", errNoIcon
	}
	defer procDelete.Call(uintptr(info.color))
	pixels, ok := readBitmap(info.color)
	if !ok {
		return "", errNoIcon
	}
	if transparent(pixels) {
		mask, ok := readBitmap(info.mask)
		if !ok {
			return "", errNoIcon
		}
		for i := 0; i < len(pixels); i += 4 {
			if mask[i] == 0 {
				pixels[i+3] = 255
			}
		}
	}
	for i := 0; i < len(pixels); i += 4 {
		pixels[i], pixels[i+2] = pixels[i+2], pixels[i]
	}
	var out bytes.Buffer
	if err := png.Encode(&out, &image.NRGBA{Pix: pixels, Stride: iconSize * 4, Rect: image.Rect(0, 0, iconSize, iconSize)}); err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(out.Bytes()), nil
}

func readBitmap(bitmap windows.Handle) ([]byte, bool) {
	screen, _, _ := procGetDC.Call(0)
	defer procReleaseDC.Call(0, screen)
	header := bitmapHeader{width: iconSize, height: -iconSize, planes: 1, bits: 32}
	header.size = uint32(unsafe.Sizeof(header))
	pixels := make([]byte, iconSize*iconSize*4)
	lines, _, _ := procGetDIBits.Call(screen, uintptr(bitmap), 0, iconSize, uintptr(unsafe.Pointer(&pixels[0])), uintptr(unsafe.Pointer(&header)), 0)
	return pixels, lines == iconSize
}

func transparent(pixels []byte) bool {
	for i := 3; i < len(pixels); i += 4 {
		if pixels[i] != 0 {
			return false
		}
	}
	return true
}
