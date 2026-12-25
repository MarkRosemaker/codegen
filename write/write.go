// Package write writes the files a generator makes: formatted by their kind, and only where they change, so that an
// unchanged file keeps its modification time and git sees nothing.
//
// Every file is reported as changed, with whether it is new, or as unchanged, so that a generator can say what it did
// and a test can check it. The file system is an [afero.Fs], so tests can write to memory.
package write

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/MarkRosemaker/codegen/source"
	"github.com/spf13/afero"
)

// Writer writes files. Its zero value is not ready for use: see [New].
type Writer struct{ cfg config }

type config struct {
	fs          afero.Fs
	format      bool
	goOpts      *source.Options
	onChanged   func(path string, created bool)
	onUnchanged func(path string)
}

// Option configures a [Writer], or one call of it.
type Option func(*config)

// WithFs writes to fs, the operating system's file system by default.
func WithFs(fs afero.Fs) Option { return func(c *config) { c.fs = fs } }

// WithFormatting says whether a file is formatted before it is written, as it is by default. See [Writer.Bytes].
func WithFormatting(format bool) Option { return func(c *config) { c.format = format } }

// WithGo formats a Go file with [source.Format] and opts: its imports, from the packages opts.Imports names, and
// gofumpt. Without it, a Go file is written as it is, as formatting it without that table would drop its imports.
func WithGo(opts source.Options) Option { return func(c *config) { c.goOpts = &opts } }

// OnChanged calls fn for each file written: a new one, or one whose content changed.
func OnChanged(fn func(path string, created bool)) Option {
	return func(c *config) { c.onChanged = fn }
}

// OnUnchanged calls fn for each file left as it was, as it already held what was to be written.
func OnUnchanged(fn func(path string)) Option { return func(c *config) { c.onUnchanged = fn } }

// New returns a Writer configured by opts.
func New(opts ...Option) *Writer {
	cfg := config{fs: afero.NewOsFs(), format: true}
	for _, opt := range opts {
		opt(&cfg)
	}

	return &Writer{cfg: cfg}
}

// with is the Writer's configuration, changed by opts for one call.
func (w *Writer) with(opts []Option) config {
	cfg := w.cfg
	for _, opt := range opts {
		opt(&cfg)
	}

	return cfg
}

// Bytes formats content by the kind of the file path, and writes it there unless the file already holds it, creating
// the folders it is in. A Go file is formatted where [WithGo] says how, and a JSON file indented by tabs; any other
// file is written as it is.
func (w *Writer) Bytes(path string, content []byte, opts ...Option) error {
	cfg := w.with(opts)

	if cfg.format {
		formatted, err := format(path, content, cfg)
		if err != nil {
			return fmt.Errorf("formatting %s: %w", path, err)
		}

		content = formatted
	}

	return cfg.write(path, content)
}

// JSON writes v, encoded by encoding/json/v2 with opts and indented by tabs, to path as [Writer.Bytes] does, without
// formatting it again. The members of a map are sorted, so that the same value is the same file.
func (w *Writer) JSON(path string, v any, opts ...json.Options) error {
	b, err := json.Marshal(v, append([]json.Options{jsontext.WithIndent("\t"), json.Deterministic(true)}, opts...)...)
	if err != nil {
		return fmt.Errorf("encoding %s: %w", path, err)
	}

	return w.cfg.write(path, append(b, '\n'))
}

// Reader writes what r reads to path as [Writer.Bytes] does, without formatting it, as for a file that is no text.
func (w *Writer) Reader(path string, r io.Reader, opts ...Option) error {
	content, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("reading what to write to %s: %w", path, err)
	}

	return w.with(opts).write(path, content)
}

// format is content formatted as the kind of the file path is.
func format(path string, content []byte, cfg config) ([]byte, error) {
	switch filepath.Ext(path) {
	case ".go":
		if cfg.goOpts == nil {
			return content, nil
		}

		return source.Format(path, content, *cfg.goOpts)
	case ".json":
		v := jsontext.Value(bytes.Clone(content))
		if err := v.Indent(jsontext.WithIndent("\t")); err != nil {
			return nil, err
		}

		return append(v, '\n'), nil
	default:
		return content, nil // no format of its own
	}
}

// write writes content to path unless the file already holds it, and reports which it was.
func (c config) write(path string, content []byte) error {
	current, err := afero.ReadFile(c.fs, path)

	switch {
	case err == nil && bytes.Equal(current, content):
		if c.onUnchanged != nil {
			c.onUnchanged(path)
		}

		return nil
	case err != nil && !os.IsNotExist(err):
		return fmt.Errorf("reading %s: %w", path, err)
	}

	created := err != nil

	if dir := filepath.Dir(path); dir != "." {
		if err := c.fs.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("creating %s: %w", dir, err)
		}
	}

	if err := afero.WriteFile(c.fs, path, content, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}

	if c.onChanged != nil {
		c.onChanged(path, created)
	}

	return nil
}
