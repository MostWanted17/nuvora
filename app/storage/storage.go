package storage

import (
	"nuvora/auth"
	"nuvora/library"
	"nuvora/sessions"
	"nuvora/settings"
	"nuvora/share"
	"nuvora/twofactor"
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
	Sessions sessions.Store
	// TwoFactor holds the second login factor of each user.
	TwoFactor *twofactor.Storage
}
