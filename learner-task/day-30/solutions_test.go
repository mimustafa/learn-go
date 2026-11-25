package day30

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
)

type record struct {
	ID        string  `json:"id"`
	PatientID string  `json:"patient_id"`
	Code      string  `json:"code"`
	Value     float64 `json:"value"`
}

type input struct {
	PatientID string  `json:"patient_id"`
	Code      string  `json:"code"`
	Value     float64 `json:"value"`
}

type safeStore struct {
	mu   sync.Mutex
	seen map[string]record
	next int
}

func (s *safeStore) create(key string, value input) (record, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Check and write under one lock so concurrent retries cannot duplicate a record.
	if old, ok := s.seen[key]; ok {
		if old.PatientID != value.PatientID || old.Code != value.Code || old.Value != value.Value {
			return record{}, true, errors.New("conflict")
		}
		return old, true, nil
	}
	s.next++
	result := record{ID: "obs-" + strconv.Itoa(s.next), PatientID: value.PatientID, Code: value.Code, Value: value.Value}
	s.seen[key] = result
	return result, false, nil
}

func finalHandler(store *safeStore) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/observations", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		key := r.Header.Get("Idempotency-Key")
		if key == "" || len(key) > 80 {
			http.Error(w, "key required", http.StatusBadRequest)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		// Reject unknown fields and extra JSON values instead of accepting ambiguous input.
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		var value input
		if err := decoder.Decode(&value); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		var extra any
		if err := decoder.Decode(&extra); err != io.EOF {
			http.Error(w, "one JSON object required", http.StatusBadRequest)
			return
		}
		if value.PatientID == "" || value.Code == "" || math.IsNaN(value.Value) ||
			math.IsInf(value.Value, 0) || value.Value < 0 || value.Value > 1000 {
			http.Error(w, "invalid fields", http.StatusBadRequest)
			return
		}
		result, duplicate, err := store.create(key, value)
		if err != nil {
			http.Error(w, "idempotency conflict", http.StatusConflict)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if duplicate {
			w.WriteHeader(http.StatusOK)
		} else {
			w.WriteHeader(http.StatusCreated)
		}
		_ = json.NewEncoder(w).Encode(result)
	})
	return mux
}

func TestFinalContractAndIdempotency(t *testing.T) {
	store := &safeStore{seen: make(map[string]record)}
	handler := finalHandler(store)
	for _, body := range []string{
		`{`,
		`{"patient_id":"p","code":"TEMP","value":-1}`,
		`{"patient_id":"p","code":"TEMP","value":1e9999}`,
	} {
		request := httptest.NewRequest(http.MethodPost, "/observations", strings.NewReader(body))
		request.Header.Set("Idempotency-Key", "key-1")
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusBadRequest {
			t.Fatalf("invalid input status = %d", recorder.Code)
		}
	}
	for attempt, want := range []int{http.StatusCreated, http.StatusOK} {
		request := httptest.NewRequest(http.MethodPost, "/observations",
			strings.NewReader(`{"patient_id":"patient-1","code":"TEMP","value":37.2}`))
		request.Header.Set("Idempotency-Key", "key-1")
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if recorder.Code != want {
			t.Fatalf("attempt %d status = %d, want %d", attempt+1, recorder.Code, want)
		}
	}
	if store.next != 1 {
		t.Fatalf("stored records = %d, want 1", store.next)
	}
}

func TestConcurrentIdempotency(t *testing.T) {
	store := &safeStore{seen: make(map[string]record)}
	value := input{PatientID: "patient-1", Code: "TEMP", Value: 37.2}
	var workers sync.WaitGroup
	for i := 0; i < 50; i++ {
		workers.Add(1)
		go func(i int) {
			defer workers.Done()
			if _, _, err := store.create("key-"+strconv.Itoa(i), value); err != nil {
				t.Error(err)
			}
		}(i)
	}
	workers.Wait()
	if store.next != 50 {
		t.Fatalf("stored records = %d, want 50", store.next)
	}
}
