package main

// demoTasks is realistic sample data for first-time use. Nothing here is real.
var demoTasks = []struct {
	Title  string
	Status Status
}{
	{"Set up the project repository and CI", Done},
	{"Design the REST API endpoints", Done},
	{"Write handler tests for validation", Done},
	{"Add JSON file persistence", Done},
	{"Build the kanban board in React", Doing},
	{"Handle API errors in the UI", Doing},
	{"Add drag and drop between columns", Todo},
	{"Add task due dates", Todo},
	{"Deploy with Docker", Todo},
	{"Write the project README", Todo},
}

// SeedIfEmpty fills an empty store with demo tasks and reports how many it added.
// A store that already holds tasks is never modified.
func (s *Store) SeedIfEmpty() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.tasks) > 0 {
		return 0, nil
	}
	for _, d := range demoTasks {
		t := Task{ID: s.nextID, Title: d.Title, Status: d.Status, CreatedAt: nowUTC()}
		s.tasks[t.ID] = t
		s.nextID++
	}
	return len(demoTasks), s.saveLocked()
}
