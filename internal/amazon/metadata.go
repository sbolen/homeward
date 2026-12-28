package amazon

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

type nodesListResponse struct {
	Count int    `json:"count"`
	Data  []Node `json:"data"`
}

// listNodesFiltered pages through /drive/v1/nodes. Amazon caps offset+limit
// at 9999 on this endpoint, so larger collections are reported as a warning.
func (c *Client) listNodesFiltered(ctx context.Context, filter, label string) ([]Node, []string, error) {
	const maxWindow = 9999
	const pageSize = 200
	var out []Node
	var warnings []string
	seen := make(map[string]bool)
	offset, total := 0, 0
	for {
		limit := pageSize
		if offset+limit > maxWindow {
			limit = maxWindow - offset
		}
		if limit <= 0 {
			break
		}
		q := url.Values{}
		q.Set("filters", filter)
		q.Set("limit", strconv.Itoa(limit))
		q.Set("offset", strconv.Itoa(offset))
		q.Set("asset", "ALL")
		q.Set("tempLink", "false")
		q.Set("resourceVersion", "V2")
		q.Set("ContentType", "JSON")
		body, err := c.apiGet(ctx, "/drive/v1/nodes", q)
		if err != nil {
			return nil, warnings, err
		}
		var page nodesListResponse
		if err := json.Unmarshal(body, &page); err != nil {
			return nil, warnings, fmt.Errorf("Amazon returned an unexpected %s response: %w", label, err)
		}
		total = page.Count
		for _, n := range page.Data {
			if n.ID == "" || seen[n.ID] {
				continue
			}
			seen[n.ID] = true
			out = append(out, n)
		}
		offset += limit
		if len(page.Data) == 0 || offset >= total {
			break
		}
	}
	if total > maxWindow {
		warnings = append(warnings, fmt.Sprintf("Amazon reported %d %s; /nodes paging stops at %d, so some metadata may be incomplete.", total, label, maxWindow))
	}
	return out, warnings, nil
}

// ListFolders lists available folder nodes. Folder names and parent ids are
// used to reconstruct original folder membership without changing the archive
// layout.
func (c *Client) ListFolders(ctx context.Context) ([]Folder, []string, error) {
	nodes, warnings, err := c.listNodesFiltered(ctx, "kind:FOLDER AND status:AVAILABLE", "folders")
	if err != nil {
		return nil, warnings, err
	}
	folders := make([]Folder, 0, len(nodes))
	for _, n := range nodes {
		if n.IsRoot || strings.TrimSpace(n.Name) == "" {
			continue
		}
		folders = append(folders, Folder{ID: n.ID, Name: n.Name, Parents: append([]string(nil), n.Parents...)})
	}
	return folders, warnings, nil
}

// ListAlbums lists available VISUAL_COLLECTION album nodes and their ordered
// member node ids. The generic /nodes filter is tried first; regions or
// builds that reject it fall back to the owner-scoped listAlbums endpoint.
func (c *Client) ListAlbums(ctx context.Context) ([]Album, []string, error) {
	nodes, warnings, err := c.listNodesFiltered(ctx, "kind:VISUAL_COLLECTION AND status:AVAILABLE", "albums")
	if err != nil {
		if IsAuthError(err) || ctx.Err() != nil {
			return nil, warnings, err
		}
		legacyNodes, legacyWarnings, legacyErr := c.listAlbumsLegacy(ctx)
		if legacyErr != nil {
			if IsAuthError(legacyErr) || ctx.Err() != nil {
				return nil, warnings, legacyErr
			}
			return nil, append(warnings, fmt.Sprintf("Album metadata unavailable: %s", err.Error())), nil
		}
		nodes, warnings = legacyNodes, legacyWarnings
	}
	albums := make([]Album, 0, len(nodes))
	for _, n := range nodes {
		if n.ID == "" || (n.Kind != "" && n.Kind != "VISUAL_COLLECTION") {
			continue
		}
		ids, childWarnings, childErr := c.albumItemIDs(ctx, n.ID)
		if childErr != nil {
			if IsAuthError(childErr) || ctx.Err() != nil {
				return nil, warnings, childErr
			}
			warnings = append(warnings, fmt.Sprintf("Album %q could not be read: %s", n.Name, childErr.Error()))
		}
		warnings = append(warnings, childWarnings...)
		albums = append(albums, Album{
			ID:           n.ID,
			Name:         n.Name,
			Description:  n.Description,
			CreatedDate:  n.CreatedDate,
			ModifiedDate: n.ModifiedDate,
			ItemIDs:      ids,
		})
	}
	return albums, warnings, nil
}

