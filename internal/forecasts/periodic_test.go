package forecasts

import (
	"math"
	"testing"
	"time"

	"astro-service/internal/domain"
)

func TestComputeBiorhythmsExactCycles(t *testing.T) {
	birth := time.Date(1990, 5, 10, 8, 30, 0, 0, time.UTC)

	// Day 0: all cycles are at 0%.
	rep0 := ComputeBiorhythms(birth, birth)
	if rep0.DaysLived != 0 {
		t.Fatalf("expected 0 days lived, got %d", rep0.DaysLived)
	}
	if len(rep0.Cycles) != 4 {
		t.Fatalf("expected 4 biorhythm cycles, got %d", len(rep0.Cycles))
	}
	for _, c := range rep0.Cycles {
		if math.Abs(c.Value) > 1e-6 || !c.IsCritical {
			t.Fatalf("expected critical 0 value at day 0 for %s, got %+v", c.ID, c)
		}
	}
	if len(rep0.Trend) != 7 {
		t.Fatalf("expected 7-day trend, got %d", len(rep0.Trend))
	}

	// Day 7: Emotional (28-day period) is at 1/4 cycle = +100%.
	rep7 := ComputeBiorhythms(birth, birth.AddDate(0, 0, 7))
	if rep7.DaysLived != 7 {
		t.Fatalf("expected 7 days lived, got %d", rep7.DaysLived)
	}
	if math.Abs(rep7.Cycles[1].Percent-100.0) > 0.1 {
		t.Fatalf("expected emotional cycle +100%% on day 7, got %.2f%%", rep7.Cycles[1].Percent)
	}
	if rep7.Cycles[1].Phase != "Пик" {
		t.Fatalf("expected Пик phase on day 7, got %q", rep7.Cycles[1].Phase)
	}

	// Day 21: Emotional (28-day period) is at 3/4 cycle = -100%.
	rep21 := ComputeBiorhythms(birth, birth.AddDate(0, 0, 21))
	if math.Abs(rep21.Cycles[1].Percent+100.0) > 0.1 {
		t.Fatalf("expected emotional cycle -100%% on day 21, got %.2f%%", rep21.Cycles[1].Percent)
	}
	if rep21.Cycles[1].Phase != "Минимум" {
		t.Fatalf("expected Минимум phase on day 21, got %q", rep21.Cycles[1].Phase)
	}

	// Day 23: Physical (23-day period) completes full cycle = 0%.
	rep23 := ComputeBiorhythms(birth, birth.AddDate(0, 0, 23))
	if math.Abs(rep23.Cycles[0].Value) > 1e-6 {
		t.Fatalf("expected physical cycle 0 on day 23, got %.4f", rep23.Cycles[0].Value)
	}
}

func TestComputePeriodicReport(t *testing.T) {
	birth := time.Date(1992, 7, 14, 9, 30, 0, 0, time.UTC)
	target := time.Date(2026, 4, 15, 12, 0, 0, 0, time.UTC)

	solarChart := &domain.ChartResult{
		Summary:    "Соляр 2026 года",
		HouseCusps: []float64{125.5},
	}

	rep, err := ComputePeriodicReport(PeriodicRequest{
		BirthDate:  birth,
		TargetDate: target,
		Latitude:   55.7558,
		Longitude:  37.6173,
		HasTime:    true,
	}, solarChart)
	if err != nil {
		t.Fatalf("ComputePeriodicReport failed: %v", err)
	}

	if rep.Daily.Date != "2026-04-15" {
		t.Fatalf("unexpected daily date: %s", rep.Daily.Date)
	}
	if rep.Daily.OverallScore < 15 || rep.Daily.OverallScore > 98 {
		t.Fatalf("daily overall score out of bounds: %d", rep.Daily.OverallScore)
	}
	if len(rep.Weekly.Days) != 7 {
		t.Fatalf("expected 7 days in weekly forecast, got %d", len(rep.Weekly.Days))
	}
	if len(rep.Monthly.Weeks) != 4 {
		t.Fatalf("expected 4 weeks in monthly forecast, got %d", len(rep.Monthly.Weeks))
	}
	if len(rep.Monthly.PeakDates) == 0 || len(rep.Monthly.CautionDates) == 0 {
		t.Fatal("expected peak and caution dates in monthly forecast")
	}
	if rep.SolarReturn.Year != 2026 || rep.SolarReturn.Age != 34 {
		t.Fatalf("unexpected solar return year/age: %d / %d", rep.SolarReturn.Year, rep.SolarReturn.Age)
	}
	if len(rep.SolarReturn.Planets) != 7 {
		t.Fatalf("expected 7 planets in solar return, got %d", len(rep.SolarReturn.Planets))
	}
	if rep.SolarReturn.Ascendant == "" || rep.SolarReturn.ChartSummary != "Соляр 2026 года" {
		t.Fatalf("expected enriched ascendant and chart summary, got %+v", rep.SolarReturn)
	}
	if len(rep.Biorhythms.Cycles) != 4 {
		t.Fatalf("expected 4 biorhythm cycles, got %d", len(rep.Biorhythms.Cycles))
	}
}

func TestComputePeriodicReportRequiresBirthDate(t *testing.T) {
	_, err := ComputePeriodicReport(PeriodicRequest{}, nil)
	if err == nil {
		t.Fatal("expected error when birth_date is zero")
	}
}
