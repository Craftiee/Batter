package oracle

import (
	"fmt"
	"net/http"
)

// HostGuard reports whether a request to host (host[:port]) is permitted. It is
// the oracle layer's blast-radius control: oracles send real, active requests,
// so an out-of-scope host must be refused before anything leaves the process —
// defense in depth even though candidates come from in-scope findings.
type HostGuard func(host string) error

// guardedDoer wraps an HTTPDoer and refuses any request whose host the guard
// rejects. A refused request never touches the network.
type guardedDoer struct {
	inner HTTPDoer
	guard HostGuard
}

func (g guardedDoer) Do(req *http.Request) (*http.Response, error) {
	if g.guard != nil {
		if err := g.guard(req.URL.Host); err != nil {
			return nil, fmt.Errorf("oracle scope guard: %w", err)
		}
	}
	return g.inner.Do(req)
}

// Guarded wraps doer so every probe request is scope-checked. A nil guard or
// nil doer returns the input unchanged, so callers can wrap unconditionally.
func Guarded(doer HTTPDoer, guard HostGuard) HTTPDoer {
	if doer == nil || guard == nil {
		return doer
	}
	return guardedDoer{inner: doer, guard: guard}
}
