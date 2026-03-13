package store

import (
	"encoding/json"
	"os"
	"path/filepath"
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
	s := &Store{
		repositories: []types.LocalRepository{},
	}
	s.load()
	return s
}

func (s *Store) load(){
	if err := verifyStore(); err != nil{
		logger.Error(err.Error())
		s.repositories = []types.LocalRepository{}
		return
	}
	byteData, err := os.ReadFile(constants.StoreConfig())
	if err != nil{
		logger.Error(err.Error())
		s.repositories = []types.LocalRepository{}
		return
	}
	var repositories []types.LocalRepository
	if err := json.Unmarshal(byteData, &repositories); err != nil{
		logger.Error(err.Error())
		s.repositories = []types.LocalRepository{}
		return
	}
	s.repositories = repositories
}

func (s *Store) Upsert(repo types.LocalRepository) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := verifyStore(); err != nil {
		return err
	}

	found := false
	for i, r := range s.repositories {
		if r.WorkingDir == repo.WorkingDir {
			s.repositories[i] = repo
			found = true
			break
		}
	}

	if !found {
		s.repositories = append(s.repositories, repo)
	}

	return s.updateData(s.repositories)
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
func verifyStore() error {
	if _, err := os.Stat(constants.StoreConfig()); err != nil {
		if os.IsNotExist(err) {

			dir := filepath.Dir(constants.StoreConfig())
			if err := os.MkdirAll(dir, 0755); err != nil {
				return err
			}

			data := []types.LocalRepository{}
			byteData, err := json.Marshal(data)
			if err != nil {
				return err
			}

			return os.WriteFile(constants.StoreConfig(), byteData, 0644)
		}
		return err
	}
	return nil
}


func (s *Store) updateData(v []types.LocalRepository) error{
	byteData, err := json.Marshal(v)
	if err != nil{
		return err
	}
	if err := os.WriteFile(constants.StoreConfig(), byteData, 0644); err != nil{
		return err
	}
	return nil
}

// func (s *Store) SetActive(wd string) error{
// 	exists := false
// 	for _, repo := range s.repositories{
// 		if repo.WorkingDir == wd{
// 			repo.Active = true
// 			exists = true
			
// 			break
// 		}
// 	}
// 	if !exists{
// 		return fmt.Errorf("no repository exists")
// 	}
// 	return nil
// }