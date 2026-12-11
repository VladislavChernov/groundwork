package scope

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
)

type fakeInfo struct {
	directory bool
}

func (i fakeInfo) IsDir() bool {
	return i.directory
}

type fakeEntry struct {
	name      string
	directory bool
}

func (e fakeEntry) Name() string {
	return e.name
}

func (e fakeEntry) IsDir() bool {
	return e.directory
}

type fakeFS struct {
	infos    map[string]fakeInfo
	entries  map[string][]fakeEntry
	readErrs map[string]error
}

func newFakeFS() *fakeFS {
	return &fakeFS{
		infos:    make(map[string]fakeInfo),
		entries:  make(map[string][]fakeEntry),
		readErrs: make(map[string]error),
	}
}

func (f *fakeFS) Stat(name string) (FileInfo, error) {
	info, ok := f.infos[filepath.Clean(name)]
	if !ok {
		return nil, os.ErrNotExist
	}
	return info, nil
}

func (f *fakeFS) ReadDir(name string) ([]DirEntry, error) {
	clean := filepath.Clean(name)
	if err, ok := f.readErrs[clean]; ok {
		return nil, err
	}
	entries, ok := f.entries[clean]
	if !ok {
		return nil, os.ErrNotExist
	}
	out := make([]DirEntry, len(entries))
	for index := range entries {
		out[index] = entries[index]
	}
	sort.Slice(out, func(left, right int) bool {
		return out[left].Name() < out[right].Name()
	})
	return out, nil
}

func (f *fakeFS) addDir(path string) {
	path = filepath.Clean(path)
	if _, ok := f.infos[path]; ok {
		return
	}
	f.infos[path] = fakeInfo{directory: true}
	f.entries[path] = nil

	parent := filepath.Dir(path)
	if parent == path {
		return
	}
	f.addDir(parent)
	f.addEntry(parent, fakeEntry{name: filepath.Base(path), directory: true})
}

func (f *fakeFS) addFile(path string) {
	path = filepath.Clean(path)
	f.infos[path] = fakeInfo{directory: false}
	delete(f.entries, path)

	parent := filepath.Dir(path)
	if parent == path {
		return
	}
	f.addDir(parent)
	f.addEntry(parent, fakeEntry{name: filepath.Base(path), directory: false})
}

func (f *fakeFS) addEntry(directory string, entry fakeEntry) {
	directory = filepath.Clean(directory)
	for _, existing := range f.entries[directory] {
		if existing.name == entry.name {
			return
		}
	}
	f.entries[directory] = append(f.entries[directory], entry)
}

func testPath(t *testing.T, parts ...string) string {
	t.Helper()
	base, err := filepath.Abs(filepath.Join("testdata", "scope"))
	if err != nil {
		t.Fatalf("resolve test base: %v", err)
	}
	all := append([]string{base}, parts...)
	return filepath.Clean(filepath.Join(all...))
}
