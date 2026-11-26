// Package library holds the per-user collections that sit on top of the
// file tree: starred items and the trash (recycle bin).
package library

import (
	"path"
	"strings"
	"time"
)

// TrashDir is the hidden directory, relative to each user's scope, where
// deleted items are kept until they are restored or purged. It is blocked for
// every regular file operation (see http.data.CheckRules).
const TrashDir = "/.nuvora-trash"

// TrashDirName is the base name of TrashDir.
const TrashDirName = ".nuvora-trash"

// TrashRetention is how long an item stays in the trash before it is purged.
const TrashRetention = 30 * 24 * time.Hour

// Note: storm persists records with encoding/json, so every stored field
// needs a JSON name (a json:"-" tag would silently drop it from the DB).

// Star marks a path as starred ("Com estrela") for one user.
type Star struct {
	ID        int    `storm:"id,increment" json:"id"`
	UserID    uint   `storm:"index" json:"userId"`
	Path      string `storm:"index" json:"path"`
	CreatedAt int64  `json:"createdAt"`
}

// TrashItem records an item moved to the trash.
type TrashItem struct {
	ID           string `storm:"id" json:"id"`
	UserID       uint   `storm:"index" json:"userId"`
	OriginalPath string `json:"originalPath"`
	Name         string `json:"name"`
	IsDir        bool   `json:"isDir"`
	Size         int64  `json:"size"`
	DeletedAt    int64  `json:"deletedAt"`
	// Stars holds the starred paths at or below OriginalPath when the item was
	// deleted, relative to it ("" is the item itself), so restoring brings
	// them back.
	Stars []string `json:"stars,omitempty"`
}

// StoredPath is where the trashed item lives, relative to the user's scope.
func (t *TrashItem) StoredPath() string {
	return path.Join(TrashDir, t.ID)
}

// Expired reports whether the item is past the retention period.
func (t *TrashItem) Expired(now time.Time) bool {
	return now.Sub(time.Unix(t.DeletedAt, 0)) > TrashRetention
}

// Store persists stars and trash records.
type Store interface {
	Stars(userID uint) ([]*Star, error)
	AddStar(userID uint, p string) error
	RemoveStar(userID uint, p string) error
	RemoveStarsWithPrefix(userID uint, prefix string) error
	MoveStarsWithPrefix(userID uint, src, dst string) error

	TrashItems(userID uint) ([]*TrashItem, error)
	GetTrashItem(id string) (*TrashItem, error)
	SaveTrashItem(item *TrashItem) error
	DeleteTrashItem(id string) error
}

// HasPathPrefix reports whether p is prefix itself or lies below it.
func HasPathPrefix(p, prefix string) bool {
	prefix = strings.TrimRight(prefix, "/")
	if prefix == "" {
		return true
	}
	return p == prefix || strings.HasPrefix(p, prefix+"/")
}

// InTrash reports whether a "/"-separated path goes through the trash
// directory at any depth.
func InTrash(p string) bool {
	for _, part := range strings.Split(p, "/") {
		if part == TrashDirName {
			return true
		}
	}
	return false
}
