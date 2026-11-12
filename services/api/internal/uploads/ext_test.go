package uploads_test

import (
	"testing"

	"eventsnap/api/internal/uploads"
)

func TestExtForMapsContentTypesToFileExtensions(t *testing.T) {
	for ct, want := range map[string]string{
		"image/jpeg": "jpg", "image/png": "png", "image/webp": "webp",
		"image/heic": "heic", "image/heif": "heic",
		"video/mp4": "mp4", "video/quicktime": "mov", "video/webm": "webm", "video/3gpp": "3gp",
		"application/pdf": "", "": "",
	} {
		if got := uploads.ExtFor(ct); got != want {
			t.Errorf("ExtFor(%q) = %q, want %q", ct, got, want)
		}
	}
}
