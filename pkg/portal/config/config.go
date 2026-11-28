package config

import (
	"fmt"
	"os"
)

type Config struct {
	ListenAddr        string
	DBPath            string
	Namespace         string
	AccessURL         string
	CABundleNamespace string
	CABundleName      string
	CABundleKey       string
}

func FromEnv() (*Config, error) {
	cfg := &Config{
		ListenAddr:        envOr("PORTAL_LISTEN_ADDR", ":8080"),
		DBPath:            envOr("PORTAL_DB_PATH", "/data/portal.db"),
		Namespace:         envOr("PORTAL_NAMESPACE", "wildwest"),
		AccessURL:         os.Getenv("PORTAL_ACCESS_URL"),
		CABundleNamespace: os.Getenv("PORTAL_CABUNDLE_NAMESPACE"),
		CABundleName:      os.Getenv("PORTAL_CABUNDLE_NAME"),
		CABundleKey:       os.Getenv("PORTAL_CABUNDLE_KEY"),
	}
	if cfg.DBPath == "" {
		return nil, fmt.Errorf("PORTAL_DB_PATH is empty")
	}
	if cfg.AccessURL == "" {
		return nil, fmt.Errorf("PORTAL_ACCESS_URL is empty")
	}
	return cfg, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
