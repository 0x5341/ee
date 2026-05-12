package plugin

import (
	"context"
	"errors"
	"fmt"

	"github.com/0x5341/ee/internal/engine"
)

type CommandFunc func(context.Context, *engine.Editor) error

type Registry struct {
	commands map[string]CommandFunc
}

func NewRegistry() *Registry {
	return &Registry{
		commands: map[string]CommandFunc{},
	}
}

func (r *Registry) RegisterCommand(name string, run CommandFunc) error {
	if name == "" {
		return errors.New("command name is required")
	}
	if run == nil {
		return errors.New("command function is required")
	}
	if _, exists := r.commands[name]; exists {
		return fmt.Errorf("command %q already exists", name)
	}
	r.commands[name] = run
	return nil
}

func (r *Registry) Command(name string) (CommandFunc, bool) {
	cmd, ok := r.commands[name]
	return cmd, ok
}

type NativePlugin interface {
	Name() string
	Register(context.Context, *Registry) error
}

type Manager struct {
	registry   *Registry
	discovered []DiscoveredPlugin
}

func NewManager(registry *Registry) *Manager {
	return &Manager{
		registry: registry,
	}
}

func (m *Manager) Discover(wasmDir, luaDir string) error {
	discovered, err := DiscoverPaths(wasmDir, luaDir)
	if err != nil {
		return err
	}
	m.discovered = discovered
	return nil
}

func (m *Manager) RegisterNative(ctx context.Context, native NativePlugin) error {
	if native == nil {
		return errors.New("native plugin is required")
	}
	if err := native.Register(ctx, m.registry); err != nil {
		return fmt.Errorf("register native plugin %q: %w", native.Name(), err)
	}
	return nil
}

func (m *Manager) Discovered() []DiscoveredPlugin {
	out := make([]DiscoveredPlugin, len(m.discovered))
	copy(out, m.discovered)
	return out
}

func (m *Manager) Registry() *Registry {
	return m.registry
}
