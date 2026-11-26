package bolt

import (
	"errors"
	"sort"
	"time"

	"github.com/asdine/storm/v3"
	"github.com/asdine/storm/v3/q"

	fberrors "nuvora/errors"
	"nuvora/library"
)

type libraryBackend struct {
	db *storm.DB
}

func (l libraryBackend) Stars(userID uint) ([]*library.Star, error) {
	var v []*library.Star
	err := l.db.Select(q.Eq("UserID", userID)).Find(&v)
	if errors.Is(err, storm.ErrNotFound) {
		return []*library.Star{}, nil
	}
	sort.Slice(v, func(i, j int) bool { return v[i].CreatedAt > v[j].CreatedAt })
	return v, err
}

func (l libraryBackend) AddStar(userID uint, p string) error {
	var existing library.Star
	err := l.db.Select(q.Eq("UserID", userID), q.Eq("Path", p)).First(&existing)
	if err == nil {
		return nil
	}
	if !errors.Is(err, storm.ErrNotFound) {
		return err
	}
	return l.db.Save(&library.Star{UserID: userID, Path: p, CreatedAt: time.Now().Unix()})
}

func (l libraryBackend) RemoveStar(userID uint, p string) error {
	err := l.db.Select(q.Eq("UserID", userID), q.Eq("Path", p)).Delete(&library.Star{})
	if errors.Is(err, storm.ErrNotFound) {
		return nil
	}
	return err
}

func (l libraryBackend) RemoveStarsWithPrefix(userID uint, prefix string) error {
	stars, err := l.Stars(userID)
	if err != nil {
		return err
	}
	for _, s := range stars {
		if library.HasPathPrefix(s.Path, prefix) {
			if err := l.db.DeleteStruct(s); err != nil && !errors.Is(err, storm.ErrNotFound) {
				return err
			}
		}
	}
	return nil
}

func (l libraryBackend) MoveStarsWithPrefix(userID uint, src, dst string) error {
	stars, err := l.Stars(userID)
	if err != nil {
		return err
	}
	for _, s := range stars {
		if library.HasPathPrefix(s.Path, src) {
			s.Path = dst + s.Path[len(src):]
			if err := l.db.Update(s); err != nil {
				return err
			}
		}
	}
	return nil
}

func (l libraryBackend) TrashItems(userID uint) ([]*library.TrashItem, error) {
	var v []*library.TrashItem
	err := l.db.Select(q.Eq("UserID", userID)).Find(&v)
	if errors.Is(err, storm.ErrNotFound) {
		return []*library.TrashItem{}, nil
	}
	sort.Slice(v, func(i, j int) bool { return v[i].DeletedAt > v[j].DeletedAt })
	return v, err
}

func (l libraryBackend) GetTrashItem(id string) (*library.TrashItem, error) {
	var v library.TrashItem
	err := l.db.One("ID", id, &v)
	if errors.Is(err, storm.ErrNotFound) {
		return nil, fberrors.ErrNotExist
	}
	return &v, err
}

func (l libraryBackend) SaveTrashItem(item *library.TrashItem) error {
	return l.db.Save(item)
}

func (l libraryBackend) DeleteTrashItem(id string) error {
	err := l.db.DeleteStruct(&library.TrashItem{ID: id})
	if errors.Is(err, storm.ErrNotFound) {
		return nil
	}
	return err
}
