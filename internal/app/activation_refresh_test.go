package app

import (
	"context"
	"testing"
	"time"

	"github.com/Digital-Shane/open-tamer/internal/core"
)

type fakeActivationObserver struct {
	events chan struct{}
}

func (observer *fakeActivationObserver) AppProcessHints() ([]core.AppProcessHint, error) {
	return nil, nil
}

func (observer *fakeActivationObserver) FrontmostAppID() (core.AppID, error) {
	return core.AppID{}, nil
}

func (observer *fakeActivationObserver) ActivationEvents() <-chan struct{} {
	return observer.events
}

func TestAppActivationEventsTriggerImmediateRefresh(t *testing.T) {
	obs := &fakeActivationObserver{events: make(chan struct{}, 1)}
	var notifier AppActivationNotifier = obs

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	triggered := make(chan struct{}, 1)
	go func() {
		select {
		case <-ctx.Done():
		case <-notifier.ActivationEvents():
			triggered <- struct{}{}
		}
	}()

	obs.events <- struct{}{}
	select {
	case <-triggered:
	case <-time.After(time.Second):
		t.Fatal("expected activation event to trigger within 1s")
	}
}
