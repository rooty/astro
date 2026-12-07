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
}
