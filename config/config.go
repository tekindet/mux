package config

import (
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Pane struct {
	Cmd string `yaml:"cmd"`
}

type Window struct {
	Name   string `yaml:"name"`
	Cmd    string `yaml:"cmd"`
	Layout string `yaml:"layout"`
	Panes  []Pane `yaml:"panes"`
}

type Config struct {
	Name    string   `yaml:"name"`
	Root    string   `yaml:"root"`
	Windows []Window `yaml:"windows"`
}

func Load(project string) (*Config, error) {
	path := filepath.Join(ConfigDir(), project+".yml")

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// Expand ~ in root
	cfg.Root = expandHome(cfg.Root)

	return &cfg, nil
}

func ConfigDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".mux")
}

func expandHome(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, path[2:])
	}
	return path
}
