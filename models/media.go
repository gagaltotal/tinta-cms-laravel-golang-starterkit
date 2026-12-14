package models

import "time"

// MediaDisk is the storage disk that holds uploads. Its files are served from
// MediaURLPrefix.
const (
	MediaDisk      = "public"
	MediaURLPrefix = "/storage/"
)

// Media is an uploaded image.
type Media struct {
	ID           int64     `json:"id"`
	UserID       *int64    `json:"user_id"`
	Path         string    `json:"-"`
	OriginalName string    `json:"original_name"`
	MimeType     string    `json:"mime_type"`
	Size         int64     `json:"size"`
	Width        *int      `json:"width"`
	Height       *int      `json:"height"`
	AltText      *string   `json:"alt_text"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Uploader *User `json:"-" model:"belongs_to,foreign_key=user_id"`
}

// TableName keeps the table name "media", which is already a plural.
func (Media) TableName() string { return "media" }

// URL is the public address of the file.
func (m Media) URL() string { return MediaURLPrefix + m.Path }
