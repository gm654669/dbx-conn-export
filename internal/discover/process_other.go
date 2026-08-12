//go:build !windows

package discover

import "os"

// fromProcess is only implemented on Windows; other platforms fall through.
func fromProcess() (string, error) {
	return "", os.ErrNotExist
}