// listAlbumsLegacy uses the owner-scoped listAlbums endpoint. Each entry may
// wrap the node in a nodeInfo object; direct node objects are also accepted.
func (c *Client) listAlbumsLegacy(ctx context.Context) ([]Node, []string, error) {
	if c.ownerID == "" {
		return nil, nil, fmt.Errorf("account owner id has not been resolved")
	}
	const pageSize = 200
	var out []Node
	seen := make(map[string]bool)
	offset, total := 0, 0
	for {
		q := url.Values{}
		q.Set("customerId", c.ownerID)
		q.Set("limit", strconv.Itoa(pageSize))
		q.Set("offset", strconv.Itoa(offset))
		q.Set("sort", `["modifiedDate DESC"]`)
		q.Set("resourceVersion", "V2")
		q.Set("ContentType", "JSON")
		body, err := c.apiGet(ctx, "/drive/v1/nodes/"+url.PathEscape(c.ownerID)+"/listAlbums", q)
		if err != nil {
			return nil, nil, err
		}
		var page struct {
			Count int               `json:"count"`
			Data  []json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(body, &page); err != nil {
			return nil, nil, fmt.Errorf("Amazon returned an unexpected album list response: %w", err)
		}
		total = page.Count
		for _, raw := range page.Data {
			var wrapped struct {
				NodeInfo *Node `json:"nodeInfo"`
			}
			var n Node
			if err := json.Unmarshal(raw, &wrapped); err == nil && wrapped.NodeInfo != nil && wrapped.NodeInfo.ID != "" {
				n = *wrapped.NodeInfo
			} else if err := json.Unmarshal(raw, &n); err != nil {
				continue
			}
			if n.ID == "" || seen[n.ID] {
				continue
			}
			seen[n.ID] = true
			out = append(out, n)
		}
		offset += len(page.Data)
		if len(page.Data) == 0 || offset >= total || offset > 100000 {
			break
		}
	}
	return out, nil, nil
}

func (c *Client) albumItemIDs(ctx context.Context, albumID string) ([]string, []string, error) {
	const pageSize = 200
	var ids []string
	var warnings []string
	seen := make(map[string]bool)
	offset, total := 0, 0
	for {
		q := url.Values{}
		q.Set("limit", strconv.Itoa(pageSize))
		q.Set("offset", strconv.Itoa(offset))
		q.Set("asset", "ALL")
		q.Set("tempLink", "false")
		q.Set("resourceVersion", "V2")
		q.Set("ContentType", "JSON")
		body, err := c.apiGet(ctx, "/drive/v1/nodes/"+url.PathEscape(albumID)+"/children", q)
		if err != nil {
			return ids, warnings, err
		}
		var page nodesListResponse
		if err := json.Unmarshal(body, &page); err != nil {
			return ids, warnings, fmt.Errorf("Amazon returned an unexpected album children response: %w", err)
		}
		total = page.Count
		for _, n := range page.Data {
			if n.ID == "" || n.Kind == "FOLDER" || seen[n.ID] {
				continue
			}
			seen[n.ID] = true
			ids = append(ids, n.ID)
		}
		offset += len(page.Data)
		if len(page.Data) == 0 || offset >= total {
			break
		}
		if offset > 200000 {
			warnings = append(warnings, fmt.Sprintf("Album %s has more than 200,000 children; remaining members were skipped.", albumID))
			break
		}
	}
	return ids, warnings, nil
}

// LoadLibraryMetadata collects optional folder and album metadata. Auth and
// cancellation errors are fatal; other failures become scan warnings so the
// media inventory is still saved.
func (c *Client) LoadLibraryMetadata(ctx context.Context) (LibraryMetadata, []string, error) {
	var out LibraryMetadata
	var warnings []string

	folders, folderWarnings, err := c.ListFolders(ctx)
	if err != nil {
		if IsAuthError(err) || ctx.Err() != nil {
			return out, warnings, err
		}
		warnings = append(warnings, "Folder metadata unavailable: "+err.Error())
	} else {
		out.Folders = folders
		warnings = append(warnings, folderWarnings...)
	}

	albums, albumWarnings, err := c.ListAlbums(ctx)
	if err != nil {
		if IsAuthError(err) || ctx.Err() != nil {
			return out, warnings, err
		}
		warnings = append(warnings, "Album metadata unavailable: "+err.Error())
	} else {
		out.Albums = albums
		warnings = append(warnings, albumWarnings...)
	}
	return out, warnings, nil
}
