package engine

import (
	"archive/tar"
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A symlink followed by a folder entry of the same name must not reach the link's target:
// the folder's mode and time would be applied outside the destination.
func TestFolderEntryDoesNotFollowSymlink(t *testing.T) {
	for _, kind := range []string{"tar", "zip"} {
		t.Run(kind, func(t *testing.T) {
			tmp := t.TempDir()
			outside := filepath.Join(tmp, "outside")
			must(t, os.Mkdir(outside, 0o700))
			archive := filepath.Join(tmp, "evil."+kind)
			f, err := os.Create(archive)
			must(t, err)
			when := time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)
			if kind == "tar" {
				w := tar.NewWriter(f)
				must(t, w.WriteHeader(&tar.Header{Name: "link", Typeflag: tar.TypeSymlink, Linkname: outside}))
				must(t, w.WriteHeader(&tar.Header{Name: "link/", Typeflag: tar.TypeDir, Mode: 0o777, ModTime: when}))
				must(t, w.Close())
			} else {
				w := zip.NewWriter(f)
				h := &zip.FileHeader{Name: "link"}
				h.SetMode(os.ModeSymlink | 0o777)
				e, err := w.CreateHeader(h)
				must(t, err)
				_, err = e.Write([]byte(outside))
				must(t, err)
				h = &zip.FileHeader{Name: "link/", Modified: when}
				h.SetMode(os.ModeDir | 0o777)
				_, err = w.CreateHeader(h)
				must(t, err)
				must(t, w.Close())
			}
			must(t, f.Close())
			_, _ = Extract(context.Background(), archive, ExtractOptions{DestDir: filepath.Join(tmp, "out")}, nil)
			st, err := os.Stat(outside)
			must(t, err)
			if st.Mode().Perm() != 0o700 || st.ModTime().Equal(when) {
				t.Fatalf("the archive changed a folder outside the destination: %v %v", st.Mode(), st.ModTime())
			}
		})
	}
}

// The other way round: an empty folder that a later symlink replaces keeps its time to itself.
func TestFolderTimesDoNotFollowSymlink(t *testing.T) {
	tmp := t.TempDir()
	outside := filepath.Join(tmp, "outside")
	must(t, os.Mkdir(outside, 0o700))
	archive := filepath.Join(tmp, "evil.tar")
	f, err := os.Create(archive)
	must(t, err)
	when := time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)
	w := tar.NewWriter(f)
	must(t, w.WriteHeader(&tar.Header{Name: "x/", Typeflag: tar.TypeDir, Mode: 0o755, ModTime: when}))
	must(t, w.WriteHeader(&tar.Header{Name: "x", Typeflag: tar.TypeSymlink, Linkname: outside}))
	must(t, w.Close())
	must(t, f.Close())
	_, _ = Extract(context.Background(), archive, ExtractOptions{DestDir: filepath.Join(tmp, "out")}, nil)
	st, err := os.Stat(outside)
	must(t, err)
	if st.ModTime().Equal(when) {
		t.Fatal("the archive changed the time of a folder outside the destination")
	}
}
