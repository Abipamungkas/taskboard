package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func newTestServer(t *testing.T) (http.Handler, *Store) {
	t.Helper()
	s, err := NewStore("")
	if err != nil {
		t.Fatal(err)
	}
	return NewRouter(s), s
}

func do(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCreateAndList(t *testing.T) {
	h, _ := newTestServer(t)
	rec := do(h, "POST", "/api/tasks", `{"title":"  Write tests  "}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: got %d", rec.Code)
	}
	var created Task
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	if created.Title != "Write tests" || created.Status != Todo || created.ID != 1 {
		t.Fatalf("unexpected task: %+v", created)
	}

	var list []Task
	_ = json.Unmarshal(do(h, "GET", "/api/tasks", "").Body.Bytes(), &list)
	if len(list) != 1 {
		t.Fatalf("list: got %d tasks", len(list))
	}
}

func TestCreateValidation(t *testing.T) {
	h, _ := newTestServer(t)
	cases := map[string]string{
		"empty title":   `{"title":"   "}`,
		"bad json":      `{`,
		"unknown field": `{"title":"x","admin":true}`,
		"too long":      `{"title":"` + strings.Repeat("a", 201) + `"}`,
	}
	for name, body := range cases {
		if code := do(h, "POST", "/api/tasks", body).Code; code != http.StatusBadRequest {
			t.Errorf("%s: got %d, want 400", name, code)
		}
	}
}

func TestUpdateStatus(t *testing.T) {
	h, _ := newTestServer(t)
	do(h, "POST", "/api/tasks", `{"title":"a"}`)

	if code := do(h, "PATCH", "/api/tasks/1", `{"status":"doing"}`).Code; code != http.StatusOK {
		t.Fatalf("valid update: got %d", code)
	}
	if code := do(h, "PATCH", "/api/tasks/1", `{"status":"finished"}`).Code; code != http.StatusBadRequest {
		t.Fatalf("invalid status: got %d", code)
	}
	if code := do(h, "PATCH", "/api/tasks/99", `{"status":"done"}`).Code; code != http.StatusNotFound {
		t.Fatalf("missing task: got %d", code)
	}
	if code := do(h, "PATCH", "/api/tasks/abc", `{"status":"done"}`).Code; code != http.StatusBadRequest {
		t.Fatalf("bad id: got %d", code)
	}
}

func TestDelete(t *testing.T) {
	h, _ := newTestServer(t)
	do(h, "POST", "/api/tasks", `{"title":"a"}`)
	if code := do(h, "DELETE", "/api/tasks/1", "").Code; code != http.StatusNoContent {
		t.Fatalf("delete: got %d", code)
	}
	if code := do(h, "DELETE", "/api/tasks/1", "").Code; code != http.StatusNotFound {
		t.Fatalf("delete twice: got %d", code)
	}
}

func TestPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	s1, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = s1.Create("keep me")

	s2, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	list := s2.List()
	if len(list) != 1 || list[0].Title != "keep me" {
		t.Fatalf("reloaded tasks: %+v", list)
	}
	if next, _ := s2.Create("second"); next.ID != 2 {
		t.Fatalf("next id after reload: got %d, want 2", next.ID)
	}
}

func TestConcurrentCreates(t *testing.T) {
	_, s := newTestServer(t)
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, _ = s.Create("x") }()
	}
	wg.Wait()
	if n := len(s.List()); n != 50 {
		t.Fatalf("got %d tasks, want 50", n)
	}
}

func TestSeedIfEmpty(t *testing.T) {
	s, _ := NewStore("")
	n, err := s.SeedIfEmpty()
	if err != nil || n != len(demoTasks) {
		t.Fatalf("seed: n=%d err=%v", n, err)
	}
	counts := map[Status]int{}
	for _, task := range s.List() {
		if !task.Status.Valid() || task.Title == "" {
			t.Fatalf("invalid demo task: %+v", task)
		}
		counts[task.Status]++
	}
	if counts[Todo] == 0 || counts[Doing] == 0 || counts[Done] == 0 {
		t.Fatalf("demo data should fill every column: %v", counts)
	}
	if n, _ := s.SeedIfEmpty(); n != 0 {
		t.Fatalf("seeding twice added %d tasks", n)
	}
}

func TestSeedKeepsExistingTasks(t *testing.T) {
	s, _ := NewStore("")
	_, _ = s.Create("mine")
	if n, _ := s.SeedIfEmpty(); n != 0 || len(s.List()) != 1 {
		t.Fatalf("existing data was modified")
	}
}
