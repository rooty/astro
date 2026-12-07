package divination

import (
	"strings"
	"testing"
	"time"
)

func TestDecksAndKingWenCompleteness(t *testing.T) {
	// 1. Tarot: 78 unique cards
	deck := BuildTarotDeck()
	if len(deck) != 78 {
		t.Fatalf("expected 78 tarot cards, got %d", len(deck))
	}
	seenTarot := map[string]bool{}
	for _, c := range deck {
		if seenTarot[c.ID] {
			t.Fatalf("duplicate tarot card ID: %s", c.ID)
		}
		seenTarot[c.ID] = true
	}

	// 2. Runes: 24 Elder Futhark (9 non-reversible, 15 reversible)
	if len(ElderFuthark) != 24 {
		t.Fatalf("expected 24 Elder Futhark runes, got %d", len(ElderFuthark))
	}
	revCount, nonRevCount := 0, 0
	for _, r := range ElderFuthark {
		if r.CanReverse {
			revCount++
		} else {
			nonRevCount++
		}
	}
	if nonRevCount != 9 || revCount != 15 {
		t.Fatalf("expected 9 non-reversible and 15 reversible runes, got %d / %d", nonRevCount, revCount)
	}

	// 3. I-Ching King Wen 8x8 table must cover 1..64 uniquely
	seenHex := map[int]bool{}
	for l := 0; l < 8; l++ {
		for u := 0; u < 8; u++ {
			num := kingWenTable[l][u]
			if num < 1 || num > 64 {
				t.Fatalf("invalid hexagram number %d at (%d,%d)", num, l, u)
			}
			if seenHex[num] {
				t.Fatalf("duplicate hexagram number %d in kingWenTable", num)
			}
			seenHex[num] = true
		}
	}
	if len(seenHex) != 64 {
		t.Fatalf("expected 64 unique hexagrams, got %d", len(seenHex))
	}
}

func TestAllDivinationSpreadsAndDailyDeterminism(t *testing.T) {
	now := time.Date(2026, 12, 7, 15, 0, 0, 0, time.UTC)

	// Tarot spreads
	for _, sp := range SpreadsForSystem("tarot") {
		res, err := Cast(DivinationRequest{
			System:        "tarot",
			Spread:        sp.ID,
			Question:      "Тест",
			Mode:          "live",
			AllowReversed: true,
			At:            now,
		})
		if err != nil {
			t.Fatalf("tarot %s failed: %v", sp.ID, err)
		}
		if len(res.Items) != sp.Count || res.Quintessence == "" {
			t.Fatalf("unexpected tarot %s result: items=%d quint=%q", sp.ID, len(res.Items), res.Quintessence)
		}
		if svg := RenderDivinationSVG(res); !strings.HasPrefix(svg, "<svg") {
			t.Fatalf("invalid SVG for tarot %s", sp.ID)
		}
		if md := RenderDivinationMarkdown(res); !strings.Contains(md, "## Выпавшие позиции") {
			t.Fatalf("invalid Markdown for tarot %s", sp.ID)
		}
	}

	// Rune spreads + Wyrd
	for _, sp := range SpreadsForSystem("runes") {
		res, err := Cast(DivinationRequest{
			System:        "runes",
			Spread:        sp.ID,
			Mode:          "live",
			AllowReversed: true,
			IncludeWyrd:   true,
			At:            now,
		})
		if err != nil {
			t.Fatalf("runes %s failed: %v", sp.ID, err)
		}
		if len(res.Items) != sp.Count || res.RuneFormula == "" {
			t.Fatalf("unexpected runes %s result", sp.ID)
		}
		if svg := RenderDivinationSVG(res); !strings.HasPrefix(svg, "<svg") {
			t.Fatalf("invalid SVG for runes %s", sp.ID)
		}
	}

	// I-Ching
	icRes, err := Cast(DivinationRequest{System: "iching", Mode: "live", At: now})
	if err != nil || icRes.IChing == nil || len(icRes.IChing.Lines) != 6 {
		t.Fatalf("iching failed: %v, %+v", err, icRes.IChing)
	}
	if svg := RenderDivinationSVG(icRes); !strings.HasPrefix(svg, "<svg") {
		t.Fatal("invalid iching SVG")
	}

	// AstroDice
	diceRes, err := Cast(DivinationRequest{System: "astrodice", Mode: "live", At: now})
	if err != nil || len(diceRes.Items) != 3 {
		t.Fatalf("astrodice failed: %v", err)
	}
	if svg := RenderDivinationSVG(diceRes); !strings.HasPrefix(svg, "<svg") {
		t.Fatal("invalid astrodice SVG")
	}

	// Daily mode determinism
	d1, _ := Cast(DivinationRequest{System: "tarot", Spread: "celtic_cross", Mode: "daily", ProfileID: "p1", Question: "Q", At: now})
	d2, _ := Cast(DivinationRequest{System: "tarot", Spread: "celtic_cross", Mode: "daily", ProfileID: "p1", Question: "Q", At: now})
	for i := range d1.Items {
		if d1.Items[i].ID != d2.Items[i].ID || d1.Items[i].Reversed != d2.Items[i].Reversed {
			t.Fatalf("daily mode not deterministic at index %d", i)
		}
	}
}

