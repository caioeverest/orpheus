package domain

type Notifier interface {
	QueueChanged(sessionID int64)
	SessionChanged(sessionID int64)
}
