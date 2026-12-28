package app

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/sbolen/homeward/internal/amazon"
)

// ManifestSchemaVersion identifies the portable archive manifest format.
const ManifestSchemaVersion = "1.0"

// Manifest is the portable, versioned description of the current archive.
type Manifest struct {
	SchemaVersion    string          `json:"schemaVersion"`
	Generator        string          `json:"generator"`
	GeneratorVersion string          `json:"generatorVersion"`
	GeneratedAt      time.Time       `json:"generatedAt"`
	Source           ManifestSource  `json:"source"`
	Archive          ManifestArchive `json:"archive"`
	Items            []ManifestItem  `json:"items"`
}

// ManifestSource identifies where the archived items came from without
// exposing account credentials or identifiers.
type ManifestSource struct {
	Provider    string `json:"provider"`
	Marketplace string `json:"marketplace,omitempty"`
}

// ManifestArchive summarizes the catalog at export time.
type ManifestArchive struct {
	ScannedAt        *time.Time `json:"scannedAt,omitempty"`
	TotalItems       int        `json:"totalItems"`
	TotalBytes       int64      `json:"totalBytes"`
	SavedItems       int        `json:"savedItems"`
	SavedBytes       int64      `json:"savedBytes"`
	MD5VerifiedItems int        `json:"md5VerifiedItems"`
	SizeOnlyItems    int        `json:"sizeOnlyItems"`
	PendingItems     int        `json:"pendingItems"`
	FailedItems      int        `json:"failedItems"`
	Complete         bool       `json:"complete"`
}

// ManifestChecksum is the digest reported by the source, when available.
type ManifestChecksum struct {
	Algorithm string `json:"algorithm"`
	Value     string `json:"value"`
}

// ManifestAlbumRef identifies an album in item metadata exports.
type ManifestAlbumRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ManifestItem is one catalog item and its local archive state.
type ManifestItem struct {
	RemoteID          string             `json:"remoteId"`
	Path              string             `json:"path"`
	Name              string             `json:"name"`
	MediaKind         string             `json:"mediaKind"`
	ContentType       string             `json:"contentType"`
	SizeBytes         int64              `json:"sizeBytes"`
	Checksum          *ManifestChecksum  `json:"checksum,omitempty"`
	VerificationLevel string             `json:"verificationLevel"`
	Description       string             `json:"description,omitempty"`
	Favorite          bool               `json:"favorite"`
	Folders           []string           `json:"folders"`
	Albums            []ManifestAlbumRef `json:"albums"`
	CapturedAt        string             `json:"capturedAt,omitempty"`
	UploadedAt        string             `json:"uploadedAt,omitempty"`
	Status            string             `json:"status"`
	CompletedAt       string             `json:"completedAt,omitempty"`
}

