//go:build !solution

package client

import (
	"context"

	"github.com/punkertron/distbuild/pkg/build"
	"go.uber.org/zap"
)

type Client struct{}

func NewClient(
	l *zap.Logger,
	apiEndpoint string,
	sourceDir string,
) *Client {
	panic("implement me")
}

type BuildListener interface {
	OnJobStdout(jobID build.ID, stdout []byte) error
	OnJobStderr(jobID build.ID, stderr []byte) error

	OnJobFinished(jobID build.ID) error
	OnJobFailed(jobID build.ID, code int, errorStr string) error
}

func (c *Client) Build(ctx context.Context, graph build.Graph, lsn BuildListener) error {
	panic("implement me")
}
