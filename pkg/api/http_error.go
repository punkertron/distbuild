//go:build !solution

package api

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"go.uber.org/zap"
)

func checkResponse(l *zap.Logger, resp *http.Response, action string) error {
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			l.Error("failed to read "+action+" error response", zap.Error(err))
			return fmt.Errorf("%s failed (%s): %w", action, resp.Status, err)
		}

		l.Error(
			action+" request returned unsuccessful status",
			zap.Int("status_code", resp.StatusCode),
			zap.String("response_body", string(body)),
		)
		return fmt.Errorf("%s failed: %s: %s",
			action, resp.Status, strings.TrimSpace(string(body)))
	}
	return nil
}
