package config

import "testing"

func TestLoadMaintenance(t *testing.T) {
	t.Setenv("TBXM_ROOT", t.TempDir())
	t.Setenv("TBXM_MAINTENANCE", "true")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Maintenance {
		t.Error("Maintenance = false; want true")
	}
}

func TestLoadMaintenanceDefaultsToFalse(t *testing.T) {
	t.Setenv("TBXM_ROOT", t.TempDir())
	t.Setenv("TBXM_MAINTENANCE", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Maintenance {
		t.Error("Maintenance = true; want false")
	}
}

func TestLoadMaintenanceRejectsInvalidValue(t *testing.T) {
	t.Setenv("TBXM_ROOT", t.TempDir())
	t.Setenv("TBXM_MAINTENANCE", "yes")

	if _, err := Load(); err == nil {
		t.Error("Load() succeeded; want an error for an invalid boolean")
	}
}
