//go:build !solution

package artifact

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/punkertron/distbuild/pkg/build"
	"github.com/punkertron/distbuild/pkg/tarstream"
)

// Download artifact from remote cache into local cache.
func Download(ctx context.Context, endpoint string, c *Cache, artifactID build.ID) error {
	buildIDStr := artifactID.String()

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint+"/artifact?id="+buildIDStr,
		nil,
	)
	if err != nil {
		return err
	}

	req.Header.Set("Accept", "application/x-tar")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if err != nil {
			return fmt.Errorf("download artifact %s (%s): %w", buildIDStr, resp.Status, err)
		}
		if message := strings.TrimSpace(string(body)); message != "" {
			return fmt.Errorf("download artifact %s: %s: %s", buildIDStr, resp.Status, message)
		}
		return fmt.Errorf("download artifact %s: %s", buildIDStr, resp.Status)
	}

	path, commit, abort, err := c.Create(artifactID)
	if err != nil {
		return err
	}

	err = tarstream.Receive(path, resp.Body)
	if err != nil {
		abort()
		return err
	}

	return commit()
}
