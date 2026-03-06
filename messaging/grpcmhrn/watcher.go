package grpcmhrn

import (
	"fmt"
	"sync"

	grpcmhrnv1 "github.com/berkaroad/squat-contrib/messaging/grpcmhrn/v1"
	"github.com/berkaroad/squat/messaging"
	"google.golang.org/grpc"
)

var _ messaging.MessageHandleResultWatcher = (*GrpcMessageHandleResultWatcher)(nil)

type GrpcMessageHandleResultWatcher struct {
	resultMapper sync.Map
}

func (watcher *GrpcMessageHandleResultWatcher) Watch(messageID string, resultProvider string) messaging.MessageHandleResultWatchItem {
	resultCh := make(chan messaging.MessageHandleResult, 1)
	key := fmt.Sprintf("%s:%s", messageID, resultProvider)
	watcher.resultMapper.Store(key, resultCh)
	return &watchResult{
		resultCh: resultCh,
		unwatch: func() {
			watcher.resultMapper.Delete(key)
		},
	}
}

func (watcher *GrpcMessageHandleResultWatcher) Receive(messageID string, resultProvider string, result messaging.MessageHandleResult) {
	key := fmt.Sprintf("%s:%s", messageID, resultProvider)
	if val, ok := watcher.resultMapper.LoadAndDelete(key); ok {
		writeResultCh := val.(chan messaging.MessageHandleResult)
		writeResultCh <- result
	}
}

func (watcher *GrpcMessageHandleResultWatcher) RegisterRpcServices(grpcServer *grpc.Server) {
	grpcmhrnv1.RegisterNotifierServiceServer(grpcServer, &notifierServiceServerV1{
		Watcher: watcher,
	})
}

var _ messaging.MessageHandleResultWatchItem = (*watchResult)(nil)

type watchResult struct {
	resultCh <-chan messaging.MessageHandleResult
	unwatch  func()
}

func (wr *watchResult) Result() <-chan messaging.MessageHandleResult {
	return wr.resultCh
}

func (wr *watchResult) Unwatch() {
	wr.unwatch()
}
