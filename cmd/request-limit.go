// SPDX-License-Identifier: AGPL-3.0-only

package cmd

import (
	"math"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type requestWindow struct {
	mu    sync.Mutex
	hits  map[string][]time.Time
	swept time.Time
}

var stsWindow, exportWindow requestWindow

// Use the transport peer. Only a trusted ingress may rewrite client addresses.
func (b *requestWindow) allow(w http.ResponseWriter, r *http.Request, cap int) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	if b.hits == nil {
		b.hits = make(map[string][]time.Time)
	}
	if now.Sub(b.swept) >= time.Minute {
		for key, times := range b.hits {
			if now.Sub(times[len(times)-1]) >= time.Minute {
				delete(b.hits, key)
			}
		}
		b.swept = now
	}
	times := b.hits[host]
	for len(times) > 0 && now.Sub(times[0]) >= time.Minute {
		times = times[1:]
	}
	wait := 0
	if len(times) >= cap {
		wait = int(math.Ceil((time.Minute - now.Sub(times[0])).Seconds()))
	} else if len(times) == 0 && len(b.hits) >= 65536 {
		wait = 60
	}
	if wait > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(wait))
		http.Error(w, "Too many requests", http.StatusTooManyRequests)
		return false
	}
	b.hits[host] = append(times, now)
	return true
}
