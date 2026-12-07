package interpret

import (
	"strings"
	"testing"
	"time"

	"astro-service/internal/algorithms"
	"astro-service/internal/domain"
)

func TestBuildInterpretation(t *testing.T) {
	reg := algorithms.NewRegistry()
	alg, ok := reg.Get("avestan_globa")
	if !ok {
		t.Fatal("missing avestan_globa")
	}

	res, err := alg.Calculate(domain.BirthInput{
		Date:    time.Date(1992, 7, 14, 9, 30, 0, 0, time.UTC),
		HasTime: true,
	})
	if err != nil {
		t.Fatalf("Calculate failed: %v", err)
	}

	rep := Build(res)
	if len(rep.Sections) < 4 {
		t.Fatalf("expected at least 4 detailed interpretation sections, got %d", len(rep.Sections))
	}

	joined := rep.Headline
	for _, s := range rep.Sections {
		joined += " " + s.Title + " " + strings.Join(s.Items, " ")
	}
	for _, want := range []string{"Солнце", "Плутон", "Лилит", "Аспектный профиль", "Формулы души"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected detailed interpretation to mention %q", want)
		}
	}
}
