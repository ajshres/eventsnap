package uploads

// ExtFor returns the file extension (no dot) for a content type, or "" if unknown.
func ExtFor(contentType string) string {
	return extByType[contentType]
}

var extByType = map[string]string{
	"image/jpeg": "jpg", "image/png": "png", "image/webp": "webp", "image/heic": "heic", "image/heif": "heic",
	"video/mp4": "mp4", "video/quicktime": "mov", "video/webm": "webm", "video/3gpp": "3gp",
}
