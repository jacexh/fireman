package config

import (
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server     ServerConfig     `yaml:"server"`
	Database   DatabaseConfig   `yaml:"database"`
	Auth       AuthConfig       `yaml:"auth"`
	Encryption EncryptionConfig `yaml:"encryption"`
	Task       TaskConfig       `yaml:"task"`
	Kubernetes KubernetesConfig `yaml:"kubernetes"`
}

type KubernetesConfig struct {
	InCluster    bool   `yaml:"in_cluster"`
	Kubeconfig   string `yaml:"kubeconfig"`
	Namespace    string `yaml:"namespace"`
	RunnerImage  string `yaml:"runner_image"`
	StorageClass string `yaml:"storage_class"`
	StorageSize  string `yaml:"storage_size"`
	GRPCPort     int32  `yaml:"grpc_port"`
}

type ServerConfig struct {
	Addr string `yaml:"addr"`
}

type DatabaseConfig struct {
	DSN          string `yaml:"dsn"`
	MaxOpenConns int    `yaml:"max_open_conns"`
	MaxIdleConns int    `yaml:"max_idle_conns"`
}

type AuthConfig struct {
	JWTSecret   string `yaml:"jwt_secret"`
	TokenExpiry string `yaml:"token_expiry"`
}

func (a AuthConfig) GetTokenExpiry() time.Duration {
	d, err := time.ParseDuration(a.TokenExpiry)
	if err != nil {
		return 24 * time.Hour // default
	}
	return d
}

type EncryptionConfig struct {
	Key string `yaml:"key"`
}

type TaskConfig struct {
	DefaultExpiry string `yaml:"default_expiry"`
}

func (t TaskConfig) GetDefaultExpiry() time.Duration {
	d, err := time.ParseDuration(t.DefaultExpiry)
	if err != nil {
		return 7 * 24 * time.Hour // default: 7 days
	}
	return d
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
