package payload

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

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

// Fetch returns the absolute path to the payload
func Fetch(ref, storeDir string) (string, error) {
	path := filepath.Join(storeDir, ref)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return "", fmt.Errorf("payload not found: %s", ref)
	}
	return path, nil
}
