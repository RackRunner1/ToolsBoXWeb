package config

import (
	"os"
	"path/filepath"
	"testing"
)

func setRequiredEnv(t *testing.T) {
	t.Helper()
	t.Setenv("TBXM_HOST", "127.0.0.1")
	t.Setenv("TBXM_PORT", "8080")
	t.Setenv("TBXM_ROOT", t.TempDir())
	t.Setenv("TBXM_COMPRESSION", "true")
	t.Setenv("TBXM_MAINTENANCE", "false")
}

func TestLoadMaintenance(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("TBXM_MAINTENANCE", "true")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Maintenance {
		t.Error("Maintenance = false; want true")
	}
}

func TestLoadMaintenanceFalse(t *testing.T) {
	setRequiredEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Maintenance {
		t.Error("Maintenance = true; want false")
	}
}

func TestLoadMaintenanceRejectsInvalidValue(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("TBXM_MAINTENANCE", "yes")

	if _, err := Load(); err == nil {
		t.Error("Load() succeeded; want an error for an invalid boolean")
	}
}

func TestLoadRejectsInvalidPort(t *testing.T) {
	for _, value := range []string{"0", "65536", "-1", "abc", "80a", " 80", "+80"} {
		t.Run(value, func(t *testing.T) {
			setRequiredEnv(t)
			t.Setenv("TBXM_PORT", value)

			if _, err := Load(); err == nil {
				t.Errorf("Load() with TBXM_PORT=%q succeeded; want an error", value)
			}
		})
	}
}

func TestLoadAcceptsValidPorts(t *testing.T) {
	for _, value := range []string{"1", "8000", "65535"} {
		t.Run(value, func(t *testing.T) {
			setRequiredEnv(t)
			t.Setenv("TBXM_PORT", value)

			cfg, err := Load()
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Port != value {
				t.Errorf("Port = %q; want %q", cfg.Port, value)
			}
		})
	}
}

func TestLoadRequiresVariablesExceptAllowDotfiles(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("TBXM_ALLOW_DOTFILES", "")

	if _, err := Load(); err != nil {
		t.Errorf("Load() with empty TBXM_ALLOW_DOTFILES = %v; want success", err)
	}

	for _, key := range []string{
		"TBXM_HOST",
		"TBXM_PORT",
		"TBXM_ROOT",
		"TBXM_COMPRESSION",
		"TBXM_MAINTENANCE",
	} {
		t.Run(key, func(t *testing.T) {
			setRequiredEnv(t)
			t.Setenv(key, "")

			if _, err := Load(); err == nil {
				t.Errorf("Load() without %s succeeded; want an error", key)
			}
		})
	}
}

func TestLoadRejectsApacheFiles(t *testing.T) {
	for _, value := range []string{".htaccess", ".htpasswd", ".nojekyll,.HTPasswd"} {
		t.Run(value, func(t *testing.T) {
			setRequiredEnv(t)
			t.Setenv("TBXM_ALLOW_DOTFILES", value)

			if _, err := Load(); err == nil {
				t.Errorf("Load() with TBXM_ALLOW_DOTFILES=%q succeeded; want an error", value)
			}
		})
	}
}

func TestLoadRejectsFilesystemRoot(t *testing.T) {
	link := filepath.Join(t.TempDir(), "root")
	if err := os.Symlink("/", link); err != nil {
		t.Skip(err)
	}
	for _, value := range []string{"/", "//", "/..", link} {
		t.Run(value, func(t *testing.T) {
			setRequiredEnv(t)
			t.Setenv("TBXM_ROOT", value)

			if _, err := Load(); err == nil {
				t.Errorf("Load() with TBXM_ROOT=%q succeeded; want an error", value)
			}
		})
	}
}
