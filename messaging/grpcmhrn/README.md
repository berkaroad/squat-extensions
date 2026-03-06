# grpcmhrn

Grpc impletement for `github.com/berkaroad/squat/messaging.MessagingHandlerResultNotifier`.

## Usage

```go
import (
    "fmt"
		"log/slog"
		"net"
		"os"
		"github.com/berkaroad/squat/messaging"
		"github.com/berkaroad/squat/commanding"
		"github.com/squat-contrib/messaging/grpcmhrn"
		"google.golang.org/grpc"
)

func main() {
	watcher := &grpcmhrn.GrpcMessageHandleResultWatcher
	lis, err := net.Listen("tcp", ":50051") // 监听端口50051上的TCP连接
	if err != nil {
		slog.Error(fmt.Sprintf("failed to listen: %v", err))
		return
	}
	s := grpc.NewServer()   
	watcher.RegisterRpcServices(s)
	go func(watcher messaging.MessageHandleResultWatcher) {
		// watch command 'command-1' until it is handled
		result := <-watcher.Watch("command-1", commanding.CommandHandleResultProvider).Result()
		slog.Info(fmt.Sprintf("command '%s' watched", "command-1"),
			slog.Any("err", result.Err),
			slog.Any("extensions", result.Extensions))
	}(watcher)
	
	notifier := &grpcmhrn.GrpcMessageHandleResultNotifier{}
	go func(notifier messaging.MessageHandleResultNotifier) {
		// notify command 'command-1' handled
		notifier.Notify("localhost:50051", "command-1", commanding.CommandHandleResultProvider, messaging.MessageHandleResult{
			Err:        errors.New("something error occurred"),
			Extensions: map[string]string{"f1": "field1", "f2": "field2"},
		})
	}(notifier)
	
	// start server
	slog.Info(fmt.Sprintf("server listening at %v", lis.Addr()))
	if err := s.Serve(lis); err != nil {
		slog.Error(fmt.Sprintf("failed to serve: %v", err))
		return
	}
}
```
