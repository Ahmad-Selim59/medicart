package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestClinicScopedPatientRoute(t *testing.T) {
	os.RemoveAll("data")
	defer os.RemoveAll("data")

	record := Record{
		Timestamp:   time.Now(),
		PatientName: "Ahmad Selim",
		ClinicName:  "VS-800S",
		RawData: map[string]interface{}{
			"type": "data",
			"pr":   float64(146),
			"spo2": float64(99),
		},
	}
	if err := saveRecord(record); err != nil {
		t.Fatal(err)
	}

	// Second clinic with same patient name, no vitals
	dir := filepath.Join("data", "test", "Ahmad Selim")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/clinic/VS-800S/patient/Ahmad%20Selim?clinics=VS-800S,test", nil)
	rec := httptest.NewRecorder()
	handleClinicRoutes(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var patient Patient
	if err := json.NewDecoder(rec.Body).Decode(&patient); err != nil {
		t.Fatal(err)
	}
	if patient.ClinicID != "VS-800S" || patient.ID != "Ahmad Selim" {
		t.Fatalf("unexpected patient: %+v", patient)
	}
	hr, ok := patient.Data["heartRate"].([]interface{})
	if !ok || len(hr) == 0 {
		t.Fatalf("expected heartRate on VS-800S record, got %v", patient.Data["heartRate"])
	}
}

func TestLegacyPatientRouteAmbiguous(t *testing.T) {
	os.RemoveAll("data")
	defer os.RemoveAll("data")

	for _, clinic := range []string{"test", "VS-800S"} {
		dir := filepath.Join("data", clinic, "Ahmad Selim")
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/api/patient/Ahmad%20Selim?clinics=test,VS-800S", nil)
	rec := httptest.NewRecorder()
	handlePatientRoutes(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate name, got %d", rec.Code)
	}
}