package httputil

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

// CheckResponse leaves successful responses untouched and reads at most 4 KiB
// of an error response. The caller must close resp.Body in either case.
func CheckResponse(resp *http.Response) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if err != nil {
		return fmt.Errorf("%s: read error response: %w", resp.Status, err)
	}
	if message := strings.TrimSpace(string(body)); message != "" {
		return fmt.Errorf("%s: %s", resp.Status, message)
	}
	return fmt.Errorf("%s", resp.Status)
}
