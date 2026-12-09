package store

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"astro-service/internal/divination"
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

func TestStoreRejectsInvalidProfileCoordinates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "astro.json")
	s, err := NewStore(path)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	validBase := ProfileBase{
		DatesRaw: "1992-07-14 09:30",
		City:     "Москва",
		Timezone: "Europe/Moscow",
		Lat:      55.7558,
		Lon:      37.6173,
	}
	prof, err := s.CreateProfile("owner@example.com", "Валидный", validBase)
	if err != nil {
		t.Fatalf("CreateProfile valid failed: %v", err)
	}

	badBases := []struct {
		name string
		base ProfileBase
	}{
		{name: "NaN_Lat", base: ProfileBase{Lat: math.NaN(), Lon: 37.6173}},
		{name: "Inf_Lat", base: ProfileBase{Lat: math.Inf(1), Lon: 37.6173}},
		{name: "NegInf_Lat", base: ProfileBase{Lat: math.Inf(-1), Lon: 37.6173}},
		{name: "High_Lat", base: ProfileBase{Lat: 90.0001, Lon: 37.6173}},
		{name: "Low_Lat", base: ProfileBase{Lat: -90.0001, Lon: 37.6173}},
		{name: "NaN_Lon", base: ProfileBase{Lat: 55.7558, Lon: math.NaN()}},
		{name: "Inf_Lon", base: ProfileBase{Lat: 55.7558, Lon: math.Inf(1)}},
		{name: "NegInf_Lon", base: ProfileBase{Lat: 55.7558, Lon: math.Inf(-1)}},
		{name: "High_Lon", base: ProfileBase{Lat: 55.7558, Lon: 180.0001}},
		{name: "Low_Lon", base: ProfileBase{Lat: 55.7558, Lon: -180.0001}},
	}

	for _, tc := range badBases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := s.CreateProfile("owner@example.com", "Плохой", tc.base); err == nil {
				t.Fatalf("CreateProfile(%s): expected error, got nil", tc.name)
			}
			if err := s.UpdateProfileBase("owner@example.com", prof.ID, tc.base); err == nil {
				t.Fatalf("UpdateProfileBase(%s): expected error, got nil", tc.name)
			}
		})
	}

	if all := s.ListProfiles("owner@example.com"); len(all) != 1 {
		t.Fatalf("expected 1 profile after rejected creates, got %d", len(all))
	}
	got, ok := s.GetProfile("owner@example.com", prof.ID)
	if !ok || got.Base != validBase {
		t.Fatalf("profile base mutated on invalid updates: %+v", got.Base)
	}
}

