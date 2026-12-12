package server

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dessinyunyun/go-common/logging/zaplog"
)

func TestStartPropagatesProcessCancellationToBoundedShutdown(t *testing.T) {
	type contextKey struct{}
	parent := context.WithValue(context.Background(), contextKey{}, "process-value")
	ctx, cancel := context.WithCancel(parent)
	defer cancel()

	listenStarted := make(chan struct{})
	releaseListen := make(chan struct{})
	result := make(chan error, 1)
	var shutdownValue any
	var shutdownHadDeadline bool
	var shutdownWasAlreadyCanceled bool

	go func() {
		result <- start(
			ctx,
			":0",
			zaplog.Wrap(nil),
			func() error {
				close(listenStarted)
				<-releaseListen
				return nil
			},
			func(shutdownCtx context.Context) error {
				shutdownValue = shutdownCtx.Value(contextKey{})
				_, shutdownHadDeadline = shutdownCtx.Deadline()
				shutdownWasAlreadyCanceled = shutdownCtx.Err() != nil
				close(releaseListen)
				return nil
			},
		)
	}()

	select {
	case <-listenStarted:
	case <-time.After(time.Second):
		t.Fatal("server listen did not start")
	}
	cancel()

	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("start returned error after process cancellation: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("server did not begin shutdown after process cancellation")
	}

	if shutdownValue != "process-value" {
		t.Fatalf("shutdown context value = %v, want process-value", shutdownValue)
	}
	if !shutdownHadDeadline {
		t.Fatal("shutdown context was not bounded")
	}
	if shutdownWasAlreadyCanceled {
		t.Fatal("shutdown received the already-canceled process context")
	}
}

func TestStartPreservesListenAndShutdownErrors(t *testing.T) {
	listenError := errors.New("listen failed")
	if err := start(
		context.Background(),
		":0",
		zaplog.Wrap(nil),
		func() error { return listenError },
		func(context.Context) error { return nil },
	); !errors.Is(err, listenError) {
		t.Fatalf("listen error = %v, want errors.Is(_, %v)", err, listenError)
	}

	ctx, cancel := context.WithCancel(context.Background())
	shutdownError := errors.New("shutdown failed")
	listenStarted := make(chan struct{})
	releaseListen := make(chan struct{})
	result := make(chan error, 1)
	go func() {
		result <- start(
			ctx,
			":0",
			zaplog.Wrap(nil),
			func() error {
				close(listenStarted)
				<-releaseListen
				return nil
			},
			func(context.Context) error {
				close(releaseListen)
				return shutdownError
			},
		)
	}()
	<-listenStarted
	cancel()
	if err := <-result; !errors.Is(err, shutdownError) {
		t.Fatalf("shutdown error = %v, want errors.Is(_, %v)", err, shutdownError)
	}
}
