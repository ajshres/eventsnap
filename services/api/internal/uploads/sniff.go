package uploads

import "bytes"

// matchesType reports whether the first bytes of a file fit its declared content type (SEC-3).
func matchesType(contentType string, head []byte) bool {
	switch contentType {
	case "image/jpeg":
		return bytes.HasPrefix(head, []byte{0xFF, 0xD8, 0xFF})
	case "image/png":
		return bytes.HasPrefix(head, []byte{0x89, 'P', 'N', 'G'})
	case "image/webp":
		return len(head) >= 12 && string(head[:4]) == "RIFF" && string(head[8:12]) == "WEBP"
	case "image/heic", "image/heif":
		return ftypBrand(head, "heic", "heix", "mif1", "msf1", "heif")
	case "video/mp4", "video/quicktime", "video/3gpp":
		return ftypBrand(head)
	case "video/webm":
		return bytes.HasPrefix(head, []byte{0x1A, 0x45, 0xDF, 0xA3})
	}
	return false
}

// ftypBrand checks for an ISO base media "ftyp" box; with brands, the major brand must be one of them.
func ftypBrand(head []byte, brands ...string) bool {
	if len(head) < 12 || string(head[4:8]) != "ftyp" {
		return false
	}
	if len(brands) == 0 {
		return true
	}
	for _, b := range brands {
		if string(head[8:12]) == b {
			return true
		}
	}
	return false
}
