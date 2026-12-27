//go:build windows

package app

import "errors"

func freeDiskBytes(path string) (int64, error) {
	return 0, errors.New("disk free space is not available on this platform")
}