// Manifest builds the current manifest snapshot from the catalog.
func (a *App) Manifest(ctx context.Context) (Manifest, error) {
	summary, err := a.store.Summary(ctx)
	if err != nil {
		return Manifest{}, err
	}
	if !summary.Scanned {
		return Manifest{}, errConflict("Count the library before exporting a manifest.")
	}
	items, err := a.store.AllCatalogItems(ctx)
	if err != nil {
		return Manifest{}, err
	}
	itemMetadata, err := a.store.ItemMetadata(ctx)
	if err != nil {
		return Manifest{}, err
	}

	a.mu.RLock()
	marketplace := ""
	if a.session != nil {
		if site, ok := amazon.SiteByKey(a.session.Site); ok {
			marketplace = site.Host()
		}
	}
	a.mu.RUnlock()

	out := Manifest{
		SchemaVersion:    ManifestSchemaVersion,
		Generator:        "homeward",
		GeneratorVersion: a.cfg.Version,
		GeneratedAt:      time.Now().UTC(),
		Source:           ManifestSource{Provider: "amazon", Marketplace: marketplace},
		Archive: ManifestArchive{
			ScannedAt:        summary.ScannedAt,
			TotalItems:       summary.Total,
			TotalBytes:       summary.TotalBytes,
			SavedItems:       summary.DoneItems,
			SavedBytes:       summary.DoneBytes,
			MD5VerifiedItems: summary.MD5VerifiedItems,
			SizeOnlyItems:    summary.SizeOnlyItems,
			PendingItems:     summary.PendingItems,
			FailedItems:      summary.FailedItems,
			Complete:         summary.Complete,
		},
		Items: make([]ManifestItem, 0, len(items)),
	}
	for _, it := range items {
		mi := ManifestItem{
			RemoteID:          it.ID,
			Path:              it.LocalPath,
			Name:              it.Name,
			MediaKind:         it.MediaKind,
			ContentType:       it.ContentType,
			SizeBytes:         it.Size,
			VerificationLevel: it.VerificationLevel,
			Description:       it.Description,
			Favorite:          it.Favorite,
			Folders:           []string{},
			Albums:            []ManifestAlbumRef{},
			CapturedAt:        it.ContentDate,
			UploadedAt:        it.CreatedDate,
			Status:            it.Status,
		}
		if md, ok := itemMetadata[it.ID]; ok {
			mi.Folders = append(mi.Folders, md.Folders...)
			for _, ref := range md.Albums {
				mi.Albums = append(mi.Albums, ManifestAlbumRef{ID: ref.ID, Name: ref.Name})
			}
		}
		if it.MD5 != "" {
			mi.Checksum = &ManifestChecksum{Algorithm: "md5", Value: it.MD5}
		}
		if !it.CompletedAt.IsZero() {
			mi.CompletedAt = it.CompletedAt.UTC().Format(time.RFC3339)
		}
		out.Items = append(out.Items, mi)
	}
	return out, nil
}

// RenderJSON returns the indented JSON manifest.
func (m Manifest) RenderJSON() ([]byte, error) {
	return json.MarshalIndent(m, "", "  ")
}

// RenderCSV returns a flat CSV representation of the manifest items. The JSON
// manifest remains the authoritative document for metadata and schema version.
func (m Manifest) RenderCSV() ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	header := []string{
		"schema_version", "remote_id", "path", "original_name", "media_kind", "content_type",
		"size_bytes", "checksum_algorithm", "checksum_value", "verification_level",
		"description", "favorite", "folders", "albums",
		"captured_at", "uploaded_at", "status", "completed_at",
	}
	if err := w.Write(header); err != nil {
		return nil, err
	}
	for _, it := range m.Items {
		algorithm, value := "", ""
		if it.Checksum != nil {
			algorithm, value = it.Checksum.Algorithm, it.Checksum.Value
		}
		albumNames := make([]string, 0, len(it.Albums))
		for _, album := range it.Albums {
			albumNames = append(albumNames, album.Name)
		}
		row := []string{
			m.SchemaVersion, it.RemoteID, it.Path, it.Name, it.MediaKind, it.ContentType,
			strconv.FormatInt(it.SizeBytes, 10), algorithm, value, it.VerificationLevel,
			it.Description, strconv.FormatBool(it.Favorite), strings.Join(it.Folders, "; "), strings.Join(albumNames, "; "),
			it.CapturedAt, it.UploadedAt, it.Status, it.CompletedAt,
		}
		if err := w.Write(row); err != nil {
			return nil, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ExportManifest renders the manifest in json or csv form with its HTTP
// content type and download filename.
func (a *App) ExportManifest(ctx context.Context, format string) ([]byte, string, string, error) {
	m, err := a.Manifest(ctx)
	if err != nil {
		return nil, "", "", err
	}
	switch format {
	case "csv":
		data, err := m.RenderCSV()
		if err != nil {
			return nil, "", "", err
		}
		return data, "text/csv; charset=utf-8", "homeward-manifest.csv", nil
	case "json", "":
		data, err := m.RenderJSON()
		if err != nil {
			return nil, "", "", err
		}
		return data, "application/json; charset=utf-8", "homeward-manifest.json", nil
	default:
		return nil, "", "", errBadRequest("Unsupported manifest format. Use json or csv.")
	}
}
