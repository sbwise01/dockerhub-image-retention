package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Retention struct {
	Majors  int `yaml:"majors"`
	Minors  int `yaml:"minors"`
	Patches int `yaml:"patches"`
}

type Repository struct {
	Name     string   `yaml:"name"`
	KeepTags []string `yaml:"keepTags"`
}

type Config struct {
	DryRun       bool         `yaml:"dryRun"`
	Retention    Retention    `yaml:"retention"`
	Repositories []Repository `yaml:"repositories"`
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) validate() error {
	if c.Retention.Majors <= 0 {
		return fmt.Errorf("retention.majors must be positive")
	}
	if c.Retention.Minors <= 0 {
		return fmt.Errorf("retention.minors must be positive")
	}
	if c.Retention.Patches <= 0 {
		return fmt.Errorf("retention.patches must be positive")
	}
	if len(c.Repositories) == 0 {
		return fmt.Errorf("repositories must not be empty")
	}
	seen := map[string]struct{}{}
	for _, repo := range c.Repositories {
		if repo.Name == "" {
			return fmt.Errorf("repository name must not be empty")
		}
		if _, ok := seen[repo.Name]; ok {
			return fmt.Errorf("duplicate repository %q", repo.Name)
		}
		seen[repo.Name] = struct{}{}
	}
	return nil
}

func (c Config) RepoNames() []string {
	names := make([]string, len(c.Repositories))
	for i, repo := range c.Repositories {
		names[i] = repo.Name
	}
	return names
}

func (c Config) ManualKeepTags(repo string) map[string]struct{} {
	keep := map[string]struct{}{}
	for _, r := range c.Repositories {
		if r.Name != repo {
			continue
		}
		for _, tag := range r.KeepTags {
			keep[tag] = struct{}{}
		}
		break
	}
	return keep
}
