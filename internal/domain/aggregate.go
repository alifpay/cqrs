package domain

import "github.com/google/uuid"

type AggregateRoot struct {
	ID      uuid.UUID
	Version int
	Changes []Event
}

func (a *AggregateRoot) GetID() uuid.UUID    { return a.ID }
func (a *AggregateRoot) GetVersion() int      { return a.Version }
func (a *AggregateRoot) GetChanges() []Event  { return a.Changes }
func (a *AggregateRoot) ClearChanges()        { a.Changes = nil }

func (a *AggregateRoot) TrackChange(e Event) {
	a.Version = e.Version
	a.Changes = append(a.Changes, e)
}
