//go:build windows

package tracker

import "os"

// lockFile is a no-op on Windows.
// For production use, consider implementing via LockFileEx from the Windows API.
func lockFile(f *os.File) error {
	return nil
}

// unlockFile is a no-op on Windows.
func unlockFile(f *os.File) error {
	return nil
}
