package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Config struct {
	Host string
	Port string
	Root string

	AllowDotfiles []string

	Compression bool

	Maintenance bool
}

func Load() (Config, error) {
	cfg := Config{}

	var err error
	if cfg.Host, err = requiredEnv("TBXM_HOST"); err != nil {
		return Config{}, err
	}
	if cfg.Port, err = requiredEnv("TBXM_PORT"); err != nil {
		return Config{}, err
	}
	port, err := strconv.ParseUint(cfg.Port, 10, 16)
	if err != nil || port == 0 {
		return Config{}, errors.New("TBXM_PORT must be an integer between 1 and 65535")
	}
	cfg.Port = strconv.FormatUint(port, 10)
	if cfg.Root, err = requiredEnv("TBXM_ROOT"); err != nil {
		return Config{}, err
	}

	info, err := os.Stat(cfg.Root)
	if err != nil || !info.IsDir() {
		return Config{}, errors.New("TBXM_ROOT must point to an existing directory")
	}

	if isFilesystemRoot(cfg.Root) {
		return Config{}, errors.New("TBXM_ROOT must not be the filesystem root")
	}

	cfg.AllowDotfiles, err = dotfilesFromEnv("TBXM_ALLOW_DOTFILES")
	if err != nil {
		return Config{}, err
	}
	if cfg.Compression, err = requiredBool("TBXM_COMPRESSION"); err != nil {
		return Config{}, err
	}
	if cfg.Maintenance, err = requiredBool("TBXM_MAINTENANCE"); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// isFilesystemRoot also catches relative paths and symlinks leading to "/".
func isFilesystemRoot(dir string) bool {
	resolved, err := filepath.Abs(dir)
	if err == nil {
		resolved, err = filepath.EvalSymlinks(resolved)
	}
	return err == nil && filepath.Dir(resolved) == resolved
}

func requiredEnv(key string) (string, error) {
	value := os.Getenv(key)
	if value == "" {
		return "", fmt.Errorf("%s must be set", key)
	}
	return value, nil
}

func requiredBool(key string) (bool, error) {
	value, err := requiredEnv(key)
	if err != nil {
		return false, err
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s must be true or false", key)
	}
	return parsed, nil
}

func dotfilesFromEnv(key string) ([]string, error) {
	var names []string
	for _, name := range strings.Split(os.Getenv(key), ",") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if !strings.HasPrefix(name, ".") || strings.ContainsAny(name, "/\\") || name == "." || name == ".." {
			return nil, fmt.Errorf("%s entries must be dot-prefixed names without slashes, got %q", key, name)
		}
		if strings.HasPrefix(strings.ToLower(name), ".ht") {
			return nil, fmt.Errorf("%s cannot allow .ht* files, got %q", key, name)
		}
		names = append(names, name)
	}
	return names, nil
}
