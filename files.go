package main

import (
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/gofrs/flock"
)

func rev(data string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(data))) }
func validName(n string) bool {
	return n != "" && !strings.HasPrefix(n, ".") && !strings.ContainsAny(n, "/\\:") && strings.IndexFunc(n, unicode.IsControl) < 0 && filepath.IsLocal(n)
}

// Resolve each component beneath an already approved root.
func check(r *os.Root, p string, dir, allowMissing bool) error {
	if r == nil {
		return missing
	}
	if p == "" && dir {
		return nil
	}
	if !fs.ValidPath(p) {
		return invalid
	}
	parts := strings.Split(p, "/")
	for i, n := range parts {
		if !validName(n) {
			return invalid
		}
		info, err := r.Lstat(strings.Join(parts[:i+1], "/"))
		if os.IsNotExist(err) && allowMissing {
			continue
		}
		if err != nil || info.Mode()&os.ModeSymlink != 0 {
			return missing
		}
		if dir || i < len(parts)-1 {
			if !info.IsDir() {
				return missing
			}
		} else if !info.Mode().IsRegular() {
			return missing
		}
	}
	return nil
}
func folder(p string) string {
	d := path.Dir(p)
	if d == "." {
		return ""
	}
	return d
}
func read(r *os.Root, p string) (string, error) {
	if e := check(r, p, false, false); e != nil {
		return "", e
	}
	b, e := r.ReadFile(p)
	return string(b), e
}
func lock(r *os.Root) (func(), error) {
	if r == nil {
		return nil, missing
	}
	dir, e := os.UserCacheDir()
	if e != nil {
		return nil, e
	}
	dir = filepath.Join(dir, "wolfe", "locks")
	if e = os.MkdirAll(dir, 0700); e != nil {
		return nil, e
	}
	l := flock.New(filepath.Join(dir, rev(strings.ToLower(r.Name()))+".lock"))
	if e = l.Lock(); e != nil {
		return nil, e
	}
	return func() { l.Close() }, nil
}
func verify(r *os.Root, p, revision string) (fs.FileMode, error) {
	if e := check(r, p, false, false); e != nil {
		return 0, e
	}
	info, e := r.Lstat(p)
	if e != nil {
		return 0, e
	}
	if !singleLink(r, p, info) {
		return 0, unsafeEdit
	}
	b, e := r.ReadFile(p)
	if e != nil {
		return 0, e
	}
	if rev(string(b)) != revision {
		return 0, conflict
	}
	return info.Mode().Perm(), nil
}

// Use a sibling temporary file. Link publishes new destinations without replacement.
func save(r *os.Root, old, p, revision, data string) error {
	d := folder(p)
	if e := check(r, p, false, true); e != nil {
		return e
	}
	mode := fs.FileMode(0600)
	if old != "" {
		var e error
		mode, e = verify(r, old, revision)
		if e != nil {
			return e
		}
	}
	if d != "" {
		if e := r.MkdirAll(d, 0700); e != nil {
			return e
		}
	}
	if old != p {
		entries, e := fs.ReadDir(r.FS(), path.Dir(p))
		if e != nil {
			return e
		}
		for _, f := range entries {
			if strings.EqualFold(f.Name(), path.Base(p)) {
				return collision
			}
		}
	}
	tmp := path.Join(d, ".wolfe-"+rand.Text())
	f, e := r.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if e != nil {
		return e
	}
	defer r.Remove(tmp)
	_, e = f.WriteString(data)
	if e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	if old != "" {
		if _, e = verify(r, old, revision); e != nil {
			return e
		}
	}
	if old == p {
		return r.Rename(tmp, p)
	}
	if e = r.Link(tmp, p); os.IsExist(e) {
		return collision
	} else if e != nil {
		return e
	}
	if old != "" {
		if _, e = verify(r, old, revision); e != nil {
			return e
		}
		return r.Remove(old)
	}
	return nil
}
