package scope

// FileInfo is the minimal metadata root discovery needs from a filesystem.
type FileInfo interface {
	IsDir() bool
}

// DirEntry is one directory entry returned while discovering a root.
type DirEntry interface {
	Name() string
	IsDir() bool
}

// FileSystem is the minimal filesystem seam used by root discovery.
//
// Paths are native filesystem paths supplied by the caller. Implementations
// only have to support Stat and ReadDir; production code can use
// OSFileSystem, while unit tests use an in-memory fake.
type FileSystem interface {
	Stat(name string) (FileInfo, error)
	ReadDir(name string) ([]DirEntry, error)
}
