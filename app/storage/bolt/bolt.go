package bolt

import (
	"github.com/asdine/storm/v3"

	"nuvora/auth"
	"nuvora/settings"
	"nuvora/share"
	"nuvora/storage"
	"nuvora/twofactor"
	"nuvora/users"
)

// NewStorage creates a storage.Storage based on Bolt DB.
func NewStorage(db *storm.DB) (*storage.Storage, error) {
	userStore := users.NewStorage(usersBackend{db: db})
	shareStore := share.NewStorage(shareBackend{db: db})
	settingsStore := settings.NewStorage(settingsBackend{db: db})
	authStore := auth.NewStorage(authBackend{db: db}, userStore)

	err := save(db, "version", 2)
	if err != nil {
		return nil, err
	}

	return &storage.Storage{
		Auth:      authStore,
		Users:     userStore,
		Share:     shareStore,
		Settings:  settingsStore,
		Library:   libraryBackend{db: db},
		Sessions:  sessionsBackend{db: db},
		TwoFactor: twofactor.NewStorage(twoFactorBackend{db: db}),
	}, nil
}
