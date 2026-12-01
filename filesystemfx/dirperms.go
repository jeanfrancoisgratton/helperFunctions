// helperFunctions
// Written by J.F. Gratton <jean-francois@famillegratton.net>
// Original filename: filesystemfx/dirperms.go
// Original timestamp : 2026.11.30 23:39:06

package filesystemfx

import (
	"os"
)

// EnsureWritableDir verifies that dir exists (creating it if needed) and is writable by the current user.
// In case the directory is not writable, the resulting error code is returned, otherwise it returns nil

func EnsureWritableDir(dir string) error {
	// 1. Create directory if it doesn't exist (no-op if it already exists)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	// 2. Verify write permissions by creating and deleting a temporary probe file
	tmpFile, err := os.CreateTemp(dir, ".writecheck-*")
	if err != nil {
		return err
	}
	tmpName := tmpFile.Name()
	tmpFile.Close()
	os.Remove(tmpName)

	return nil
}
