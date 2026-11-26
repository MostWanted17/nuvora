package bolt

import (
	"errors"

	"github.com/asdine/storm/v3"
	"github.com/asdine/storm/v3/q"

	"nuvora/sessions"
)

type sessionsBackend struct {
	db *storm.DB
}

func (s sessionsBackend) Revoke(id string, at, expiresAt int64) error {
	var existing sessions.Revoked
	err := s.db.One("ID", id, &existing)
	if err == nil && existing.RevokedAt <= at {
		return nil // already revoked earlier: keep the earliest time
	}
	if err != nil && !errors.Is(err, storm.ErrNotFound) {
		return err
	}
	return s.db.Save(&sessions.Revoked{ID: id, RevokedAt: at, ExpiresAt: expiresAt})
}

func (s sessionsBackend) RevokedAt(id string) (int64, error) {
	var r sessions.Revoked
	err := s.db.One("ID", id, &r)
	if errors.Is(err, storm.ErrNotFound) {
		return 0, nil
	}
	return r.RevokedAt, err
}

func (s sessionsBackend) RevokeAll(userID uint, at int64) error {
	return s.db.Save(&sessions.Cutoff{UserID: userID, NotBefore: at})
}

func (s sessionsBackend) NotBefore(userID uint) (int64, error) {
	var c sessions.Cutoff
	err := s.db.One("UserID", userID, &c)
	if errors.Is(err, storm.ErrNotFound) {
		return 0, nil
	}
	return c.NotBefore, err
}

func (s sessionsBackend) PurgeExpired(now int64) (int, error) {
	var expired []sessions.Revoked
	err := s.db.Select(q.Lt("ExpiresAt", now)).Find(&expired)
	if errors.Is(err, storm.ErrNotFound) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	for i := range expired {
		if err := s.db.DeleteStruct(&expired[i]); err != nil && !errors.Is(err, storm.ErrNotFound) {
			return i, err
		}
	}
	return len(expired), nil
}
