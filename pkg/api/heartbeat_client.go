//go:build !solution

package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"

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

	if err := checkResponse(c.l, resp, "heartbeat"); err != nil {
		return nil, err
	}

	var hbResp HeartbeatResponse
	if err = json.NewDecoder(resp.Body).Decode(&hbResp); err != nil {
		return nil, err
	}
	return &hbResp, nil
}
