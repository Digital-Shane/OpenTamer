package appkit

import (
	"sync"

	"github.com/Digital-Shane/open-tamer/internal/core"
)

type ApplicationObserver struct {
	appKit           AppKitObserver
	activationOnce   sync.Once
	activationEvents chan struct{}
}

func NewApplicationObserver(appKit AppKitObserver) *ApplicationObserver {
	return &ApplicationObserver{appKit: appKit}
}

// ActivationEvents emits a coalesced signal whenever macOS activates an app.
func (observer *ApplicationObserver) ActivationEvents() <-chan struct{} {
	observer.activationOnce.Do(func() {
		ch := make(chan struct{}, 1)
		observer.activationEvents = ch
		if observer.appKit == nil {
			return
		}
		events := observer.appKit.Events()
		if events == nil {
			return
		}
		go func() {
			for event := range events {
				if event.Kind != AppEventActivated {
					continue
				}
				select {
				case ch <- struct{}{}:
				default:
				}
			}
		}()
	})
	return observer.activationEvents
}

func (observer *ApplicationObserver) AppProcessHints() ([]core.AppProcessHint, error) {
	apps, err := observer.appKit.RunningApps()
	if err != nil {
		return nil, err
	}
	return AppProcessHints(apps), nil
}

func (observer *ApplicationObserver) FrontmostAppID() (core.AppID, error) {
	app, err := observer.appKit.FrontmostApp()
	if err != nil {
		return core.AppID{}, err
	}
	return app.AppID(), nil
}
