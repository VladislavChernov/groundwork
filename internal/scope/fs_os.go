package scope

import "os"

// OSFileSystem is the operating-system-backed FileSystem adapter.
type OSFileSystem struct{}

// NewOSFileSystem returns the default root-discovery filesystem adapter.
func NewOSFileSystem() FileSystem {
	return OSFileSystem{}
}

// Stat implements FileSystem.
func (OSFileSystem) Stat(name string) (FileInfo, error) {
	info, err := os.Stat(name)
	if err != nil {
		return nil, err
	}
	return osFileInfo{FileInfo: info}, nil
}

// ReadDir implements FileSystem.
func (OSFileSystem) ReadDir(name string) ([]DirEntry, error) {
	entries, err := os.ReadDir(name)
	if err != nil {
		return nil, err
	}
	out := make([]DirEntry, len(entries))
	for index, entry := range entries {
		out[index] = osDirEntry{DirEntry: entry}
	}
	return out, nil
}

type osFileInfo struct {
	os.FileInfo
}

type osDirEntry struct {
	os.DirEntry
}
