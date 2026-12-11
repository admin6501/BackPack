package manage

import (
	"archive/tar"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func writeLocalArchive(t *testing.T, path, entry, body string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: entry, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte(body)); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestLocalUpdateRefusesWritableDirectories(t *testing.T) {
	for _, mode := range []os.FileMode{0o777, 0o757, 0o775, 0o1777} {
		dir := t.TempDir()
		writeLocalArchive(t, filepath.Join(dir, LocalAssetName()), "VERSION", "v9.9.9")
		if err := os.Chmod(dir, mode); err != nil {
			t.Fatal(err)
		}
		withLocalDirs(t, dir)
		if u, ok := FindLocalUpdate(); ok {
			t.Errorf("mode %o: offered %s from a directory others can write", mode, u.Path)
		}
	}
}

func TestLocalUpdateReadsVersionMetadata(t *testing.T) {
	dir := t.TempDir()
	writeLocalArchive(t, filepath.Join(dir, LocalAssetName()), "VERSION", "v9.9.9\n")
	withLocalDirs(t, dir)
	u, ok := FindLocalUpdate()
	if !ok || u.Version != "v9.9.9" {
		t.Fatalf("local archive = %#v, found = %t", u, ok)
	}
}

func TestLocalUpdateRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(t.TempDir(), LocalAssetName())
	writeLocalArchive(t, archive, "VERSION", "v9.9.9")
	if err := os.Symlink(archive, filepath.Join(dir, LocalAssetName())); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	withLocalDirs(t, dir)
	if u, ok := FindLocalUpdate(); ok {
		t.Fatalf("offered symlinked archive %s", u.Path)
	}
}

// The working directory is not a place an update is taken from at all.
func TestTheWorkingDirectoryIsNotSearched(t *testing.T) {
	for _, d := range localUpdateDirsFn() {
		if d == "." || d == "" {
			t.Fatalf("the search list contains %q, the caller's working directory", d)
		}
	}
}
