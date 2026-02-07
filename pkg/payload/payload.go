package payload

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

// Store copies the file to the payload directory and returns its reference
func Store(srcPath, storeDir string) (string, error) {
	if _, err := os.Stat(storeDir); os.IsNotExist(err) {
		if err := os.MkdirAll(storeDir, 0755); err != nil {
			return "", fmt.Errorf("failed to create payload directory: %w", err)
		}
	}

	ext := filepath.Ext(srcPath)
	id := uuid.New().String()
	name := fmt.Sprintf("%s%s", id, ext)
	dstPath := filepath.Join(storeDir, name)

	src, err := os.Open(srcPath)
	if err != nil {
		return "", fmt.Errorf("failed to open source file: %w", err)
	}
	defer func() { _ = src.Close() }()

	dst, err := os.Create(dstPath)
	if err != nil {
		return "", fmt.Errorf("failed to create destination file: %w", err)
	}
	defer func() { _ = dst.Close() }()

	if _, err := io.Copy(dst, src); err != nil {
		return "", fmt.Errorf("failed to copy file: %w", err)
	}

	return name, nil
}

// Cleanup removes payload files older than the specified duration from storeDir.
// If dryRun is true, it only reports what would be deleted.
// Returns the list of removed (or would-be-removed) file names.
func Cleanup(storeDir string, maxAge time.Duration, dryRun bool) ([]string, error) {
	entries, err := os.ReadDir(storeDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read payload directory: %w", err)
	}

	cutoff := time.Now().Add(-maxAge)
	var removed []string

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if info.ModTime().Before(cutoff) {
			if !dryRun {
				path := filepath.Join(storeDir, entry.Name())
				if err := os.Remove(path); err != nil {
					return removed, fmt.Errorf("failed to remove %s: %w", entry.Name(), err)
				}
			}
			removed = append(removed, entry.Name())
		}
	}

	return removed, nil
}
func Fetch(ref, storeDir string) (string, error) {
	path := filepath.Join(storeDir, ref)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return "", fmt.Errorf("payload not found: %s", ref)
	}
	return path, nil
}
