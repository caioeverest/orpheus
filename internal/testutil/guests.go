package testutil

import (
	"context"
	"sort"
	"time"

	"github.com/caioeverest/orpheus/internal/domain"
)

type Guests struct {
	seq  int64
	rows map[int64]domain.Guest
}

func NewGuests() *Guests {
	return &Guests{rows: map[int64]domain.Guest{}}
}

func (r *Guests) Upsert(
	_ context.Context, sessionID int64, deviceUUID, name string,
) (domain.Guest, error) {
	for id, g := range r.rows {
		if g.SessionID == sessionID && g.DeviceUUID == deviceUUID {
			g.Name = name
			r.rows[id] = g
			return g, nil
		}
	}
	r.seq++
	g := domain.Guest{
		ID: r.seq, SessionID: sessionID, DeviceUUID: deviceUUID,
		Name: name, CreatedAt: time.Unix(r.seq, 0),
	}
	r.rows[g.ID] = g
	return g, nil
}

func (r *Guests) Get(_ context.Context, sessionID, id int64) (domain.Guest, error) {
	g, ok := r.rows[id]
	if !ok || g.SessionID != sessionID {
		return domain.Guest{}, domain.ErrGuestNotFound
	}
	return g, nil
}

func (r *Guests) Resolve(
	_ context.Context, sessionID int64, deviceUUID string,
) (domain.Guest, error) {
	for _, g := range r.rows {
		if g.SessionID == sessionID && g.DeviceUUID == deviceUUID {
			return g, nil
		}
	}
	return domain.Guest{}, domain.ErrGuestNotFound
}

func (r *Guests) ListBySession(_ context.Context, sessionID int64) ([]domain.Guest, error) {
	out := make([]domain.Guest, 0)
	for _, g := range r.rows {
		if g.SessionID == sessionID {
			out = append(out, g)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}
