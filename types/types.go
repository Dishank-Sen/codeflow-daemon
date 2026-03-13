package types

import "time"

type RemoteRepository struct{
	UserName string `json:"username"`
	RemoteUrl string `json:"remoteUrl"`
}

type Recorder struct{
	DebounceTime int16  // in sec
	CodeThreshold int16  // in sec
}

type Config struct {
	WorkingDir string
	Repository RemoteRepository
	Recorder Recorder
}

type Create struct{
	Path string `json:"path"`
	Name string `json:"name"`
	Action string `json:"action"`
	IsDir bool `json:"isDir"`
	Size int64 `json:"size"`
	Timestamp time.Time `json:"timestamp"`
}

type Remove struct{
	Path string `json:"path"`
	Name string `json:"name"`
	Action string `json:"action"`
	Timestamp time.Time `json:"timestamp"`
}

type Rename struct{
	OldPath string `json:"oldPath"`
	OldName string `json:"oldName"`
	Action string `json:"action"`
	IsDir bool `json:"isDir"`
	Size int64 `json:"size"`
	Path string `json:"path"`
	Name string `json:"name"`
	Timestamp time.Time `json:"timestamp"`
}

type Move struct{
	OldPath string `json:"oldPath"`
	OldName string `json:"oldName"`
	Action string `json:"action"`
	IsDir bool `json:"isDir"`
	Size int64 `json:"size"`
	Path string `json:"path"`
	Name string `json:"name"`
	Timestamp time.Time `json:"timestamp"`
}

type Write struct{
	Path      string    `json:"path"`  // file path
	Type      string    `json:"type,omitempty"`       // e.g. "snapshot", "delta"
	Content   string    `json:"content,omitempty"`
	Timestamp time.Time `json:"timestamp"`
	CurrentSize int64  `json:"currentSize,omitempty"`
	PrevSize    int64  `json:"prevSize,omitempty"`
	PreviousFileContent string `json:"previousFileContent,omitempty"`
}

type Metadata struct{
	UserName string `json:"userName"`
	RepoName string `json:"repoName"`
}

type LocalRepository struct{
	WorkingDir string `json:"workingDir"`
	IgnoreFiles []string `json:"ignoreFiles"`
	Active bool `json:"active"`
}