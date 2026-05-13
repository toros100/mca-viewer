// Package dirutil provides a small utility for picking a directory with a zenity window.
package dirutil

import (
	"context"
	"errors"
	"path/filepath"
	"sync/atomic"

	"github.com/ncruces/zenity"
)

var (
	isPicking  atomic.Bool
	justPicked atomic.Bool
	res        atomic.Value
	ErrNoDir   = errors.New("no directory picked")
	ErrBusy    = errors.New("currently picking directory")
)

type pickResult struct {
	err error
	dir string
}

// IsPickingDir returns true iff the user is currently picking a directory
func IsPickingDir() bool {
	return isPicking.Load()
}

// PickDir starts the process of picking a directory.
// If already picking, this is a no-op
func PickDir(baseDirPath string, ctx context.Context) {
	if isPicking.CompareAndSwap(false, true) {
		justPicked.Store(false)
		go func() {
			defer func() {
				isPicking.Store(false)
				justPicked.Store(true)
			}()
			dir, err := zenity.SelectFile(
				zenity.Directory(),
				zenity.Title("Select region folder"),
				zenity.Filename(filepath.Join(baseDirPath, "yakgIWmEKT4nUq4VEZkyB.dummy")),
				zenity.Context(ctx),
				// HACK: (there has to be a better way but i have not found it)
				// the dummy file is a workaround to make the zenity picker
				// actually start INSIDE the given directory baseDirPath
				// rather than in its parent directory, with baseDirPath "selected".
			)

			res.Store(pickResult{dir: dir, err: err})
		}()

	}
}

// JustPickedDir returns true if a directory was just picked.
// This will only return true once for a picking process and the
// directory (or error) is obtained via the function Dir.
func JustPickedDir() bool {
	return justPicked.CompareAndSwap(true, false)
}

// Dir returns the picked directory or an error.
// Usually, this would be called after JustPickedDir returned true, i.e.
//
//	if dirutil.JustPickedDir() {
//			dir, err := dirutil.Dir()
//			...
//	}
func Dir() (string, error) {
	r := res.Load()
	if r == nil {
		return "", ErrNoDir
	}
	rs := r.(pickResult)
	return rs.dir, rs.err
}
