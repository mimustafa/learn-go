package day28

import (
	"errors"
	"testing"
)

type patient struct{ id string }

type patientReader interface {
	// The observation module depends on the capability it needs, not a concrete store.
	exists(id string) bool
}

type patientModule map[string]patient

func (p patientModule) exists(id string) bool {
	_, ok := p[id]
	return ok
}

type observation struct {
	patientID string
	code      string
}

type observationModule struct {
	patients patientReader
	items    []observation
}

func (m *observationModule) record(item observation) error {
	// Validate the patient and input before changing module state.
	if !m.patients.exists(item.patientID) {
		return errors.New("patient not found")
	}
	if item.code == "" {
		return errors.New("code required")
	}
	m.items = append(m.items, item)
	return nil
}

func TestModuleBoundaryAndConsumerInterface(t *testing.T) {
	patients := patientModule{"patient-1": {id: "patient-1"}}
	observations := observationModule{patients: patients}
	if err := observations.record(observation{patientID: "patient-1", code: "TEMP"}); err != nil {
		t.Fatal(err)
	}
	if len(observations.items) != 1 {
		t.Fatalf("recorded items = %d, want 1", len(observations.items))
	}
	if err := observations.record(observation{patientID: "missing", code: "TEMP"}); err == nil {
		t.Fatal("expected unknown patient to be rejected")
	}
	if err := observations.record(observation{patientID: "patient-1"}); err == nil {
		t.Fatal("expected empty code to be rejected")
	}
}

type fakePatientReader bool

func (f fakePatientReader) exists(string) bool { return bool(f) }

func TestConsumerDefinedCapabilityCanBeSubstituted(t *testing.T) {
	observations := observationModule{patients: fakePatientReader(true)}
	if err := observations.record(observation{patientID: "test-patient", code: "TEMP"}); err != nil {
		t.Fatalf("record with fake capability: %v", err)
	}
}
