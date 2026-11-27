package fbhttp

import (
	"reflect"
	"testing"

	"nuvora/settings"
	"nuvora/users"
)

func TestAdminOnlyDir(t *testing.T) {
	server := &settings.Server{AdminOnlyDir: "/servidor"}
	mk := func(admin bool, scope string) *data {
		return &data{
			server:   server,
			settings: &settings.Settings{},
			user:     &users.User{Scope: scope, Perm: users.Permissions{Admin: admin}},
		}
	}

	cases := []struct {
		name  string
		d     *data
		path  string
		allow bool
	}{
		{"admin sees the server", mk(true, "/"), "/servidor/etc/passwd", true},
		{"user with scope / is blocked", mk(false, "/"), "/servidor/etc", false},
		{"blocked also for the folder itself", mk(false, "/"), "/servidor", false},
		{"similar names are not blocked", mk(false, "/"), "/servidores/a", true},
		{"user data stays visible", mk(false, "/"), "/ana/a.txt", true},
		{"scope inside the folder", mk(false, "/servidor/home"), "/x", false},
		{"other scopes are unaffected", mk(false, "/ana"), "/servidor", true},
	}
	for _, c := range cases {
		if got := c.d.Check(c.path); got != c.allow {
			t.Errorf("%s: Check(%q) = %v, want %v", c.name, c.path, got, c.allow)
		}
	}

	if got := indexSkip(mk(true, "/")); !reflect.DeepEqual(got, []string{"/servidor"}) {
		t.Errorf("admin index skip = %v", got)
	}
	if got := indexSkip(mk(true, "/servidor/home")); !reflect.DeepEqual(got, []string{"/"}) {
		t.Errorf("scope inside: skip = %v", got)
	}
	if got := indexSkip(mk(true, "/ana")); got != nil {
		t.Errorf("unrelated scope: skip = %v", got)
	}
	if !notIndexed(mk(true, "/"), "/servidor/etc") || notIndexed(mk(true, "/"), "/ana") {
		t.Error("notIndexed wrong")
	}

	// Disabled by default.
	off := mk(false, "/")
	off.server = &settings.Server{}
	if !off.Check("/servidor/etc") || indexSkip(off) != nil {
		t.Error("without --adminOnlyDir nothing changes")
	}
}
