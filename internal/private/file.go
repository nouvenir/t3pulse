package private

import (
	"errors"
	"os"
	"path/filepath"
)

func Directory(dir string) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return errors.New("private directory must have mode 0700")
	}
	return nil
}

func Read(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return nil, errors.New("private file must have mode 0600")
	}
	return os.ReadFile(path)
}

func CheckWritable(dir string) error {
	if err := Directory(dir); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".check-*")
	if err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Remove(f.Name())
}

func Create(path string, data []byte) error {
	return write(path, data, os.Link)
}

func Write(path string, data []byte) error {
	return write(path, data, os.Rename)
}

func write(path string, data []byte, commit func(string, string) error) error {
	if err := Directory(filepath.Dir(path)); err != nil {
		return err
	}
	return save(path, data, commit)
}

func CreateInSharedDir(path string, data []byte) error {
	return save(path, data, os.Link)
}

func save(path string, data []byte, commit func(string, string) error) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".save-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = commit(f.Name(), path); err != nil {
		return err
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
