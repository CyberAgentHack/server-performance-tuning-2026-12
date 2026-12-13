package config

import (
	"fmt"

	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/db/config"
	"github.com/CyberAgentHack/server-performance-tuning-2026-12/pkg/errcode"
)

type Config struct {
	DBConfig            *config.DBConfig
	ValkeyEndpoint      string
	ExternalAPIEndpoint string
	TraceConfig         *TraceConfig
}

func NewConfig(env string, dbSecretName string, valkeyEndpoint string, externalAPIEndpoint string) (*Config, error) {
	var cfg *Config
	switch env {
	case "prd":
		cfg = &Config{
			DBConfig: &config.DBConfig{
				SecretsManagerDBConfig: &config.SecretsManagerDBConfig{
					SecretID: dbSecretName,
				},
			},
			ValkeyEndpoint:      valkeyEndpoint,
			ExternalAPIEndpoint: externalAPIEndpoint,
			TraceConfig: &TraceConfig{
				EnableTracing: true,
			},
		}
	case "local":
		cfg = &Config{
			DBConfig: &config.DBConfig{
				RawDBConfig: &config.RawDBConfig{
					Username: "root",
					Password: "",
					Host:     "localhost",
					Port:     3306,
					DB:       "wsperf",
				},
			},
			ValkeyEndpoint:      "localhost:6379",
			ExternalAPIEndpoint: "http://localhost:9090",
			TraceConfig: &TraceConfig{
				EnableTracing: false,
			},
		}
	case "docker":
		// docker compose のネットワーク内で、アプリ自身もコンテナとして動かす場合
		cfg = &Config{
			DBConfig: &config.DBConfig{
				RawDBConfig: &config.RawDBConfig{
					Username: "root",
					Password: "",
					Host:     "mysql",
					Port:     3306,
					DB:       "wsperf",
				},
			},
			ValkeyEndpoint:      "valkey:6379",
			ExternalAPIEndpoint: "http://external-api:9090",
			TraceConfig: &TraceConfig{
				EnableTracing: false,
			},
		}
	default:
		return nil, errcode.New(fmt.Errorf("unknown Environment: %s", env))
	}

	return cfg, nil
}

type TraceConfig struct {
	EnableTracing bool `json:"enable_tracing"`
}
