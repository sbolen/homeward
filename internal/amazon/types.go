package amazon

import (
	"strings"
)

// Node is the subset of an Amazon Photos file node the archiver needs.
type Node struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Kind              string `json:"kind"`
	CreatedDate       string `json:"createdDate"`
	ModifiedDate      string `json:"modifiedDate"`
	ContentProperties struct {
		ContentType string `json:"contentType"`
		Size        int64  `json:"size"`
		MD5         string `json:"md5"`
		ContentDate string `json:"contentDate"`
		Extension   string `json:"extension"`
	} `json:"contentProperties"`
}

// MediaKind classifies a node as photo, video, or other.
func (n Node) MediaKind() string {
	ct := strings.ToLower(n.ContentProperties.ContentType)
	switch {
	case strings.HasPrefix(ct, "image/"):
		return "photo"
	case strings.HasPrefix(ct, "video/"):
		return "video"
	default:
		// Some nodes omit contentType; fall back to the extension.
		ext := strings.ToLower(strings.TrimPrefix(n.ContentProperties.Extension, "."))
		if ext == "" {
			if i := strings.LastIndex(n.Name, "."); i >= 0 {
				ext = strings.ToLower(n.Name[i+1:])
			}
		}
		switch ext {
		case "jpg", "jpeg", "png", "gif", "webp", "heic", "heif", "tif", "tiff", "bmp", "raw", "dng", "cr2", "cr3", "nef", "arw", "raf", "rw2", "orf":
			return "photo"
		case "mp4", "mov", "m4v", "avi", "mkv", "webm", "3gp", "mts", "m2ts", "mpg", "mpeg", "wmv", "flv":
			return "video"
		default:
			return "other"
		}
	}
}

// SearchResponse is the payload returned by /drive/v1/search.
type SearchResponse struct {
	Count int    `json:"count"`
	Data  []Node `json:"data"`
}
