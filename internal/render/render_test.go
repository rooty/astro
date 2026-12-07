package render

import (
	"strings"
	"testing"
	"time"

	"astro-service/internal/algorithms"
	"astro-service/internal/domain"
)

func TestRenderers(t *testing.T) {
	reg := algorithms.NewRegistry()
	alg, ok := reg.Get("tropical_equal")
	if !ok {
		t.Fatal("missing tropical_equal")
	}

	res, err := alg.Calculate(domain.BirthInput{
		Date:    time.Date(1990, 5, 20, 12, 0, 0, 0, time.UTC),
		HasTime: true,
	})
	if err != nil {
		t.Fatalf("calculate failed: %v", err)
	}

	wheel := RenderWheelSVG(res)
	if !strings.HasPrefix(wheel, "<svg") || !strings.HasSuffix(wheel, "</svg>") {
		t.Fatal("invalid wheel SVG output")
	}
	if !strings.Contains(wheel, "tropical_equal") {
		t.Fatal("wheel SVG missing algorithm ID")
	}

	balance := RenderBalanceSVG(res)
	if !strings.HasPrefix(balance, "<svg") || !strings.Contains(balance, "Баланс стихий") {
		t.Fatal("invalid balance SVG output")
	}

	posCSV, err := RenderPositionsCSV(res)
	if err != nil || !strings.Contains(posCSV, "Солнце") {
		t.Fatalf("invalid positions CSV: %v", err)
	}

	aspCSV, err := RenderAspectsCSV(res)
	if err != nil || !strings.Contains(aspCSV, "BodyA,Aspect,Group,BodyB") {
		t.Fatalf("invalid aspects CSV: %v", err)
	}

	md := RenderMarkdown(res)
	if !strings.Contains(md, "# Астрологический расчёт") || !strings.Contains(md, "## Положения небесных тел") {
		t.Fatal("invalid Markdown output")
	}

	grid := RenderAspectGridSVG(res)
	if !strings.HasPrefix(grid, "<svg") || !strings.Contains(grid, "aspect-grid-svg") {
		t.Fatal("invalid aspect grid SVG output")
	}

	synAlg, _ := reg.Get("synastry")
	partner := time.Date(1993, 8, 10, 12, 0, 0, 0, time.UTC)
	synRes, err := synAlg.Calculate(domain.BirthInput{
		Date:        time.Date(1990, 5, 20, 12, 0, 0, 0, time.UTC),
		PartnerDate: &partner,
		HasTime:     true,
	})
	if err != nil {
		t.Fatalf("synastry failed: %v", err)
	}
	biwheel := RenderBiWheelSVG(synRes)
	if !strings.HasPrefix(biwheel, "<svg") || !strings.Contains(biwheel, "biwheel-svg") {
		t.Fatal("invalid bi-wheel SVG output")
	}

	matAlg, _ := reg.Get("destiny_matrix")
	matRes, err := matAlg.Calculate(domain.BirthInput{
		Date:      time.Date(1992, 7, 14, 12, 0, 0, 0, time.UTC),
		LocalDate: "1992-07-14",
	})
	if err != nil {
		t.Fatalf("destiny_matrix failed: %v", err)
	}
	matSVG := RenderDestinyMatrixSVG(matRes)
	if !strings.HasPrefix(matSVG, "<svg") || !strings.Contains(matSVG, "matrix-svg") {
		t.Fatal("invalid destiny matrix SVG output")
	}
}
