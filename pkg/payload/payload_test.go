package payload

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStore_CreatesFile(t *testing.T) {
	tmpDir := t.TempDir()
	storeDir := filepath.Join(tmpDir, "payloads")

	// Create source file
	srcPath := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(srcPath, []byte("test content"), 0644); err != nil {
		t.Fatalf("Failed to write file: %v", err)
	}

	ref, err := Store(srcPath, storeDir)
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}

	if ref == "" {
		t.Error("expected non-empty reference")
	}

	// Reference should have .txt extension
	if !strings.HasSuffix(ref, ".txt") {
		t.Errorf("expected .txt extension, got %s", ref)
	}

	// File should exist in store
	storedPath := filepath.Join(storeDir, ref)
	if _, err := os.Stat(storedPath); os.IsNotExist(err) {
		t.Error("stored file should exist")
	}

	// Content should match
	content, _ := os.ReadFile(storedPath)
	if string(content) != "test content" {
		t.Errorf("expected 'test content', got '%s'", string(content))
	}
}

func TestStore_CreatesDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	storeDir := filepath.Join(tmpDir, "new", "nested", "dir")

	srcPath := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(srcPath, []byte("content"), 0644); err != nil {
		t.Fatalf("Failed to write file: %v", err)
	}

	_, err := Store(srcPath, storeDir)
	if err != nil {
		t.Fatalf("Store should create nested directories: %v", err)
	}

	// Directory should exist
	if _, err := os.Stat(storeDir); os.IsNotExist(err) {
		t.Error("store directory should exist")
	}
}

func TestStore_PreservesExtension(t *testing.T) {
	tmpDir := t.TempDir()
	storeDir := filepath.Join(tmpDir, "payloads")

	tests := []struct {
		filename string
		ext      string
	}{
		{"file.pdf", ".pdf"},
		{"image.png", ".png"},
		{"data.json", ".json"},
		{"noext", ""},
	}

	for _, tc := range tests {
		srcPath := filepath.Join(tmpDir, tc.filename)
		if err := os.WriteFile(srcPath, []byte("content"), 0644); err != nil {
			t.Fatalf("Failed to write file: %v", err)
		}

		ref, err := Store(srcPath, storeDir)
		if err != nil {
			t.Fatalf("Store failed for %s: %v", tc.filename, err)
		}

		if !strings.HasSuffix(ref, tc.ext) {
			t.Errorf("expected extension %s for %s, got %s", tc.ext, tc.filename, ref)
		}
	}
}

func TestStore_SourceNotFound(t *testing.T) {
	tmpDir := t.TempDir()
	storeDir := filepath.Join(tmpDir, "payloads")

	_, err := Store("/nonexistent/file.txt", storeDir)
	if err == nil {
		t.Error("expected error for nonexistent source")
	}
}

func TestStore_UniqueReferences(t *testing.T) {
	tmpDir := t.TempDir()
	storeDir := filepath.Join(tmpDir, "payloads")

	srcPath := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(srcPath, []byte("content"), 0644); err != nil {
		t.Fatalf("Failed to write file: %v", err)
	}

	ref1, _ := Store(srcPath, storeDir)
	ref2, _ := Store(srcPath, storeDir)

	if ref1 == ref2 {
		t.Error("expected unique references for each store")
	}
}

func TestFetch_ReturnsPath(t *testing.T) {
	tmpDir := t.TempDir()
	storeDir := filepath.Join(tmpDir, "payloads")
	if err := os.MkdirAll(storeDir, 0755); err != nil {
		t.Fatalf("Failed to mkdir: %v", err)
	}

	// Create a file in store
	ref := "abc123.txt"
	if err := os.WriteFile(filepath.Join(storeDir, ref), []byte("content"), 0644); err != nil {
		t.Fatalf("Failed to write file: %v", err)
	}

	path, err := Fetch(ref, storeDir)
	if err != nil {
		t.Fatalf("Fetch failed: %v", err)
	}

	expected := filepath.Join(storeDir, ref)
	if path != expected {
		t.Errorf("expected %s, got %s", expected, path)
	}
}

func TestFetch_NotFound(t *testing.T) {
	tmpDir := t.TempDir()
	storeDir := filepath.Join(tmpDir, "payloads")
	if err := os.MkdirAll(storeDir, 0755); err != nil {
		t.Fatalf("Failed to mkdir: %v", err)
	}

	_, err := Fetch("nonexistent.txt", storeDir)
	if err == nil {
		t.Error("expected error for nonexistent payload")
	}
}

func TestStoreAndFetch_RoundTrip(t *testing.T) {
	tmpDir := t.TempDir()
	storeDir := filepath.Join(tmpDir, "payloads")

	// Create and store
	srcPath := filepath.Join(tmpDir, "original.txt")
	originalContent := "Hello, World!"
	if err := os.WriteFile(srcPath, []byte(originalContent), 0644); err != nil {
		t.Fatalf("Failed to write file: %v", err)
	}

	ref, err := Store(srcPath, storeDir)
	if err != nil {
		t.Fatalf("Store failed: %v", err)
	}

	// Fetch
	path, err := Fetch(ref, storeDir)
	if err != nil {
		t.Fatalf("Fetch failed: %v", err)
	}

	// Verify content
	content, _ := os.ReadFile(path)
	if string(content) != originalContent {
		t.Errorf("expected '%s', got '%s'", originalContent, string(content))
	}
}