func TestStoreSaveFailureRollbackAcrossAllMutations(t *testing.T) {
	sub := filepath.Join(t.TempDir(), "rodir")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatalf("MkdirAll failed: %v", err)
	}
	path := filepath.Join(sub, "astro.json")
	s, err := NewStore(path)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	initBase := ProfileBase{
		DatesRaw: "1992-07-14 09:30",
		City:     "Москва",
		Timezone: "Europe/Moscow",
		Lat:      55.7558,
		Lon:      37.6173,
	}
	prof, err := s.CreateProfile("owner@example.com", "Анна", initBase)
	if err != nil {
		t.Fatalf("CreateProfile failed: %v", err)
	}

	calcRes := domain.ChartResult{
		AlgorithmID:   "tropical_equal",
		AlgorithmName: "Тропический",
		Input: domain.BirthInput{
			Date: time.Date(1992, 7, 14, 9, 30, 0, 0, time.UTC),
		},
	}
	calcNoShare, err := s.AddCalculation("owner@example.com", prof.ID, "Москва", calcRes)
	if err != nil {
		t.Fatalf("AddCalculation 1 failed: %v", err)
	}
	calcShared, err := s.AddCalculation("owner@example.com", prof.ID, "Берлин", calcRes)
	if err != nil {
		t.Fatalf("AddCalculation 2 failed: %v", err)
	}
	calcShareTok, err := s.EnableShare("owner@example.com", prof.ID, calcShared.ID)
	if err != nil || calcShareTok == "" {
		t.Fatalf("EnableShare failed: %v", err)
	}

	divRes := divination.DivinationResult{
		System:     "tarot",
		SystemName: "Таро",
		Spread:     "triplet_time",
		SpreadName: "Триплет",
		Synthesis:  "Тест",
	}
	divNoShare, err := s.AddDivination("owner@example.com", prof.ID, divRes)
	if err != nil {
		t.Fatalf("AddDivination 1 failed: %v", err)
	}
	divShared, err := s.AddDivination("owner@example.com", prof.ID, divRes)
	if err != nil {
		t.Fatalf("AddDivination 2 failed: %v", err)
	}
	if err := s.UpdateDivinationNote("owner@example.com", prof.ID, divNoShare.ID, "Исходная заметка"); err != nil {
		t.Fatalf("UpdateDivinationNote failed: %v", err)
	}
	divShareTok, err := s.EnableDivinationShare("owner@example.com", prof.ID, divShared.ID)
	if err != nil || divShareTok == "" {
		t.Fatalf("EnableDivinationShare failed: %v", err)
	}

	diskBefore, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile before failure failed: %v", err)
	}

	// Make saveLocked() fail reliably (read-only dir, plus dir blocker at .tmp if euid==0).
	tmpBlocker := path + ".tmp"
	if os.Geteuid() == 0 {
		if err := os.Mkdir(tmpBlocker, 0o755); err != nil {
			t.Fatalf("Mkdir tmpBlocker failed: %v", err)
		}
		defer os.RemoveAll(tmpBlocker)
	} else {
		if err := os.Chmod(sub, 0o555); err != nil {
			t.Fatalf("Chmod 0555 failed: %v", err)
		}
		defer os.Chmod(sub, 0o755)
	}

	assertDiskAndMemUnchanged := func(step string) {
		t.Helper()
		diskNow, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s: ReadFile failed: %v", step, err)
		}
		if string(diskNow) != string(diskBefore) {
			t.Fatalf("%s: disk store changed unexpectedly", step)
		}
		if all := s.ListProfiles("owner@example.com"); len(all) != 1 {
			t.Fatalf("%s: expected 1 profile in memory, got %d", step, len(all))
		}
		got, ok := s.GetProfile("owner@example.com", prof.ID)
		if !ok {
			t.Fatalf("%s: profile missing in memory", step)
		}
		if got.Base != initBase {
			t.Fatalf("%s: profile base mutated in memory: %+v", step, got.Base)
		}
		if len(got.Calculations) != 2 {
			t.Fatalf("%s: expected 2 calculations in memory, got %d", step, len(got.Calculations))
		}
		if len(got.Divinations) != 2 {
			t.Fatalf("%s: expected 2 divinations in memory, got %d", step, len(got.Divinations))
		}
		for _, c := range got.Calculations {
			if c.ID == calcNoShare.ID && c.ShareToken != "" {
				t.Fatalf("%s: calcNoShare gained ShareToken %q", step, c.ShareToken)
			}
			if c.ID == calcShared.ID && c.ShareToken != calcShareTok {
				t.Fatalf("%s: calcShared ShareToken changed to %q", step, c.ShareToken)
			}
		}
		if _, _, ok := s.GetByShareToken(calcShareTok); !ok {
			t.Fatalf("%s: calcShareTok no longer resolves", step)
		}
		for _, d := range got.Divinations {
			if d.ID == divNoShare.ID {
				if d.ShareToken != "" {
					t.Fatalf("%s: divNoShare gained ShareToken %q", step, d.ShareToken)
				}
				if d.Note != "Исходная заметка" {
					t.Fatalf("%s: divNoShare note mutated to %q", step, d.Note)
				}
			}
			if d.ID == divShared.ID && d.ShareToken != divShareTok {
				t.Fatalf("%s: divShared ShareToken changed to %q", step, d.ShareToken)
			}
		}
		if _, _, ok := s.GetDivinationByShareToken(divShareTok); !ok {
			t.Fatalf("%s: divShareTok no longer resolves", step)
		}
	}

	if _, err := s.CreateProfile("owner@example.com", "Несохранённый"); err == nil {
		t.Fatal("CreateProfile: expected save failure error")
	}
	assertDiskAndMemUnchanged("CreateProfile")

	if err := s.UpdateProfileBase("owner@example.com", prof.ID, ProfileBase{City: "Париж", Lat: 48.8566, Lon: 2.3522}); err == nil {
		t.Fatal("UpdateProfileBase: expected save failure error")
	}
	assertDiskAndMemUnchanged("UpdateProfileBase")

	if _, err := s.AddCalculation("owner@example.com", prof.ID, "Лондон", calcRes); err == nil {
		t.Fatal("AddCalculation: expected save failure error")
	}
	assertDiskAndMemUnchanged("AddCalculation")

	if err := s.DeleteCalculation("owner@example.com", prof.ID, calcNoShare.ID); err == nil {
		t.Fatal("DeleteCalculation: expected save failure error")
	}
	assertDiskAndMemUnchanged("DeleteCalculation")

	if _, err := s.EnableShare("owner@example.com", prof.ID, calcNoShare.ID); err == nil {
		t.Fatal("EnableShare: expected save failure error")
	}
	assertDiskAndMemUnchanged("EnableShare")

	if err := s.RevokeShare("owner@example.com", prof.ID, calcShared.ID); err == nil {
		t.Fatal("RevokeShare: expected save failure error")
	}
	assertDiskAndMemUnchanged("RevokeShare")

	if _, err := s.AddDivination("owner@example.com", prof.ID, divRes); err == nil {
		t.Fatal("AddDivination: expected save failure error")
	}
	assertDiskAndMemUnchanged("AddDivination")

	if err := s.UpdateDivinationNote("owner@example.com", prof.ID, divNoShare.ID, "Новая заметка"); err == nil {
		t.Fatal("UpdateDivinationNote: expected save failure error")
	}
	assertDiskAndMemUnchanged("UpdateDivinationNote")

	if err := s.DeleteDivination("owner@example.com", prof.ID, divNoShare.ID); err == nil {
		t.Fatal("DeleteDivination: expected save failure error")
	}
	assertDiskAndMemUnchanged("DeleteDivination")

	if _, err := s.EnableDivinationShare("owner@example.com", prof.ID, divNoShare.ID); err == nil {
		t.Fatal("EnableDivinationShare: expected save failure error")
	}
	assertDiskAndMemUnchanged("EnableDivinationShare")

	if err := s.RevokeDivinationShare("owner@example.com", prof.ID, divShared.ID); err == nil {
		t.Fatal("RevokeDivinationShare: expected save failure error")
	}
	assertDiskAndMemUnchanged("RevokeDivinationShare")

	// Restore writeability and confirm subsequent valid write succeeds and persists.
	if os.Geteuid() == 0 {
		if err := os.RemoveAll(tmpBlocker); err != nil {
			t.Fatalf("RemoveAll tmpBlocker failed: %v", err)
		}
	} else {
		if err := os.Chmod(sub, 0o755); err != nil {
			t.Fatalf("Chmod 0755 failed: %v", err)
		}
	}

	p2, err := s.CreateProfile("owner@example.com", "Восстановленный")
	if err != nil {
		t.Fatalf("subsequent CreateProfile after restoring permissions failed: %v", err)
	}
	reloaded, err := NewStore(path)
	if err != nil {
		t.Fatalf("NewStore reload failed: %v", err)
	}
	if _, ok := reloaded.GetProfile("owner@example.com", p2.ID); !ok {
		t.Fatalf("expected new profile %s to persist after recovery", p2.ID)
	}
}
