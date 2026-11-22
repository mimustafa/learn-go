package day24

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func validCode(code string) bool {
	// This example accepts only short uppercase ASCII codes and digits.
	if len(code) < 1 || len(code) > 12 {
		return false
	}
	for _, r := range code {
		if !(r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

type concurrentStore struct {
	mu   sync.Mutex
	data map[string]string
}

func (s *concurrentStore) create(id, code string) {
	// Map writes need synchronization when handlers run concurrently.
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[id] = code
}

func observationHandler(store *concurrentStore) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/observations", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var input struct {
			ID   string `json:"id"`
			Code string `json:"code"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.ID == "" || !validCode(input.Code) {
			http.Error(w, "invalid observation", http.StatusBadRequest)
			return
		}
		store.create(input.ID, input.Code)
		w.WriteHeader(http.StatusCreated)
	})
	return mux
}

func TestHTTPContractAndConcurrentWrites(t *testing.T) {
	store := &concurrentStore{data: make(map[string]string)}
	server := httptest.NewServer(observationHandler(store))
	defer server.Close()

	resp, err := http.Post(server.URL+"/observations", "application/json",
		strings.NewReader(`{"id":"valid-1","code":"TEMP"}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("valid status = %d", resp.StatusCode)
	}

	resp, err = http.Post(server.URL+"/observations", "application/json", strings.NewReader("{"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("malformed status = %d", resp.StatusCode)
	}

	resp, err = http.Post(server.URL+"/missing", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown route status = %d", resp.StatusCode)
	}

	var callers sync.WaitGroup
	for i := 0; i < 100; i++ {
		callers.Add(1)
		go func(i int) {
			defer callers.Done()
			body := `{"id":"id-` + strconv.Itoa(i) + `","code":"TEMP"}`
			resp, err := http.Post(server.URL+"/observations", "application/json", strings.NewReader(body))
			if err != nil {
				t.Error(err)
				return
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusCreated {
				t.Errorf("status = %d", resp.StatusCode)
			}
		}(i)
	}
	callers.Wait()
	if len(store.data) != 101 {
		t.Fatalf("stored records = %d, want 101", len(store.data))
	}
}

func FuzzValidCode(f *testing.F) {
	f.Add("TEMP")
	f.Add("")
	f.Add("A-1")
	f.Fuzz(func(t *testing.T, code string) {
		// Fuzzing checks that accepted inputs always satisfy the same contract.
		if validCode(code) && (len(code) < 1 || len(code) > 12) {
			t.Fatalf("accepted invalid length %q", code)
		}
		for _, r := range code {
			if validCode(code) && !(r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
				t.Fatalf("accepted invalid character %q", code)
			}
		}
	})
}
