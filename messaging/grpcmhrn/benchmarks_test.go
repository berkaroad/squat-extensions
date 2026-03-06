package grpcmhrn

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/berkaroad/squat/commanding"
	"github.com/berkaroad/squat/messaging"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func BenchmarkNotifier(b *testing.B) {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: false,
		Level:     slog.LevelWarn,
	})))
	watcher := &GrpcMessageHandleResultWatcher{}
	notifier := &GrpcMessageHandleResultNotifier{
		Opts: []grpc.DialOption{
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		},
	}

	if b.N == 1 {
		// skip warmup
		return
	}

	// start server
	os.Remove("/tmp/grpcmhrn.sock")
	time.Sleep(time.Second)
	lis, err := net.Listen("unix", "/tmp/grpcmhrn.sock")
	if err != nil {
		slog.Error(fmt.Sprintf("failed to listen: %v", err))
		return
	}
	s := grpc.NewServer()
	watcher.RegisterRpcServices(s)

	go func() {
		slog.Info(fmt.Sprintf("server listening at %v", lis.Addr()))
		if err := s.Serve(lis); err != nil {
			slog.Error(fmt.Sprintf("failed to serve: %v", err))
		}
	}()
	time.Sleep(time.Second)

	b.ResetTimer()
	wg := &sync.WaitGroup{}
	for i := 0; i < b.N; i++ {
		wg.Add(1)
		messageID := fmt.Sprintf("command-%d", i)
		go func(messageID string) {
			defer wg.Done()

			select {
			// watch command until it is handled
			case result := <-watcher.Watch(messageID, commanding.CommandHandleResultProvider).Result():
				slog.Info(fmt.Sprintf("command '%s' watched", messageID),
					slog.Any("err", result.Err),
					slog.Any("extensions", result.Extensions))
			case <-time.After(time.Second * 3):
				slog.Warn(fmt.Sprintf("watch timeout for command '%s'", messageID))
			}
		}(messageID)

		// notify command handled
		notifier.Notify("unix:///tmp/grpcmhrn.sock", messageID, commanding.CommandHandleResultProvider, messaging.MessageHandleResult{
			Err:        errors.New("something error occurred"),
			Extensions: map[string]string{"f1": "field1", "f2": "field2"},
		})
	}
	wg.Wait()
	notifier.Close()
	os.Remove("/tmp/grpcmhrn.sock")
}
