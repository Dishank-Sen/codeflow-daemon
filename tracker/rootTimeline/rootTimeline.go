package roottimeline

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
	"github.com/Dishank-Sen/codeflow-daemon/types"
)

func Save(data any, repo types.LocalRepository) error {
	fileName := getFileName()
	filePath := getFilePath(fileName, repo.WorkingDir)

	jsonData, err := json.MarshalIndent(data, "", " ")
	if err != nil {
		log.Fatal("error (root-timeline.go): ", err)
		return err
	}

	if err = os.WriteFile(filePath, jsonData, 0644); err != nil {
		// log.Fatal("error (root-timeline.go): ",err)
		return err
	}

	return nil
}

func getFileName() string {
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("%s.json", timestamp)
	return filename
}

func getFilePath(fileName string, wd string) string {
	filePath := filepath.Join(wd, ".codeflow", "root-timeline", fileName)
	return filePath
}
