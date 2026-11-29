package filesystem

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

// Transfers: copying and moving whole trees in the background, with
// progress and a way to stop. The plain CopyFile / CopyDir / Move above
// stay for the quick, synchronous cases (undo, bulk rename).

// TransferProgress is told how many bytes were just written and which
// file is being worked on.
type TransferProgress func(written int64, current string)

// chunk is how much is copied between checks for cancellation.
const chunk = 1 << 20

// TreeSize counts the bytes and files under path (a file counts itself).
func TreeSize(path string) (bytes int64, files int) {
	_ = filepath.WalkDir(path, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.Type().IsRegular() {
			if info, err := d.Info(); err == nil {
				bytes += info.Size()
				files++
			}
		}
		return nil
	})
	return bytes, files
}

// CopyTree copies a file or a directory tree from src to dst. When ctx is
// cancelled it stops, removes what it had written of dst, and returns
// ctx's error.
func CopyTree(ctx context.Context, src, dst string, progress TransferProgress) error {
	err := copyTree(ctx, src, dst, progress)
	if err != nil {
		_ = os.RemoveAll(dst) // a half copy is worse than none
	}
	return err
}

func copyTree(ctx context.Context, src, dst string, progress TransferProgress) error {
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	switch {
	case info.Mode()&os.ModeSymlink != 0:
		target, err := os.Readlink(src)
		if err != nil {
			return err
		}
		return os.Symlink(target, dst)
	case info.IsDir():
		if err := os.MkdirAll(dst, info.Mode().Perm()|0o700); err != nil {
			return err
		}
		entries, err := os.ReadDir(src)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if err := copyTree(ctx, filepath.Join(src, e.Name()), filepath.Join(dst, e.Name()), progress); err != nil {
				return err
			}
		}
		return os.Chmod(dst, info.Mode().Perm())
	}
	return copyFileCtx(ctx, src, dst, info, progress)
}

func copyFileCtx(ctx context.Context, src, dst string, info os.FileInfo, progress TransferProgress) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
	if err != nil {
		return err
	}
	buf := make([]byte, chunk)
	for {
		if err := ctx.Err(); err != nil {
			out.Close()
			return err
		}
		n, rerr := in.Read(buf)
		if n > 0 {
			if _, werr := out.Write(buf[:n]); werr != nil {
				out.Close()
				return werr
			}
			if progress != nil {
				progress(int64(n), src)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			out.Close()
			return rerr
		}
	}
	if err := out.Close(); err != nil {
		return err
	}
	_ = os.Chtimes(dst, info.ModTime(), info.ModTime())
	return nil
}

// MoveTree moves src to dst. Within one volume that is a rename; across
// volumes (an external disk, a network share) rename cannot work, so it
// copies and then removes the original — the way Finder does. A
// cancelled cross-volume move leaves the original untouched.
func MoveTree(ctx context.Context, src, dst string, progress TransferProgress) error {
	err := os.Rename(src, dst)
	if err == nil {
		return nil
	}
	if !errors.Is(err, syscall.EXDEV) {
		return err
	}
	if err := CopyTree(ctx, src, dst, progress); err != nil {
		return err
	}
	return os.RemoveAll(src)
}
