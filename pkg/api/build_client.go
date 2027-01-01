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

	"github.com/punkertron/distbuild/pkg/build"
	"go.uber.org/zap"
)

type BuildClient struct {
	l        *zap.Logger
	endpoint string
}

type statusReader struct {
	body    io.ReadCloser
	decoder *json.Decoder
}

func (s *statusReader) Close() error {
	return s.body.Close()
}

func (s *statusReader) Next() (*StatusUpdate, error) {
	var update StatusUpdate
	if err := s.decoder.Decode(&update); err != nil {
		return nil, err
	}
	return &update, nil
}

func NewBuildClient(l *zap.Logger, endpoint string) *BuildClient {
	return &BuildClient{
		l:        l,
		endpoint: endpoint,
	}
}

func (c *BuildClient) StartBuild(
	ctx context.Context,
	request *BuildRequest,
) (*BuildStarted, StatusReader, error) {
	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint+"/build", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	c.l.Debug("start build")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, nil, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)

		if err != nil {
			c.l.Error("failed to read start build error response", zap.Error(err))
			return nil, nil, fmt.Errorf("start build failed (%s): %w", resp.Status, err)
		}

		c.l.Error(
			"start build request returned unsuccessful status",
			zap.Int("status_code", resp.StatusCode),
			zap.String("response_body", string(body)),
		)
		return nil, nil, fmt.Errorf("start build failed: %s: %s",
			resp.Status, strings.TrimSpace(string(body)))
	}

	decoder := json.NewDecoder(resp.Body)

	var bs BuildStarted
	if err := decoder.Decode(&bs); err != nil {
		resp.Body.Close()
		return nil, nil, err
	}

	sr := statusReader{
		body:    resp.Body,
		decoder: decoder,
	}
	return &bs, &sr, nil
}

func (c *BuildClient) SignalBuild(
	ctx context.Context,
	buildID build.ID,
	signal *SignalRequest,
) (*SignalResponse, error) {
	jsonData, err := json.Marshal(signal)
	if err != nil {
		return nil, err
	}

	buildIDStr := buildID.String()
	httpReq, err := http.NewRequestWithContext(ctx,
		http.MethodPost,
		c.endpoint+"/signal?build_id="+buildIDStr,
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	c.l.Debug("sending signal", zap.String("buildID", buildIDStr))
	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			c.l.Error("failed to read signal error response", zap.Error(err))
			return nil, fmt.Errorf("signal failed (%s): %w", resp.Status, err)
		}

		c.l.Error(
			"signal request returned unsuccessful status",
			zap.Int("status_code", resp.StatusCode),
			zap.String("response_body", string(body)),
		)
		return nil, fmt.Errorf("signal failed: %s: %s",
			resp.Status, strings.TrimSpace(string(body)))
	}

	var signalResp SignalResponse
	if err = json.NewDecoder(resp.Body).Decode(&signalResp); err != nil {
		return nil, err
	}
	return &signalResp, nil
}
