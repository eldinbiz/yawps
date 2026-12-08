//go:build !windows

package platform

func NewDefaultEnvStore() EnvStore {
	return NewMemoryEnvStore()
}
