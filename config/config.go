package config

import (
	"errors"
	customloadbalancer "load-balancer/internal"
	"log"
	"os"
	"strings"

	yml "gopkg.in/yaml.v3"
)

type Config struct {
	Port     string   `yaml:"lb-port"`
	Backend  []string `yaml:"backend"`
	Strategy string   `yaml:"lb-stratergy"`
}

func loadConfigurations(path string) (*Config, error) {
	var cfg Config
	data, err := os.ReadFile(path)

	if err != nil {
		log.Printf("Failed to read file: %v", err)
		return nil, err
	}

	err = yml.Unmarshal(data, &cfg)
	if err != nil {
		log.Printf("Failed to read from config data: %v", err)
		return nil, err
	}

	if len(cfg.Backend) == 0 {
		return nil, errors.New("Backend Ports are required to be provided")
	}

	if strings.Trim(cfg.Port, " ") == "" {
		return nil, errors.New("load-balancer port not provided")
	}

	if strings.Trim(cfg.Strategy, " ") == "" {
		cfg.Strategy = customloadbalancer.RoundRobin
	}

	return &cfg, nil
}
