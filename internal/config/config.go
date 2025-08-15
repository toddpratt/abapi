package config

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	ListenAddr     string   `yaml:"listen_addr"`
	JWTSecret      string   `yaml:"jwt_secret"`
	DBConnString   string   `yaml:"db_conn"`
	AllowedOrigins []string `yaml:"allowed_origins"`
}

func Load() Config {
	cfg := Config{
		ListenAddr:   getEnv("LISTEN_ADDR", ":8080"),
		JWTSecret:    getEnv("JWT_SECRET", ""),
		DBConnString: getEnv("DB_CONN", ""),
	}

	configFile := os.Getenv("CONFIG_FILE")
	if configFile != "" {
		f, err := os.Open(configFile)
		if err != nil {
			fmt.Printf("Warning: could not open config file %s: %v\n", configFile, err)
		} else {
			defer f.Close()

			decoder := yaml.NewDecoder(f)
			fileCfg := Config{}
			if err := decoder.Decode(&fileCfg); err != nil {
				fmt.Printf("Warning: could not parse config file: %v\n", err)
			} else {
				if fileCfg.ListenAddr != "" {
					cfg.ListenAddr = fileCfg.ListenAddr
				}
				if fileCfg.JWTSecret != "" {
					cfg.JWTSecret = fileCfg.JWTSecret
				}
				if fileCfg.DBConnString != "" {
					cfg.DBConnString = fileCfg.DBConnString
				}
				if len(fileCfg.AllowedOrigins) > 0 {
					cfg.AllowedOrigins = fileCfg.AllowedOrigins
				}
			}
		}
	}

	if envOrigins := os.Getenv("ALLOWED_ORIGINS"); envOrigins != "" {
		cfg.AllowedOrigins = strings.Fields(envOrigins)
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}
