package grpcmhrn

import (
	"context"
	"errors"

	grpcmhrnv1 "github.com/berkaroad/squat-contrib/messaging/grpcmhrn/v1"
	"github.com/berkaroad/squat/messaging"
)

type notifierServiceServerV1 struct {
	Watcher *GrpcMessageHandleResultWatcher

	grpcmhrnv1.UnimplementedNotifierServiceServer
}

func (svc *notifierServiceServerV1) Notify(ctx context.Context, r *grpcmhrnv1.NotifyRequest) (*grpcmhrnv1.NotifyResponse, error) {
	var err error
	if r.Result.Err != "" {
		err = errors.New(r.Result.Err)
	}
	svc.Watcher.Receive(r.MessageId, r.ResultProvider, messaging.MessageHandleResult{
		Err:        err,
		Extensions: r.Result.Extensions,
	})

	return &grpcmhrnv1.NotifyResponse{}, nil
}
