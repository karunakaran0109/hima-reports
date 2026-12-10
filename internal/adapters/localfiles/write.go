package localfiles

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// WriteFixture writes one artifact beneath a chosen development root. Production
// output publication still requires durable intents, leases and custody policy.
func WriteFixture(root, name string, data []byte) (string, error) {
	if root == "" || name == "" || name != filepath.Base(name) || strings.Contains(name, "..") {
		return "", errors.New("invalid output root or name")
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return "", err
	}
	absolute, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	info, err := os.Lstat(absolute)
	if err != nil {
		return "", err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("output root must be a directory")
	}
	if info.Mode().Perm()&0077 != 0 {
		return "", errors.New("output root must be private to its owner")
	}
	var id [12]byte
	if _, err = rand.Read(id[:]); err != nil {
		return "", err
	}
	key := hex.EncodeToString(id[:]) + "-" + name
	path := filepath.Join(absolute, key)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "", err
	}
	ok := false
	defer func() {
		f.Close()
		if !ok {
			os.Remove(path)
		}
	}()
	if _, err = f.Write(data); err != nil {
		return "", err
	}
	if err = f.Sync(); err != nil {
		return "", err
	}
	if err = f.Close(); err != nil {
		return "", err
	}
	ok = true
	return path, nil
}
func Extension(format string) (string, error) {
	switch format {
	case "csv", "xlsx", "pdf":
		return format, nil
	default:
		return "", fmt.Errorf("unsupported format %q", format)
	}
}
