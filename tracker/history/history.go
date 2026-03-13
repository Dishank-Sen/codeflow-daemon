package history

import (
	"encoding/json"
	"os"
	"path/filepath"
	"github.com/Dishank-Sen/codeflow-daemon/types"
)

func Save(data types.Write, repo types.LocalRepository) error {
	title := data.Timestamp.Format("20060102_150405") + ".json"
	filePath := filepath.Join(repo.WorkingDir, ".codeflow", "history", title)

	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	return os.WriteFile(filePath, jsonData, 0644)
}
