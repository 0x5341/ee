package plugin

import (
	"errors"
	"os"
	"path/filepath"
)

type DiscoveredPlugin struct {
	Runtime string
	Path    string
}

func DiscoverPaths(wasmDir, luaDir string) ([]DiscoveredPlugin, error) {
	var discovered []DiscoveredPlugin

	wasmPlugins, err := discoverDir(wasmDir, ".wasm", "wasm")
	if err != nil {
		return nil, err
	}
	discovered = append(discovered, wasmPlugins...)

	luaPlugins, err := discoverDir(luaDir, ".lua", "lua")
	if err != nil {
		return nil, err
	}
	discovered = append(discovered, luaPlugins...)

	return discovered, nil
}

func discoverDir(dir, ext, runtime string) ([]DiscoveredPlugin, error) {
	if dir == "" {
		return nil, nil
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}

	var out []DiscoveredPlugin
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if filepath.Ext(entry.Name()) != ext {
			continue
		}
		out = append(out, DiscoveredPlugin{
			Runtime: runtime,
			Path:    filepath.Join(dir, entry.Name()),
		})
	}
	return out, nil
}
