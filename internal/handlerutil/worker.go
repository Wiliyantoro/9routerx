package handlerutil

import (
	"fmt"
	"runtime/debug"

	"github.com/yanstd888/9routerx/internal/log"
)

// RecoverWorker is deferred inside a worker goroutine: it turns a panic into a
// logged error instead of letting it crash the whole gateway (CCE-06). The
// Chi recoverer only covers the handler goroutine; every `go func` running
// provider/executor/dashboard code needs its own recover.
func RecoverWorker(label string) {
	if r := recover(); r != nil {
		log.Error("worker", "worker panic recovered", "worker", label, "panic", fmt.Sprint(r), "stack", string(debug.Stack()))
	}
}
