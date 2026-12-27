package amazon

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"
)

const (
	searchPageSize  = 200
	windowThreshold = 4000
	minWindow       = time.Minute
	searchEpoch     = "2005-01-01T00:00:00.000Z"
)

// EnumerationStats summarizes a full-library inventory.
type EnumerationStats struct {
	TotalReported int      `json:"totalReported"`
	Found         int      `json:"found"`
	Windows       int      `json:"windows"`
	Warnings      []string `json:"warnings,omitempty"`
}

// SearchPage calls /drive/v1/search for one page of nodes.
func (c *Client) SearchPage(ctx context.Context, filter string, offset, limit int) (*SearchResponse, error) {
	if limit <= 0 || limit > searchPageSize {
		limit = searchPageSize
	}
	q := url.Values{}
	q.Set("asset", "ALL")
	q.Set("tempLink", "false")
	q.Set("resourceVersion", "V2")
	q.Set("ContentType", "JSON")
	q.Set("limit", fmt.Sprintf("%d", limit))
	q.Set("offset", fmt.Sprintf("%d", offset))
	q.Set("filters", filter)
	q.Set("lowResThumbnail", "true")
	q.Set("searchContext", "customer")
	q.Set("sort", "['createdDate ASC']")
	q.Set("timeZone", "UTC")

	body, err := c.apiGet(ctx, "/drive/v1/search", q)
	if err != nil {
		return nil, err
	}
	var resp SearchResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("Amazon returned an unexpected search response: %w", err)
	}
	return &resp, nil
}

func (c *Client) searchCount(ctx context.Context, filter string) (int, error) {
	resp, err := c.SearchPage(ctx, filter, 0, 1)
	if err != nil {
		return 0, err
	}
	return resp.Count, nil
}

// Enumerate lists every active photo and video in the signed-in account.
//
// Amazon's search endpoint returns at most 200 items per page and can become
// unreliable for very large result sets. The inventory therefore starts with
// wide upload-date windows and recursively splits any window that reports
// more than windowThreshold items, down to one-minute windows. That keeps
// deep pagination rare while still covering libraries with hundreds of
// thousands of items. All results are deduplicated by node id.
func (c *Client) Enumerate(ctx context.Context, progress func(found int, note string)) ([]Node, EnumerationStats, error) {
	stats := EnumerationStats{}
	seen := make(map[string]struct{})
	nodes := make([]Node, 0, 1024)

	addNodes := func(items []Node) {
		for _, n := range items {
			if n.ID == "" {
				continue
			}
			if n.Kind != "" && n.Kind != "FILE" {
				continue
			}
			if _, ok := seen[n.ID]; ok {
				continue
			}
			seen[n.ID] = struct{}{}
			nodes = append(nodes, n)
		}
		if progress != nil {
			progress(len(nodes), "")
		}
	}

	collectFilter := func(filter, label string) error {
		resp, err := c.SearchPage(ctx, filter, 0, searchPageSize)
		if err != nil {
			return err
		}
		items := append([]Node(nil), resp.Data...)
		target := resp.Count
		for page := 1; len(items) < target; page++ {
			if page > 500 {
				stats.Warnings = append(stats.Warnings, label+": stopped after 100,000 results")
				break
			}
			next, err := c.SearchPage(ctx, filter, page*searchPageSize, searchPageSize)
			if err != nil {
				return err
			}
			if next.Count > target {
				target = next.Count
			}
			if len(next.Data) == 0 {
				break
			}
			items = append(items, next.Data...)
		}
		if len(items) < target {
			stats.Warnings = append(stats.Warnings, fmt.Sprintf("%s: Amazon reported %d items but only %d were listed", label, target, len(items)))
		}
		addNodes(items)
		return nil
	}

	var walk func(start, end time.Time, depth int) error
	walk = func(start, end time.Time, depth int) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		filter := fmt.Sprintf(`%s AND createdDate:["%s" TO "%s"]`, photosFilter, formatSearchTime(start), formatSearchTime(end))
		first, err := c.SearchPage(ctx, filter, 0, searchPageSize)
		if err != nil {
			return err
		}

		span := end.Sub(start)
		if first.Count > c.windowThreshold && span > minWindow && depth < 32 {
			mid := start.Add(span / 2).Truncate(time.Second)
			if mid.After(start) && !mid.After(end) {
				if progress != nil {
					progress(len(nodes), fmt.Sprintf("Splitting %s into smaller date windows", start.UTC().Format("Jan 2006")))
				}
				if err := walk(start, mid.Add(-time.Millisecond), depth+1); err != nil {
					return err
				}
				return walk(mid, end, depth+1)
			}
		}

		items := append([]Node(nil), first.Data...)
		target := first.Count
		for page := 1; len(items) < target; page++ {
			if page > 500 {
				stats.Warnings = append(stats.Warnings, fmt.Sprintf("%s: stopped after 100,000 results in one window", start.UTC().Format("2006-01-02 15:04")))
				break
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			next, err := c.SearchPage(ctx, filter, page*searchPageSize, searchPageSize)
			if err != nil {
				return err
			}
			if next.Count > target {
				target = next.Count
			}
			if len(next.Data) == 0 {
				break
			}
			items = append(items, next.Data...)
		}
		stats.Windows++
		label := "library"
		if span < 48*time.Hour {
			label = start.UTC().Format("2006-01-02")
		}
		if len(items) < target {
			stats.Warnings = append(stats.Warnings, fmt.Sprintf("%s: Amazon reported %d items but only %d were listed", label, target, len(items)))
		}
		addNodes(items)
		return nil
	}

	end := time.Now().UTC().Truncate(time.Second)
	start, err := time.Parse(time.RFC3339, searchEpoch)
	if err != nil {
		return nil, stats, err
	}

	if progress != nil {
		progress(0, "Counting the library")
	}
	totalBefore, err := c.searchCount(ctx, photosFilter)
	if err != nil {
		return nil, stats, err
	}

	if err := collectFilter(fmt.Sprintf(`%s AND createdDate:[* TO "2004-12-31T23:59:59.999Z"]`, photosFilter), "before 2005"); err != nil {
		return nil, stats, err
	}
	if err := walk(start, end, 0); err != nil {
		return nil, stats, err
	}
	if err := collectFilter(fmt.Sprintf(`%s AND createdDate:["%s" TO *]`, photosFilter, formatSearchTime(end)), "after the scan start"); err != nil {
		return nil, stats, err
	}

	totalAfter, err := c.searchCount(ctx, photosFilter)
	if err != nil {
		return nil, stats, err
	}
	stats.TotalReported = totalAfter
	stats.Found = len(nodes)
	if len(nodes) < totalAfter {
		stats.Warnings = append(stats.Warnings, fmt.Sprintf("Amazon reported %d items in total, but %d were listed. The library may have hidden or changed items; scan again before treating the archive as complete.", totalAfter, len(nodes)))
	}
	if totalBefore != totalAfter {
		stats.Warnings = append(stats.Warnings, fmt.Sprintf("The library changed while it was being counted (%d → %d items). Scan again to capture the newest uploads.", totalBefore, totalAfter))
	}
	return nodes, stats, nil
}

func formatSearchTime(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05.000Z")
}
