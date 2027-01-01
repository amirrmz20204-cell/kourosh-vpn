//go:build !windows

package kourosh

// SetSystemProxy is a no-op on non-Windows platforms (Android uses tun2socks).
func SetSystemProxy(addr string) error {
	if addr == "" {
		return nil
	}
	return ErrNoSystemProxy
}
