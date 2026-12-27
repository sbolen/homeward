package amazon

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// OpenDownload opens the original content stream for a node. If offset is
// greater than zero it asks Amazon for the remainder of the file with an HTTP
// Range request. The caller must close the returned response body.
func (c *Client) OpenDownload(ctx context.Context, nodeID string, offset int64) (*http.Response, error) {
	if c.ownerID == "" {
		return nil, errors.New("account owner id has not been resolved")
	}
	u := fmt.Sprintf("%s/v2/download/signed/%s?ownerId=%s", c.downloadBase, url.PathEscape(nodeID), url.QueryEscape(c.ownerID))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "*/*")
	req.Header.Set("x-amzn-sessionid", c.cookies["session-id"])
	req.Header.Set("x-amz-clouddrive-appid", c.appID)
	req.Header.Set("x-requested-with", "XMLHttpRequest")
	req.Header.Set("Cookie", CookieHeader(c.cookies))
	if offset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}

	resp, err := c.downloadHTTP.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusPartialContent {
		return resp, nil
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
	resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return nil, &AuthError{}
	}
	return nil, &HTTPError{Status: resp.StatusCode, Body: truncateString(strings.TrimSpace(string(body)), maxErrorBody), URL: redactURL(u)}
}
