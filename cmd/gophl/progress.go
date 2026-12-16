package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// ProgressStore loads and saves learner progress as local JSON.
type ProgressStore struct {
	path string
	Data Progress
}

func defaultProgressPath() string {
	if override := os.Getenv("GOPHL_PROGRESS_FILE"); override != "" {
		return override
	}
	if dir, err := os.UserConfigDir(); err == nil && dir != "" {
		return filepath.Join(dir, "gophl", "progress.json")
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".gophl", "progress.json")
	}
	return "gophl-progress.json"
}

func loadProgressStore() *ProgressStore {
	return loadProgressStoreFrom(defaultProgressPath())
}

// firstIncompleteIndex returns the earliest lesson in curriculum order that
// has not been completed.
func firstIncompleteIndex(lessons []Lesson, store *ProgressStore) (int, bool) {
	for i, lesson := range lessons {
		if store == nil || !store.IsComplete(lesson.Dir) {
			return i, true
		}
	}
	return 0, false
}

// recommendedIndex returns the next lesson to study from the reader. It skips
// the current lesson so the shortcut always moves forward, following
// curriculum order and wrapping only when necessary.
func recommendedIndex(lessons []Lesson, store *ProgressStore, current int) (int, bool) {
	if len(lessons) == 0 {
		return 0, false
	}
	if current < 0 {
		current = 0
	}
	for offset := 1; offset <= len(lessons); offset++ {
		index := (current + offset) % len(lessons)
		lesson := lessons[index]
		if store == nil || !store.IsComplete(lesson.Dir) {
			return index, true
		}
	}
	return (current + 1) % len(lessons), true
}

func loadProgressStoreFrom(path string) *ProgressStore {
	store := &ProgressStore{path: path, Data: newProgress()}

	data, err := os.ReadFile(path)
	if err != nil {
		return store
	}

	var loaded Progress
	if err := json.Unmarshal(data, &loaded); err != nil {
		// A corrupt file should never prevent the app from starting. Keep a
		// backup so nothing is silently destroyed.
		_ = os.WriteFile(path+".bak", data, 0o600)
		return store
	}

	if loaded.Completed == nil {
		loaded.Completed = map[string]bool{}
	}
	if loaded.Exercises == nil {
		loaded.Exercises = map[string]bool{}
	}
	if loaded.Bookmarks == nil {
		loaded.Bookmarks = map[string]bool{}
	}
	loaded.Version = 2
	store.Data = loaded
	return store
}

func (s *ProgressStore) Save() error {
	if s == nil {
		return nil
	}
	if s.Data.Completed == nil {
		s.Data.Completed = map[string]bool{}
	}
	if s.Data.Exercises == nil {
		s.Data.Exercises = map[string]bool{}
	}
	if s.Data.Bookmarks == nil {
		s.Data.Bookmarks = map[string]bool{}
	}
	s.Data.Version = 2

	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	data, err := json.MarshalIndent(s.Data, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	// Write atomically so an interrupted save cannot corrupt progress.
	tmp, err := os.CreateTemp(dir, ".progress-*.json")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		// Windows cannot always rename over an existing file.
		if removeErr := os.Remove(s.path); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			return err
		}
		if renameErr := os.Rename(tmpName, s.path); renameErr != nil {
			return renameErr
		}
	}
	cleanup = false
	return nil
}

func (s *ProgressStore) IsComplete(dir string) bool {
	return s != nil && s.Data.Completed[dir]
}

func (s *ProgressStore) SetComplete(dir string, complete bool) error {
	if complete {
		s.Data.Completed[dir] = true
	} else {
		delete(s.Data.Completed, dir)
	}
	return s.Save()
}

func (s *ProgressStore) ToggleComplete(dir string) (bool, error) {
	next := !s.Data.Completed[dir]
	if err := s.SetComplete(dir, next); err != nil {
		return next, err
	}
	return next, nil
}

func (s *ProgressStore) IsExerciseComplete(dir string) bool {
	return s != nil && s.Data.Exercises[dir]
}

func (s *ProgressStore) SetExerciseComplete(dir string, complete bool) error {
	if complete {
		s.Data.Exercises[dir] = true
	} else {
		delete(s.Data.Exercises, dir)
	}
	return s.Save()
}

func (s *ProgressStore) IsBookmarked(dir string) bool {
	return s != nil && s.Data.Bookmarks[dir]
}

func (s *ProgressStore) SetBookmarked(dir string, bookmarked bool) error {
	if bookmarked {
		s.Data.Bookmarks[dir] = true
	} else {
		delete(s.Data.Bookmarks, dir)
	}
	return s.Save()
}

func (s *ProgressStore) ToggleBookmark(dir string) (bool, error) {
	next := !s.Data.Bookmarks[dir]
	if err := s.SetBookmarked(dir, next); err != nil {
		return next, err
	}
	return next, nil
}

func (s *ProgressStore) ToggleExercise(dir string) (bool, error) {
	next := !s.Data.Exercises[dir]
	if err := s.SetExerciseComplete(dir, next); err != nil {
		return next, err
	}
	return next, nil
}

func (s *ProgressStore) SetCurrent(dir string) error {
	if s.Data.CurrentLesson == dir {
		return nil
	}
	s.Data.CurrentLesson = dir
	return s.Save()
}

func (s *ProgressStore) CompletedCount() int {
	if s == nil {
		return 0
	}
	return len(s.Data.Completed)
}

func (s *ProgressStore) Reset() error {
	s.Data = newProgress()
	return s.Save()
}
