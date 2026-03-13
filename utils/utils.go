package utils

import (
	"encoding/json"
	"os"
	"path"
	"path/filepath"

	"github.com/Dishank-Sen/codeflow-daemon/constants"
	"github.com/Dishank-Sen/codeflow-daemon/types"
	"golang.org/x/crypto/ssh"
)

func GetConfig(repo types.LocalRepository) (types.Config, error) {
	filePath := path.Join(repo.WorkingDir, ".codeflow", "config.json")

	byteData, err := os.ReadFile(filePath)
	if err != nil {
		return types.Config{}, err
	}

	var cfg types.Config
	if err := json.Unmarshal(byteData, &cfg); err != nil {
		return types.Config{}, err
	}

	return cfg, nil
}

func GetPublicKey() (ssh.PublicKey, error) {
	dir := constants.SSHKeysDir()
	publicKeyPath := filepath.Join(dir, "id_ed25519.pub")

	keyBytes, err := os.ReadFile(publicKeyPath)
	if err != nil {
		return nil, err
	}

	pubKey, _, _, _, err := ssh.ParseAuthorizedKey(keyBytes)
	if err != nil {
		return nil, err
	}

	return pubKey, nil
}

func GetPrivateKey() (ssh.Signer, error) {
	dir := constants.SSHKeysDir()
	privateKeyPath := filepath.Join(dir, "id_ed25519")

	keyBytes, err := os.ReadFile(privateKeyPath)
	if err != nil {
		return nil, err
	}

	signer, err := ssh.ParsePrivateKey(keyBytes)
	if err != nil {
		return nil, err
	}

	return signer, nil
}