package bolt

import (
	"errors"

	"github.com/asdine/storm/v3"

	"nuvora/twofactor"
)

type twoFactorBackend struct {
	db *storm.DB
}

func (s twoFactorBackend) Get(userID uint) (*twofactor.Record, error) {
	var r twofactor.Record
	err := s.db.One("UserID", userID, &r)
	if errors.Is(err, storm.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (s twoFactorBackend) Save(r *twofactor.Record) error {
	return s.db.Save(r)
}

func (s twoFactorBackend) Delete(userID uint) error {
	err := s.db.DeleteStruct(&twofactor.Record{UserID: userID})
	if errors.Is(err, storm.ErrNotFound) {
		return nil
	}
	return err
}
