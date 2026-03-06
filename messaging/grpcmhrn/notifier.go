package grpcmhrn

import (
	"context"
	"log/slog"
	"sync"
	"time"

	grpcmhrnv1 "github.com/berkaroad/squat-contrib/messaging/grpcmhrn/v1"
	"github.com/berkaroad/squat/messaging"
	"github.com/berkaroad/squat/utilities/retrying"
	"google.golang.org/grpc"
)

var _ messaging.MessageHandleResultNotifier = (*GrpcMessageHandleResultNotifier)(nil)

type GrpcMessageHandleResultNotifier struct {
	MaxRetryCount int
	Opts          []grpc.DialOption

	conns  sync.Map
	locker sync.Mutex
}

func (notifier *GrpcMessageHandleResultNotifier) Notify(endpoint string, messageID string, resultProvider string, result messaging.MessageHandleResult) {
	if endpoint == "" {
		slog.Error("param 'endpoint' is empty")
		return
	}

	maxRetryCount := notifier.MaxRetryCount
	if maxRetryCount < 1 {
		maxRetryCount = 3
	}

	if _, ok := notifier.conns.Load(endpoint); !ok {
		notifier.locker.Lock()
		defer notifier.locker.Unlock()
		conn, err := grpc.NewClient(endpoint, notifier.Opts...)
		if err != nil {
			slog.Error("failed to create grpc client",
				slog.String("endpoint", endpoint),
				slog.String("err", err.Error()))
			return
		}
		notifier.conns.Store(endpoint, conn)
	}

	val, _ := notifier.conns.Load(endpoint)
	conn := val.(*grpc.ClientConn)
	client := grpcmhrnv1.NewNotifierServiceClient(conn)
	var errStr string
	if result.Err != nil {
		errStr = result.Err.Error()
	}

	retrying.Retry(func() error {
		_, err := client.Notify(context.TODO(), &grpcmhrnv1.NotifyRequest{
			MessageId:      messageID,
			ResultProvider: resultProvider,
			Result: &grpcmhrnv1.MessageHandleResult{
				Err:        errStr,
				Extensions: result.Extensions,
			},
		})
		return err
	}, time.Second, func(retryCount int, err error) bool {
		if retryCount == maxRetryCount {
			slog.Error("failed to notify",
				slog.String("endpoint", endpoint),
				slog.String("err", err.Error()))
		}
		return true
	}, maxRetryCount)
}

func (notifier *GrpcMessageHandleResultNotifier) Close() {
	notifier.conns.Range(func(key, value any) bool {
		value.(*grpc.ClientConn).Close()
		return true
	})
}
