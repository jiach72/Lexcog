//go:build !cgo

package container

import "errors"

var errSQLiteVecRequiresCGO = errors.New("sqlite database driver requires sqlite-vec cgo bindings; enable CGO_ENABLED=1")

func enableSQLiteVec() error {
	return errSQLiteVecRequiresCGO
}
