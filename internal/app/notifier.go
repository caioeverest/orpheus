package app

import "github.com/wailsapp/wails/v3/pkg/application"

const (
	EventQueueChanged   = "queue:changed"
	EventSessionChanged = "session:changed"
)

type WailsNotifier struct{}

func NewWailsNotifier() *WailsNotifier { return &WailsNotifier{} }

func (n *WailsNotifier) QueueChanged(sessionID int64) { emit(EventQueueChanged, sessionID) }

func (n *WailsNotifier) SessionChanged(sessionID int64) { emit(EventSessionChanged, sessionID) }

func emit(name string, sessionID int64) {
	if a := application.Get(); a != nil {
		a.Event.Emit(name, sessionID)
	}
}
