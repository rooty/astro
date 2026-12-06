package store

import (
	"path/filepath"
	"testing"
	"time"

	"astro-service/internal/domain"
)

func TestStoreProfilesAndCalculations(t *testing.T) {
	path := filepath.Join(t.TempDir(), "astro.json")
	s, err := NewStore(path)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	p, err := s.CreateProfile("owner@example.com", "Иван")
	if err != nil {
		t.Fatalf("CreateProfile failed: %v", err)
	}

	res1 := domain.ChartResult{
		AlgorithmID:   "tropical_equal",
		AlgorithmName: "Тропический",
		Input: domain.BirthInput{
			Date: time.Date(1992, 7, 14, 9, 30, 0, 0, time.UTC),
		},
	}
	res2 := domain.ChartResult{
		AlgorithmID:   "avestan_globa",
		AlgorithmName: "Авестийская",
		Input: domain.BirthInput{
			Date: time.Date(1988, 11, 3, 18, 15, 0, 0, time.UTC),
		},
	}

	c1, err := s.AddCalculation("owner@example.com", p.ID, "Москва", res1)
	if err != nil {
		t.Fatalf("AddCalculation 1 failed: %v", err)
	}
	c2, err := s.AddCalculation("owner@example.com", p.ID, "Киев", res2)
	if err != nil {
		t.Fatalf("AddCalculation 2 failed: %v", err)
	}

	// Reload from disk to verify persistence
	s2, err := NewStore(path)
	if err != nil {
		t.Fatalf("reload NewStore failed: %v", err)
	}

	got, ok := s2.GetProfile("owner@example.com", p.ID)
	if !ok {
		t.Fatal("expected profile after reload")
	}
	if len(got.Calculations) != 2 {
		t.Fatalf("expected 2 saved calculations, got %d", len(got.Calculations))
	}

	// Owner isolation check
	if _, ok := s2.GetProfile("other@example.com", p.ID); ok {
		t.Fatal("expected other owner to be denied access")
	}

	// Delete one calculation
	if err := s2.DeleteCalculation("owner@example.com", p.ID, c1.ID); err != nil {
		t.Fatalf("DeleteCalculation failed: %v", err)
	}
	got, _ = s2.GetProfile("owner@example.com", p.ID)
	if len(got.Calculations) != 1 || got.Calculations[0].ID != c2.ID {
		t.Fatalf("expected only c2 remaining, got %+v", got.Calculations)
	}
}
