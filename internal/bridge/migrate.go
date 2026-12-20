package bridge

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"go.yaml.in/yaml/v3"

	"t3pulse/internal/private"
)

const backupSuffix = ".v1.bak"

var errBackups = errors.New("migration backup found. Stop serve and preserve all files. If interrupted, restore config and state.json from a complete .v1.bak pair. Archive backups before retrying")

func migrationConfig(data []byte) ([]byte, Config, []string, error) {
	file, err := decodeConfig(data)
	if err != nil {
		return nil, Config{}, nil, err
	}
	if file.Version != 0 {
		return nil, Config{}, nil, errors.New("configuration already upgraded")
	}
	file.Version = 2
	encoded, err := yaml.Marshal(file)
	if err != nil {
		return nil, Config{}, nil, ErrConfig
	}
	var overrides []string
	lookup := func(name string) (string, bool) {
		value, ok := os.LookupEnv(name)
		if ok {
			overrides = append(overrides, name)
		}
		return value, ok
	}
	for _, name := range []string{"T3PULSE_CONFIG", "T3PULSE_DATA_DIR"} {
		lookup(name)
	}
	c, err := parse(encoded, lookup)
	if err == nil && c.T3.CLI != "" {
		c.Environment, err = c.T3.LocalID()
	}
	slices.Sort(overrides)
	return encoded, c, overrides, err
}

func Migrate(path, dir string, confirm func(Config, []string) bool) error {
	lock, err := Lock(dir)
	if err != nil {
		return fmt.Errorf("%w. Stop serve before running t3pulse migrate", err)
	}
	defer lock.Close()
	statePath := StatePath(dir)
	for _, root := range []string{filepath.Dir(path), dir} {
		if err := private.CheckWritable(root); err != nil {
			return errors.New("use writable private directories. Check ownership and set the config and state directories to mode 0700")
		}
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("migration needs a regular legacy config file")
	}
	original, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	config, c, overrides, err := migrationConfig(original)
	if err != nil {
		return err
	}
	for _, name := range []string{path, statePath} {
		if _, err := os.Lstat(name + backupSuffix); !errors.Is(err, os.ErrNotExist) {
			return errBackups
		}
	}
	data, err := private.Read(statePath)
	if err != nil {
		return errors.New("restore the original private state.json (mode 0600) before migrating")
	}
	legacy := c
	legacy.Version = 0
	s, err := decodeState(data, legacy)
	if err != nil {
		return err
	}
	s.Version, s.Origin, s.Strategy, s.Allocation = 2, c.Ntfy.URL, c.Routing.Strategy, c.Routing.Allocation
	s.SingleTopic = s.Prefix + "-" + randomTopic()
	if !s.valid() {
		return ErrState
	}
	state, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if !confirm(c, overrides) {
		return errors.New("migration canceled. Keep the original server or use a separate setup with fresh credentials")
	}
	for _, f := range []struct {
		name string
		data []byte
	}{{path, original}, {statePath, data}} {
		current, err := os.ReadFile(f.name)
		if err != nil || !bytes.Equal(current, f.data) {
			return errors.New("files changed during confirmation, check the installation before retrying")
		}
	}
	if err = private.Create(path+backupSuffix, original); err != nil {
		return err
	}
	if err = private.Create(statePath+backupSuffix, data); err != nil {
		return errBackups
	}
	if err = private.Write(statePath, state); err != nil {
		return errBackups
	}
	if err = private.Write(path, config); err != nil {
		return errBackups
	}
	return nil
}
