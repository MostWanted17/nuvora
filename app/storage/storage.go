package storage

import (
	"nuvora/auth"
	"nuvora/library"
	"nuvora/settings"
	"nuvora/share"
	"nuvora/users"
)

// Storage is a storage powered by a Backend which makes the necessary
// verifications when fetching and saving data to ensure consistency.
type Storage struct {
	Users    users.Store
	Share    *share.Storage
	Auth     *auth.Storage
	Settings *settings.Storage
	Library  library.Store
}
