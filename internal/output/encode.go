package output

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/VladislavChernov/groundwork/internal/contract"
)

// JSONOptions controls the machine-readable result encoding.
type JSONOptions struct {
	// Indent is the indentation unit for pretty-printed output. When empty the
	// result is written as a single compact JSON document.
	Indent string
	// TrailingNewline appends one newline after the JSON document. It defaults
	// to true so line-oriented consumers can read one result per line.
	TrailingNewline bool
}

// DefaultJSONOptions is the canonical output form: compact JSON followed by a
// newline.
var DefaultJSONOptions = JSONOptions{TrailingNewline: true}

// EncodeJSON returns the canonical JSON document for result.
//
// Encoding uses a sorted copy of the result, so the caller's slices keep their
// original order. Contract null and empty-array semantics are preserved by the
// result encoder.
func EncodeJSON(result contract.Result, options JSONOptions) ([]byte, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	if options.Indent != "" {
		encoder.SetIndent("", options.Indent)
	}
	if err := encoder.Encode(result.Canonical()); err != nil {
		return nil, fmt.Errorf("output: encode result: %w", err)
	}

	data := buffer.Bytes()
	if !options.TrailingNewline {
		data = bytes.TrimSuffix(data, []byte{'\n'})
	}
	return data, nil
}

// WriteJSON writes result to writer as canonical JSON using the default
// options.
func WriteJSON(writer io.Writer, result contract.Result) error {
	return WriteJSONWithOptions(writer, result, DefaultJSONOptions)
}

// WriteJSONWithOptions writes result to writer as canonical JSON.
func WriteJSONWithOptions(writer io.Writer, result contract.Result, options JSONOptions) error {
	if writer == nil {
		return errors.New("output: nil JSON writer")
	}

	data, err := EncodeJSON(result, options)
	if err != nil {
		return err
	}

	written, err := writer.Write(data)
	if err != nil {
		return fmt.Errorf("output: write result: %w", err)
	}
	if written != len(data) {
		return fmt.Errorf("output: write result: %w", io.ErrShortWrite)
	}
	return nil
}

// File is the writable file handle used by WriteFileWith.
type File interface {
	io.Writer
	io.Closer
}

// FileSystem creates output files. The interface lets callers and tests replace
// the local filesystem without changing JSON semantics.
type FileSystem interface {
	Create(name string) (File, error)
}

// OSFileSystem creates files in the local filesystem.
type OSFileSystem struct{}

// Create implements FileSystem.
func (OSFileSystem) Create(name string) (File, error) {
	return os.Create(name)
}

// WriteFile writes result to path as canonical JSON using the local
// filesystem.
func WriteFile(path string, result contract.Result) error {
	return WriteFileWith(OSFileSystem{}, path, result, DefaultJSONOptions)
}

// WriteFileWith writes result through fileSystem and always closes the created
// file. A close error is reported only when writing itself succeeded.
func WriteFileWith(fileSystem FileSystem, path string, result contract.Result, options JSONOptions) error {
	if fileSystem == nil {
		return errors.New("output: nil file system")
	}
	if path == "" {
		return errors.New("output: empty output path")
	}

	file, err := fileSystem.Create(path)
	if err != nil {
		return fmt.Errorf("output: create %q: %w", path, err)
	}
	if file == nil {
		return fmt.Errorf("output: create %q: file system returned a nil file", path)
	}

	writeErr := WriteJSONWithOptions(file, result, options)
	closeErr := file.Close()
	if writeErr != nil {
		return fmt.Errorf("output: write %q: %w", path, writeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("output: close %q: %w", path, closeErr)
	}
	return nil
}
