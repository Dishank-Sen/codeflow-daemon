package constants

import (
	"os"
	"path/filepath"
)

func StoreConfig() string {
	if dir := os.Getenv("XDG_DATA_HOME"); dir != "" {
		return filepath.Join(dir, "codeflow-daemon")
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "/tmp/codeflow-daemon"
	}

	return filepath.Join(home, ".local", "share", "codeflow-daemon", "store", "store.json")
}

func SSHKeysDir() string {
	if dir := os.Getenv("XDG_DATA_HOME"); dir != "" {
		return filepath.Join(dir, "codeflow-daemon", "ssh-keys")
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "/tmp/codeflow-daemon/ssh-keys"
	}

	return filepath.Join(home, ".local", "share", "codeflow-daemon", "ssh-keys")
}