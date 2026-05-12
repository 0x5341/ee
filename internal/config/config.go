package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

const (
	defaultLeader = "space"
)

type Config struct {
	LeaderKey string       `toml:"leader_key"`
	Plugin    PluginConfig `toml:"plugin"`
}

type PluginConfig struct {
	WasmDir string `toml:"wasm_dir"`
	LuaDir  string `toml:"lua_dir"`
}

func Default() (Config, error) {
	baseDir, err := baseDir()
	if err != nil {
		return Config{}, err
	}

	return Config{
		LeaderKey: defaultLeader,
		Plugin: PluginConfig{
			WasmDir: filepath.Join(baseDir, "plugin", "wasm"),
			LuaDir:  filepath.Join(baseDir, "plugin", "lua"),
		},
	}, nil
}

func Load() (Config, error) {
	cfg, err := Default()
	if err != nil {
		return Config{}, err
	}

	base, err := baseDir()
	if err != nil {
		return Config{}, err
	}
	configPath := filepath.Join(base, "config.toml")

	data, err := os.ReadFile(configPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return Config{}, err
	}

	fileCfg := Config{}
	if err := toml.Unmarshal(data, &fileCfg); err != nil {
		return Config{}, fmt.Errorf("parse %s: %w", configPath, err)
	}

	if strings.TrimSpace(fileCfg.LeaderKey) != "" {
		cfg.LeaderKey = fileCfg.LeaderKey
	}
	if strings.TrimSpace(fileCfg.Plugin.WasmDir) != "" {
		cfg.Plugin.WasmDir = fileCfg.Plugin.WasmDir
	}
	if strings.TrimSpace(fileCfg.Plugin.LuaDir) != "" {
		cfg.Plugin.LuaDir = fileCfg.Plugin.LuaDir
	}

	return cfg, nil
}

func (c Config) LeaderRune() (rune, error) {
	key := strings.TrimSpace(strings.ToLower(c.LeaderKey))
	switch key {
	case "", defaultLeader:
		return ' ', nil
	}

	runes := []rune(c.LeaderKey)
	if len(runes) != 1 {
		return 0, fmt.Errorf("leader_key must be one character or %q", defaultLeader)
	}
	return runes[0], nil
}

func (c Config) PluginDirs() (wasmDir string, luaDir string) {
	return c.Plugin.WasmDir, c.Plugin.LuaDir
}

func baseDir() (string, error) {
	root, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "ee"), nil
}
