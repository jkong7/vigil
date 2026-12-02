package repos

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestInspectUsesRenamedFileMtime(t *testing.T) {
	dir := t.TempDir()
	run(t, dir, "git", "init", "-q")
	old := filepath.Join(dir, "old.txt")
	if err := os.WriteFile(old, []byte("tracked\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run(t, dir, "git", "add", "old.txt")
	run(t, dir, "git", "commit", "-qm", "initial")
	name := "new -> name\n.txt"
	run(t, dir, "git", "mv", "--", "old.txt", name)
	want := time.Now().Add(time.Hour).Truncate(time.Second)
	if err := os.Chtimes(filepath.Join(dir, name), want, want); err != nil {
		t.Fatal(err)
	}

	repo := Inspect(context.Background(), dir, want)
	if !repo.Touched.Equal(want) {
		t.Fatalf("Touched = %s, want renamed file mtime %s", repo.Touched, want)
	}
}
