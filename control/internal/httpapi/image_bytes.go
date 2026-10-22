package httpapi

import "bytes"

var pngMagic = []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}

func isPNG(data []byte) bool {
	return len(data) >= len(pngMagic) && bytes.Equal(data[:len(pngMagic)], pngMagic)
}

var icoMagic = []byte{0x00, 0x00, 0x01, 0x00}

func isICO(data []byte) bool {
	return len(data) >= len(icoMagic) && bytes.Equal(data[:len(icoMagic)], icoMagic)
}

func faviconContentType(data []byte) (string, bool) {
	if isPNG(data) {
		return "image/png", true
	}
	if isICO(data) {
		return "image/x-icon", true
	}
	return "", false
}
