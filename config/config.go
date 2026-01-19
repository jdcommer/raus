package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"gopkg.in/yaml.v3"
)

// Config represents the structure of the .raus.yaml file
type Config struct {
	Excludes []string `yaml:"excludes"`
}

// Manager handles configuration loading and watching
type Manager struct {
	currentConfig Config
	mu            sync.RWMutex
	filePath      string
}

// NewManager creates a new configuration manager
func NewManager() *Manager {
	return &Manager{}
}

// LocateConfigFile tries to find .raus.yaml in various locations
// Priority: explicitly provided path > ./raus.yaml > ~/.raus.yaml
func (m *Manager) LocateConfigFile(cliPath string) (string, error) {
	// 1. CLI provided path
	if cliPath != "" {
		if _, err := os.Stat(cliPath); err == nil {
			return cliPath, nil
		}
		return "", fmt.Errorf("config file not found at: %s", cliPath)
	}

	// 2. Current working directory
	cwd, err := os.Getwd()
	if err == nil {
		localPath := filepath.Join(cwd, ".raus.yaml")
		if _, err := os.Stat(localPath); err == nil {
			return localPath, nil
		}
	}

	// 3. User home directory
	home, err := os.UserHomeDir()
	if err == nil {
		homePath := filepath.Join(home, ".raus.yaml")
		if _, err := os.Stat(homePath); err == nil {
			return homePath, nil
		}
	}

	return "", nil
}

// Load reads the configuration from the given path
func (m *Manager) Load(path string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return err
	}

	m.currentConfig = cfg
	m.filePath = path
	return nil
}

// GetConfig returns the current configuration safely
func (m *Manager) GetConfig() Config {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.currentConfig
}

// Watch starts watching the config file for changes
// It returns a channel that receives updates or errors
func (m *Manager) Watch(path string, onChange func(Config)) error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}

	// Add the file to the watcher
	// Note: Some editors like Vim remove the file and replace it with a new one on save.
	// This might require watching the directory or re-adding the watch.
	// For simplicity, we start by watching the file.
	err = watcher.Add(path)
	if err != nil {
		watcher.Close()
		return err
	}

	go func() {
		defer watcher.Close()
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				if event.Has(fsnotify.Write) || event.Has(fsnotify.Create) {
					// Add a small delay to ensure writes complete
                    // Avoiding debounce logic for now, keeping it simple.
                    time.Sleep(50 * time.Millisecond) 
					if err := m.Load(path); err == nil {
						onChange(m.GetConfig())
					}
				}
				
				// Handle Rename/Remove (editors doing atomic saves)
				if event.Has(fsnotify.Rename) || event.Has(fsnotify.Remove) {
					// Wait for the file to reappear
					time.Sleep(100 * time.Millisecond)
					// Re-add watch
					watcher.Add(path)
					// Try to reload
					if err := m.Load(path); err == nil {
						onChange(m.GetConfig())
					}
				}

			case _, ok := <-watcher.Errors:
				if !ok {
					return
				}
			}
		}
	}()

	return nil
}
