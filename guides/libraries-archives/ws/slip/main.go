package main

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/mholt/archives"
)

func check(err error) {
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}

// naive does what the README's "extract" example leaves to you, in the
// most obvious way: join the name in the archive onto the folder.
func naive(ctx context.Context, tarPath, dest string) error {
	in, err := os.Open(tarPath)
	if err != nil {
		return err
	}
	defer in.Close()
	return archives.Tar{}.Extract(ctx, in, func(ctx context.Context, f archives.FileInfo) error {
		target := filepath.Join(dest, f.NameInArchive)
		if f.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return copyOut(f, func() (io.WriteCloser, error) { return os.Create(target) })
	})
}

// careful does the same through an os.Root, which refuses to leave dest.
func careful(ctx context.Context, tarPath, dest string) error {
	root, err := os.OpenRoot(dest)
	if err != nil {
		return err
	}
	defer root.Close()
	in, err := os.Open(tarPath)
	if err != nil {
		return err
	}
	defer in.Close()
	return archives.Tar{}.Extract(ctx, in, func(ctx context.Context, f archives.FileInfo) error {
		if f.IsDir() {
			return root.MkdirAll(f.NameInArchive, 0o755)
		}
		if err := root.MkdirAll(path.Dir(f.NameInArchive), 0o755); err != nil {
			fmt.Printf("  refused %q: %v\n", f.NameInArchive, err)
			return nil
		}
		err := copyOut(f, func() (io.WriteCloser, error) { return root.Create(f.NameInArchive) })
		if err != nil {
			fmt.Printf("  refused %q: %v\n", f.NameInArchive, err)
		}
		return nil
	})
}

func copyOut(f archives.FileInfo, create func() (io.WriteCloser, error)) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	w, err := create()
	if err != nil {
		return err
	}
	if _, err := io.Copy(w, r); err != nil {
		w.Close()
		return err
	}
	return w.Close()
}

// tree prints every file under dir.
func tree(dir string) {
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			fmt.Println("  ", p)
		}
		return nil
	})
}

func main() {
	ctx := context.Background()
	tmp, err := os.MkdirTemp("", "archives")
	check(err)
	defer os.RemoveAll(tmp)
	check(os.Chdir(tmp))

	check(os.WriteFile("good.txt", []byte("an honest file\n"), 0o644))
	check(os.WriteFile("bad.txt", []byte("not so honest\n"), 0o644))

	// Name two files in the archive. The second one climbs out of its folder.
	files, err := archives.FilesFromDisk(ctx, nil, map[string]string{"good.txt": "docs/good.txt"})
	check(err)
	more, err := archives.FilesFromDisk(ctx, nil, map[string]string{"bad.txt": "../escaped.txt"})
	check(err)
	files = append(files, more...)

	out, err := os.Create("evil.tar")
	check(err)
	check(archives.Tar{}.Archive(ctx, out, files))
	check(out.Close())
	check(os.RemoveAll("good.txt"))
	check(os.RemoveAll("bad.txt"))

	check(os.MkdirAll("work/naive/dest", 0o755))
	check(os.MkdirAll("work/careful/dest", 0o755))

	fmt.Println("naive extract into work/naive/dest:")
	check(naive(ctx, "evil.tar", "work/naive/dest"))
	tree("work/naive")

	fmt.Println("extract through os.Root into work/careful/dest:")
	check(careful(ctx, "evil.tar", "work/careful/dest"))
	tree("work/careful")
}
