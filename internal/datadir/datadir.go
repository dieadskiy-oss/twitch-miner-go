// Package datadir defines the portable location of local runtime state.
package datadir

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func Root() string {
	if value := os.Getenv("DATA_DIR"); value != "" {
		return value
	}
	return "data"
}

func Path(parts ...string) string {
	return filepath.Join(append([]string{Root()}, parts...)...)
}

// Prepare copies only absent legacy account files. Exclusive creation prevents
// overwriting credentials, and a failed copy removes its incomplete destination.
// Sources are never modified; encrypted cookies stay byte-for-byte encrypted.
func Prepare() error {
	if err := os.MkdirAll(Root(), 0o700); err != nil {
		return err
	}
	for _, kind := range []string{"cookies", "streaks"} {
		source, err := filepath.Abs(kind)
		if err != nil {
			return err
		}
		destination, err := filepath.Abs(Path(kind))
		if err != nil {
			return err
		}
		if source == destination {
			continue
		}
		entries, err := os.ReadDir(source)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return fmt.Errorf("reading legacy %s directory: %w", kind, err)
		}
		if err := os.MkdirAll(destination, 0o700); err != nil {
			return err
		}
		for _, entry := range entries {
			if !entry.Type().IsRegular() || filepath.Ext(entry.Name()) != ".json" {
				continue
			}
			if err := copyMissing(filepath.Join(source, entry.Name()), filepath.Join(destination, entry.Name())); err != nil {
				return fmt.Errorf("copying legacy %s state: %w", kind, err)
			}
		}
	}
	return nil
}

func copyMissing(source, destination string) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	output, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if os.IsExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(output, input)
	if copyErr == nil {
		copyErr = output.Sync()
	}
	closeErr := output.Close()
	if copyErr != nil || closeErr != nil {
		os.Remove(destination)
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	}
	return nil
}
