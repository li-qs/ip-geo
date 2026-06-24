package main

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server struct {
		Port int `yaml:"port"`
	} `yaml:"server"`
	Download struct {
		Token    string `yaml:"token"`
		IPv4Code string `yaml:"ipv4_code"`
		IPv6Code string `yaml:"ipv6_code"`
		IPv4Path string `yaml:"ipv4_path"`
		IPv6Path string `yaml:"ipv6_path"`
	} `yaml:"download"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8080
	}
	return cfg, nil
}
