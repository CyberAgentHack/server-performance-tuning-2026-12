package config

import (
	"testing"
	"time"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestNewConfigDefaults(t *testing.T) {
	cfg, err := NewConfig(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "9090" || cfg.DataDir != "" {
		t.Errorf("port/datadir = %q %q", cfg.Port, cfg.DataDir)
	}
	if cfg.Ads.Base != 100*time.Millisecond || cfg.Views.Base != 150*time.Millisecond || cfg.Recommend.Base != 250*time.Millisecond {
		t.Errorf("base = %v %v %v", cfg.Ads.Base, cfg.Views.Base, cfg.Recommend.Base)
	}
	if cfg.Ads.Jitter != 0.3 || cfg.Ads.TailRatio != 0.02 || cfg.Ads.TailFactor != 2 {
		t.Errorf("ads = %+v", cfg.Ads)
	}
}

func TestNewConfigOverrides(t *testing.T) {
	cfg, err := NewConfig(env(map[string]string{
		"EXTERNAL_PORT": "1234", "EXTERNAL_DATA_DIR": "/data",
		"EXTERNAL_RECOMMEND_BASE_MS": "400", "EXTERNAL_JITTER_RATIO": "0.1", "EXTERNAL_TAIL_RATIO": "0", "EXTERNAL_TAIL_FACTOR": "3",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "1234" || cfg.DataDir != "/data" || cfg.Recommend.Base != 400*time.Millisecond {
		t.Errorf("cfg = %+v", cfg)
	}
	if cfg.Views.Jitter != 0.1 || cfg.Views.TailRatio != 0 || cfg.Views.TailFactor != 3 {
		t.Errorf("views = %+v", cfg.Views)
	}
}

func TestNewConfigInvalid(t *testing.T) {
	for name, m := range map[string]map[string]string{
		"not a number":     {"EXTERNAL_ADS_BASE_MS": "abc"},
		"negative base":    {"EXTERNAL_VIEWS_BASE_MS": "-1"},
		"jitter too large": {"EXTERNAL_JITTER_RATIO": "1"},
		"tail ratio":       {"EXTERNAL_TAIL_RATIO": "1.5"},
		"tail factor":      {"EXTERNAL_TAIL_FACTOR": "0.5"},
	} {
		if _, err := NewConfig(env(m)); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}
