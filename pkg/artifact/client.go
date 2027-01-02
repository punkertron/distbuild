//go:build !solution

package artifact

import (
	"context"
	"fmt"
	"net/http"

	"github.com/punkertron/distbuild/internal/httputil"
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

	if err := httputil.CheckResponse(resp); err != nil {
		return fmt.Errorf("download artifact %s: %w", buildIDStr, err)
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
