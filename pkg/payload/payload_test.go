package payload

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

func TestCleanup_RemovesOldFiles(t *testing.T) {
	storeDir := t.TempDir()

	// Create an "old" file by setting its mod time to 2 hours ago
	oldFile := filepath.Join(storeDir, "old-payload.txt")
	if err := os.WriteFile(oldFile, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	oldTime := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(oldFile, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}

	// Create a "new" file
	newFile := filepath.Join(storeDir, "new-payload.txt")
	if err := os.WriteFile(newFile, []byte("new"), 0644); err != nil {
		t.Fatal(err)
	}

	// Cleanup files older than 1 hour
	removed, err := Cleanup(storeDir, 1*time.Hour, false)
	if err != nil {
		t.Fatalf("Cleanup failed: %v", err)
	}

	if len(removed) != 1 {
		t.Errorf("expected 1 file removed, got %d", len(removed))
	}
	if len(removed) == 1 && removed[0] != "old-payload.txt" {
		t.Errorf("expected 'old-payload.txt' removed, got %q", removed[0])
	}

	// Old file should be gone
	if _, err := os.Stat(oldFile); !os.IsNotExist(err) {
		t.Error("expected old file to be removed")
	}

	// New file should still exist
	if _, err := os.Stat(newFile); os.IsNotExist(err) {
		t.Error("expected new file to still exist")
	}
}

func TestCleanup_DryRunDoesNotDelete(t *testing.T) {
	storeDir := t.TempDir()

	// Create an "old" file
	oldFile := filepath.Join(storeDir, "old-payload.txt")
	if err := os.WriteFile(oldFile, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	oldTime := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(oldFile, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}

	// Dry run
	removed, err := Cleanup(storeDir, 1*time.Hour, true)
	if err != nil {
		t.Fatalf("Cleanup failed: %v", err)
	}

	if len(removed) != 1 {
		t.Errorf("expected 1 file to be reported, got %d", len(removed))
	}

	// File should still exist
	if _, err := os.Stat(oldFile); os.IsNotExist(err) {
		t.Error("expected file to still exist in dry-run mode")
	}
}

func TestCleanup_EmptyDirectory(t *testing.T) {
	storeDir := t.TempDir()

	removed, err := Cleanup(storeDir, 1*time.Hour, false)
	if err != nil {
		t.Fatalf("Cleanup failed: %v", err)
	}

	if len(removed) != 0 {
		t.Errorf("expected 0 removed, got %d", len(removed))
	}
}

func TestCleanup_NonexistentDirectory(t *testing.T) {
	removed, err := Cleanup("/nonexistent/dir", 1*time.Hour, false)
	if err != nil {
		t.Fatalf("Cleanup should handle nonexistent dir gracefully: %v", err)
	}
	if len(removed) != 0 {
		t.Errorf("expected 0 removed, got %d", len(removed))
	}
}
