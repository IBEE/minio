package cmd

import (
	"context"
	"fmt"
	"github.com/minio/madmin-go/v3"
	"github.com/minio/madmin-go/v3/logger/log"
	"github.com/minio/minio/internal/logger"
	"io"
	"testing"
	"time"
)

func TestConsoleRegistration(t *testing.T) {
	ctx := context.Background()
	s := NewConsoleLogger(ctx, io.Discard)
	// A listener must not modify the server-wide target registry.
	for round, n := range []int{1, 1, 4, 1} {
		done := make(chan struct{})
		streams := make([]chan log.Info, n)
		ready := make(chan error, n)
		for i := range streams {
			streams[i] = make(chan log.Info, 32)
			go func(ch chan log.Info) { ready <- s.Subscribe(ch, done, "", 1, madmin.LogMaskAll, nil) }(streams[i])
		}
		for range streams {
			if err := <-ready; err != nil {
				close(done)
				t.Fatal(err)
			}
		}
		for _, target := range logger.SystemTargets() {
			if target == s {
				close(done)
				t.Fatal("Subscribe registered another console target")
			}
		}
		msg := fmt.Sprintf("synthetic-%d", round)
		if err := s.Send(ctx, log.Entry{Level: logger.EventKind, Message: msg}); err != nil {
			t.Error(err)
		}
		for _, ch := range streams {
			got := 0
			for len(ch) > 0 {
				if (<-ch).Entry.Message == msg {
					got++
				}
			}
			if got != 1 {
				t.Errorf("round %d: %d deliveries per listener, want 1", round, got)
			}
		}
		close(done)
		deadline := time.Now().Add(2 * time.Second)
		for s.HasLogListeners() {
			if time.Now().After(deadline) {
				t.Fatal("disconnect timeout")
			}
			time.Sleep(time.Millisecond)
		}
	}
	if s.Stats().TotalMessages != 4 {
		t.Errorf("total %d, want 4", s.Stats().TotalMessages)
	}
}
