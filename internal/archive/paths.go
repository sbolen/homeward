// Package archive holds filesystem layout and verification helpers for the
// local photo archive.
package archive

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// PathInput is the metadata needed to choose an archive path for one node.
type PathInput struct {
	ID          string
	Name        string
	ContentDate string
	CreatedDate string
}

// AssignPaths chooses deterministic relative archive paths for a batch of
// nodes. Files are grouped as YYYY/MM/<original name>. When two files would
// land on the same path, both receive a short node-id suffix.
func AssignPaths(inputs []PathInput) []string {
	type candidate struct {
		folder string
		name   string
		ext    string
		base   string
	}
	cands := make([]candidate, len(inputs))
	counts := make(map[string]int)
	for i, in := range inputs {
		folder := dateFolder(in.ContentDate, in.CreatedDate)
		safe := sanitizeFilename(in.Name, in.ID)
		ext := filepath.Ext(safe)
		base := strings.TrimSuffix(safe, ext)
		key := folder + "/" + safe
		counts[key]++
		cands[i] = candidate{folder: folder, name: safe, ext: ext, base: base}
	}

	out := make([]string, len(inputs))
	for i, in := range inputs {
		c := cands[i]
		key := c.folder + "/" + c.name
		name := c.name
		if counts[key] > 1 {
			short := ShortID(in.ID)
			name = c.base + "__" + short + c.ext
			// Extremely unlikely, but avoid a collision between two short ids.
			for j := 0; j < i; j++ {
				if out[j] == c.folder+"/"+name {
					name = c.base + "__" + in.ID + c.ext
					break
				}
			}
		}
		if name == "" || name == "." || name == ".." {
			name = "file-" + ShortID(in.ID)
		}
		out[i] = c.folder + "/" + name
	}
	return out
}

// ShortID returns a filesystem-safe short form of a node id.
func ShortID(id string) string {
	clean := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			return r
		}
		return '_'
	}, id)
	if clean == "" {
		return "file"
	}
	if len(clean) > 8 {
		clean = clean[:8]
	}
	return clean
}

// dateFolder converts a capture or upload date into YYYY/MM.
func dateFolder(contentDate, createdDate string) string {
	for _, raw := range []string{contentDate, createdDate} {
		s := strings.TrimSpace(raw)
		if len(s) < 7 {
			continue
		}
		year, month := s[0:4], s[4:7]
		if !digits(year) || month[0] != '-' || !digits(month[1:3]) {
			// Also accept YYYY-MM-DD with a different separator after the month.
			continue
		}
		m := month[1] - '0'
		m2 := month[2] - '0'
		if m < 0 || m > 9 || m*10+m2 < 1 || m*10+m2 > 12 {
			continue
		}
		return year + "/" + month[1:3]
	}
	return "unknown"
}

func digits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return s != ""
}

// sanitizeFilename removes characters that are unsafe or troublesome on
// common filesystems while keeping the name recognizable.
func sanitizeFilename(name, id string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "file-" + ShortID(id)
	}
	name = strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r == ':' || r == '*' || r == '?' || r == '"' || r == '<' || r == '>' || r == '|' || r == 0 || unicode.IsControl(r) {
			return '_'
		}
		return r
	}, name)
	name = strings.Trim(name, " .")
	if name == "" {
		return "file-" + ShortID(id)
	}

	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	if utf8.RuneCountInString(ext) > 24 {
		base = name
		ext = ""
	}
	maxBase := 150 - len(ext)
	if len(base) > maxBase {
		base = truncateBytes(base, maxBase)
	}
	base = strings.TrimRight(base, " .")
	if base == "" {
		base = "file-" + ShortID(id)
	}
	if isReservedWindowsName(base) {
		base = "_" + base
	}
	return base + ext
}

func truncateBytes(s string, max int) string {
	if len(s) <= max {
		return s
	}
	for max > 0 && !utf8.RuneStart(s[max]) {
		max--
	}
	return s[:max]
}

func isReservedWindowsName(base string) bool {
	u := strings.ToUpper(strings.TrimSpace(base))
	switch u {
	case "CON", "PRN", "AUX", "NUL":
		return true
	}
	if len(u) == 4 && (strings.HasPrefix(u, "COM") || strings.HasPrefix(u, "LPT")) && u[3] >= '1' && u[3] <= '9' {
		return true
	}
	return false
}

// Resolve joins a relative archive path to the archive root and rejects any
// path that would escape the root.
func Resolve(root, rel string) (string, error) {
	cleanRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	cleanRel := filepath.Clean(filepath.FromSlash(rel))
	if filepath.IsAbs(cleanRel) || cleanRel == "." || cleanRel == ".." || strings.HasPrefix(cleanRel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("unsafe archive path %q", rel)
	}
	full := filepath.Join(cleanRoot, cleanRel)
	relCheck, err := filepath.Rel(cleanRoot, full)
	if err != nil || relCheck == ".." || strings.HasPrefix(relCheck, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("unsafe archive path %q", rel)
	}
	return full, nil
}

// AlternativePath returns a sibling path such as "IMG (2).jpg" for when a
// different local file already occupies the intended destination.
func AlternativePath(rel string, n int) string {
	if n < 2 {
		return rel
	}
	ext := filepath.Ext(rel)
	base := strings.TrimSuffix(rel, ext)
	return fmt.Sprintf("%s (%d)%s", base, n, ext)
}

// MD5File hashes a file on disk.
func MD5File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := md5.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// HumanBytes formats a byte count for log messages.
func HumanBytes(n int64) string {
	const unit = 1000
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit && exp < 5; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "kMGTPE"[exp])
}