func TestExtendedSystemsAndFeatures(t *testing.T) {
	now := time.Date(2026, 12, 7, 15, 0, 0, 0, time.UTC)

	// New Tarot spreads + BottomCard + ManualCards
	wheelRes, err := Cast(DivinationRequest{
		System:      "tarot",
		Spread:      "wheel_of_year",
		ManualCards: []string{"maj_0", "I. Маг"},
		At:          now,
	})
	if err != nil || len(wheelRes.Items) != 12 || wheelRes.BottomCard == nil {
		t.Fatalf("wheel_of_year failed: err=%v items=%d bottom=%v", err, len(wheelRes.Items), wheelRes.BottomCard)
	}
	if wheelRes.Items[0].ID != "maj_0" || wheelRes.Items[1].ID != "maj_1" {
		t.Fatalf("manual cards not honored: got %s, %s", wheelRes.Items[0].ID, wheelRes.Items[1].ID)
	}

	// Slavic Runes & Celtic Ogham + Bindrune SVG
	for _, trad := range []string{"slavic", "ogham"} {
		rRes, err := Cast(DivinationRequest{System: "runes", Spread: "norns", RuneTradition: trad, At: now})
		if err != nil || len(rRes.Items) != 3 || !strings.HasPrefix(rRes.BindruneSVG, "<svg") {
			t.Fatalf("rune tradition %s failed: err=%v svg=%q", trad, err, rRes.BindruneSVG)
		}
	}

	// I-Ching Nuclear Hexagram
	icRes, err := Cast(DivinationRequest{System: "iching", At: now})
	if err != nil || icRes.IChing == nil || icRes.IChing.NuclearNumber < 1 || icRes.IChing.NuclearNumber > 64 {
		t.Fatalf("iching nuclear hexagram invalid: %+v", icRes.IChing)
	}

	// Lenormand, MAC, Geomancy, Playing Cards
	for _, sys := range []string{"lenormand", "mac", "geomancy", "playing"} {
		for _, sp := range SpreadsForSystem(sys) {
			res, err := Cast(DivinationRequest{System: sys, Spread: sp.ID, At: now})
			if err != nil || len(res.Items) != sp.Count {
				t.Fatalf("%s/%s failed: err=%v items=%d want=%d", sys, sp.ID, err, len(res.Items), sp.Count)
			}
			if svg := RenderDivinationSVG(res); !strings.HasPrefix(svg, "<svg") {
				t.Fatalf("invalid SVG for %s/%s", sys, sp.ID)
			}
		}
	}
}
