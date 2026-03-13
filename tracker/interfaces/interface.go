package interfaces

import (
	"os"

	"github.com/Dishank-Sen/codeflow-daemon/types"
	"github.com/fsnotify/fsnotify"
)

type IEvents interface{
	Create(event fsnotify.Event, repo types.LocalRepository) error
	Remove(event fsnotify.Event, repo types.LocalRepository) error
	Rename(event fsnotify.Event, repo types.LocalRepository) error
	Write(event fsnotify.Event, repo types.LocalRepository) error
	Flush(repo types.LocalRepository) error
}

type IWatcher interface{
	AddToWatcher(path string, info os.FileInfo) error
}
