package fbhttp

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"

	"github.com/spf13/afero"
)

// maxChmodMode is the largest mode accepted: rwx for owner, group and others
// plus the setuid, setgid and sticky bits (07777).
const maxChmodMode = 0o7777

type chmodRequest struct {
	// Mode in Unix octal form, e.g. 0o755 (sent as the number 493).
	Mode *uint32 `json:"mode"`
	// Recursive applies the mode to everything inside a directory too.
	Recursive bool `json:"recursive"`
}

// unixToFileMode converts a Unix mode (07777) to an os.FileMode, whose
// setuid, setgid and sticky bits live outside the permission bits.
func unixToFileMode(m uint32) os.FileMode {
	mode := os.FileMode(m & 0o777)
	if m&0o4000 != 0 {
		mode |= os.ModeSetuid
	}
	if m&0o2000 != 0 {
		mode |= os.ModeSetgid
	}
	if m&0o1000 != 0 {
		mode |= os.ModeSticky
	}
	return mode
}

// chmodHandler changes the permissions of a file or directory. Only
// administrators may use it.
var chmodHandler = withAdmin(func(_ http.ResponseWriter, r *http.Request, d *data) (int, error) {
	path := slashClean(r.URL.Path)
	if path == "/" || !d.Check(path) {
		return http.StatusForbidden, nil
	}

	var req chmodRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return http.StatusBadRequest, err
	}
	if req.Mode == nil || *req.Mode > maxChmodMode {
		return http.StatusBadRequest, errors.New("invalid mode")
	}
	mode := unixToFileMode(*req.Mode)

	info, err := d.user.Fs.Stat(path)
	if err != nil {
		return errToStatus(err), err
	}

	if !req.Recursive || !info.IsDir() {
		return errToStatus(d.user.Fs.Chmod(path, mode)), nil
	}

	err = afero.Walk(d.user.Fs, path, func(p string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		// Symlinks have no permissions of their own; chmod would change
		// the target, which may be outside the folder.
		if fi.Mode()&os.ModeSymlink != 0 {
			return nil
		}
		if !d.Check(p) {
			return nil
		}
		return d.user.Fs.Chmod(p, mode)
	})
	return errToStatus(err), err
})
