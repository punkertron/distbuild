//go:build !solution

package worker

import (
	"context"
	"net/http"

	"github.com/punkertron/distbuild/pkg/api"
	"github.com/punkertron/distbuild/pkg/artifact"
	"github.com/punkertron/distbuild/pkg/filecache"
	"go.uber.org/zap"
)

type Worker struct{}

func New(
	workerID api.WorkerID,
	coordinatorEndpoint string,
	log *zap.Logger,
	fileCache *filecache.Cache,
	artifacts *artifact.Cache,
) *Worker {
	panic("implement me")
}

func (w *Worker) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	panic("implement me")
}

func (w *Worker) Run(ctx context.Context) error {
	panic("implement me")
}
