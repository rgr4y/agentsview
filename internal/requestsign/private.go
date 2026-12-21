package requestsign

import "os"

// ReadPrivateFile reads a private regular file after the same mode and ACL
// checks used for signing secrets. The caller chooses the size limit.
func ReadPrivateFile(path string, limit int64) ([]byte, error) {
	return readPrivate(path, limit)
}

// CreatePrivateFile creates a new private regular file. Existing files are
// never overwritten.
func CreatePrivateFile(path string) (*os.File, error) {
	return createPrivateFile(path)
}

// EnsurePrivateFile checks that an open file is a private regular file and,
// on Windows, applies the private ACL.
func EnsurePrivateFile(file *os.File) error {
	return ensurePrivateFile(file)
}
