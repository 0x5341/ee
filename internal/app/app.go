package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/0x5341/ee/internal/config"
	"github.com/0x5341/ee/internal/engine"
	"github.com/0x5341/ee/internal/plugin"
	btearenderer "github.com/0x5341/ee/internal/renderer/bubbletea"
)

func Run(ctx context.Context, args []string) error {
	if len(args) > 1 {
		return errors.New("MVP supports only one file argument")
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	leader, err := cfg.LeaderRune()
	if err != nil {
		return fmt.Errorf("resolve leader key: %w", err)
	}

	editor, err := engine.New(engine.Config{
		Leader: leader,
	})
	if err != nil {
		return fmt.Errorf("create editor: %w", err)
	}

	if len(args) == 1 {
		if err := editor.Open(args[0]); err != nil {
			return fmt.Errorf("open file: %w", err)
		}
	}

	registry := plugin.NewRegistry()
	manager := plugin.NewManager(registry)
	wasmDir, luaDir := cfg.PluginDirs()
	if err := manager.Discover(wasmDir, luaDir); err != nil {
		return fmt.Errorf("discover plugins: %w", err)
	}

	renderer := btearenderer.NewAdapter(editor)
	if err := renderer.Run(ctx); err != nil {
		return fmt.Errorf("run renderer: %w", err)
	}

	return nil
}
