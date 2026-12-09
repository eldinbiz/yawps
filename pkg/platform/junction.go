package platform

// JunctionOps abstracts directory junction/symlink lifecycle operations across OSes and tests.
type JunctionOps interface {
	Create(linkPath, targetPath string) error
	Remove(linkPath string) error
	ReadTarget(linkPath string) (string, error)
}
