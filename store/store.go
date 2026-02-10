package store

import (
	"encoding/json"
	"os"
	"path"
	"slices"
	"sync"

	"github.com/Dishank-Sen/codeflow-daemon/constants"
	"github.com/Dishank-Sen/codeflow-daemon/types"
	"github.com/Dishank-Sen/codeflow-daemon/utils/logger"
)

type Store struct{
	repositories []types.LocalRepository
	mu sync.Mutex
}

func NewStore() *Store{
	return &Store{
		repositories: []types.LocalRepository{},
	}
}

func (s *Store) Upsert(repo types.LocalRepository) error{
	if err := verifyStore(); err != nil{
		return err
	}
	s.repositories = append(s.repositories, repo)
	if err := s.updateData(s.repositories); err != nil{
		return err
	}
	return nil
}

func (s *Store) Remove(repo types.LocalRepository) error{
	if err := verifyStore(); err != nil{
		return err
	}
	s.repositories = slices.DeleteFunc(s.repositories, func(r types.LocalRepository) bool {
		return r.WorkingDir == repo.WorkingDir
	})
	if err := s.updateData(s.repositories); err != nil{
		return err
	}
	return nil
}

// checks whether store.json exists and make if not
func verifyStore() error{
	path := path.Join(constants.WorkingDir, "store", "store.json")
	_, err := os.Stat(path)
	if err != nil{
		// make new store.json
		logger.Error(err.Error())
		f, err := os.Create(path)
		if err != nil{
			return err
		}
		defer f.Close()
		data := []types.Repository{}
		byteData, err := json.Marshal(data)
		if err != nil{
			return err
		}
		if _, err = f.Write(byteData); err != nil{
			return err
		}
	}
	return nil
}

func (s *Store) updateData(v []types.LocalRepository) error{
	path := path.Join(constants.WorkingDir, "store", "store.json")
	byteData, err := json.Marshal(v)
	if err != nil{
		return err
	}
	if err := os.WriteFile(path, byteData, 0644); err != nil{
		return err
	}
	return nil
}