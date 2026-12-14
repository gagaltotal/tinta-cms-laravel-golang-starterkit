package actions

import (
	"context"
	"errors"
	"image"
	_ "image/gif"  // register decoders for image.DecodeConfig
	_ "image/jpeg" // register decoders for image.DecodeConfig
	_ "image/png"  // register decoders for image.DecodeConfig
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

// maxPixels guards against images that are tiny to upload and huge to display.
const maxPixels = 60_000_000

// ErrImageTooLarge is returned for an image with too many pixels.
var ErrImageTooLarge = errors.New("image has too many pixels")

// StoreImage saves an uploaded image under uploads/YYYY/MM on the public disk
// and records it in the media library. The upload must already have passed the
// image validation rules, which check the file's content, not its name.
func StoreImage(r *web.Request, upload *web.Upload, uploader *models.User, alt string) (models.Media, error) {
	var media models.Media

	width, height := dimensions(upload)
	if width*height > maxPixels {
		return media, ErrImageTooLarge
	}

	now := date.Now(r)
	disk := storage.Use(models.MediaDisk)
	path, err := upload.Store(r, disk, "uploads/"+now.Format("2006/01"))
	if err != nil {
		return media, err
	}

	media = models.Media{
		UserID:       &uploader.ID,
		Path:         path,
		OriginalName: sanitizeName(upload.Name),
		MimeType:     upload.ContentType(),
		Size:         upload.Size,
		AltText:      nilIfEmpty(strings.TrimSpace(alt)),
	}
	if width > 0 && height > 0 {
		media.Width, media.Height = &width, &height
	}

	if err := model.Create(r, &media); err != nil {
		_ = disk.Delete(r, path)

		return models.Media{}, err
	}

	return media, nil
}

// DeleteMedia removes the file and its row.
func DeleteMedia(ctx context.Context, media *models.Media) error {
	if err := model.Delete(ctx, media); err != nil {
		return err
	}

	return storage.Use(models.MediaDisk).Delete(ctx, media.Path)
}

// dimensions reads the pixel size from the file header without decoding the
// pixels. Formats the standard library can't read (WebP) report zero.
func dimensions(upload *web.Upload) (int, int) {
	file, err := upload.Open()
	if err != nil {
		return 0, 0
	}
	defer file.Close()

	config, _, err := image.DecodeConfig(file)
	if err != nil {
		return 0, 0
	}

	return config.Width, config.Height
}

// sanitizeName keeps a display name for the file: no path, no control
// characters, and a bounded length. It is never used as a path on disk.
func sanitizeName(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	if i := strings.LastIndex(name, "/"); i >= 0 {
		name = name[i+1:]
	}
	name = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}

		return r
	}, name)
	name = strings.TrimSpace(name)
	if name == "" {
		name = "gambar"
	}

	return limitRunes(name, 150)
}
