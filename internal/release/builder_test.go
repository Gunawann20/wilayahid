package release_test

import (
	"os"
	"path/filepath"
	"testing"

	"wilayahid/internal/release"
)

func TestReleaseBuilder(t *testing.T) {
	tmp := t.TempDir()
	fromDir := filepath.Join(tmp, "from")
	toDir := filepath.Join(tmp, "to")
	outputDir := filepath.Join(tmp, "output")

	copyDir(t, "../validator/testdata", fromDir)
	copyDir(t, "../validator/testdata", toDir)

	builder := release.NewBuilder(outputDir)
	if err := builder.Build(fromDir, toDir, "2026.1", "2026.2", false); err != nil {
		t.Fatalf("build release: %v", err)
	}

	releaseFile := filepath.Join(outputDir, "releases", "2026.2.json")
	migrationFile := filepath.Join(outputDir, "migrations", "2026.1_to_2026.2.json")

	if _, err := os.Stat(releaseFile); err != nil {
		t.Fatalf("missing release file: %v", err)
	}
	if _, err := os.Stat(migrationFile); err != nil {
		t.Fatalf("missing migration file: %v", err)
	}
}

func copyDir(t *testing.T, src, dst string) {
	t.Helper()
	if err := os.MkdirAll(dst, 0o755); err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			copyDir(t, srcPath, dstPath)
			continue
		}

		data, err := os.ReadFile(srcPath)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dstPath, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
