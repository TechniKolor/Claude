//go:build !unix

package hosted

// lockFile is a no-op where flock doesn't exist; the hosted server runs on Linux.
func lockFile(path string) (func(), error) { return func() {}, nil }
