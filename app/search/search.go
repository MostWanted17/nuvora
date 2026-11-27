package search

import (
	"context"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/spf13/afero"

	"nuvora/rules"
)

type searchOptions struct {
	CaseSensitive bool
	Conditions    []condition
	Terms         []string
}

// Search searches for a query in a fs.
func Search(ctx context.Context,
	fs afero.Fs, scope, query string, checker rules.Checker, found func(path string, f os.FileInfo) error) error {
	match := Matcher(query)

	scope = filepath.ToSlash(filepath.Clean(scope))
	scope = path.Join("/", scope)

	return afero.Walk(fs, scope, func(fPath string, f os.FileInfo, _ error) error {
		if ctx.Err() != nil {
			return context.Cause(ctx)
		}
		fPath = filepath.ToSlash(filepath.Clean(fPath))
		fPath = path.Join("/", fPath)
		relativePath := strings.TrimPrefix(fPath, scope)
		relativePath = strings.TrimPrefix(relativePath, "/")

		if fPath == scope {
			return nil
		}

		if !checker.Check(fPath) {
			return nil
		}

		if !match(fPath) {
			return nil
		}
		return found(relativePath, f)
	})
}

// Matcher returns a function reporting whether the file or folder at p (a
// slash path) matches query: any "type:" condition and any search term in the
// name.
func Matcher(query string) func(p string) bool {
	search := parseSearch(query)
	terms := search.Terms
	if !search.CaseSensitive {
		terms = make([]string, len(search.Terms))
		for i, t := range search.Terms {
			terms[i] = strings.ToLower(t)
		}
	}
	return func(p string) bool {
		if len(search.Conditions) > 0 {
			ok := false
			for _, c := range search.Conditions {
				if c(p) {
					ok = true
					break
				}
			}
			if !ok {
				return false
			}
		}
		if len(terms) == 0 {
			return true
		}
		_, name := path.Split(p)
		if !search.CaseSensitive {
			name = strings.ToLower(name)
		}
		for _, t := range terms {
			if strings.Contains(name, t) {
				return true
			}
		}
		return false
	}
}
