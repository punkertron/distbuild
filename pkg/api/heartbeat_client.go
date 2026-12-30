//go:build !solution

package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"go.uber.org/zap"
)

type HeartbeatClient struct {
	l        *zap.Logger
	endpoint string
}

func NewHeartbeatClient(l *zap.Logger, endpoint string) *HeartbeatClient {
	return &HeartbeatClient{
		l:        l,
		endpoint: endpoint,
	}
}

func (c *HeartbeatClient) Heartbeat(
	ctx context.Context,
	req *HeartbeatRequest,
) (*HeartbeatResponse, error) {
	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx,
		http.MethodPost,
		c.endpoint+"/heartbeat",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	c.l.Debug("sending heartbeat", zap.String("worker_id", req.WorkerID.String()))

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			c.l.Error("failed to read heartbeat error response", zap.Error(err))
			return nil, fmt.Errorf("heartbeat failed (%s): %w", resp.Status, err)
		}

		c.l.Error(
			"heartbeat request returned unsuccessful status",
			zap.Int("status_code", resp.StatusCode),
			zap.String("response_body", string(body)),
		)
		return nil, fmt.Errorf("heartbeat failed: %s: %s",
			resp.Status, strings.TrimSpace(string(body)))
	}

	var hbResp HeartbeatResponse
	if err = json.NewDecoder(resp.Body).Decode(&hbResp); err != nil {
		return nil, err
	}
	return &hbResp, nil
}
