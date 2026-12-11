package forecasts

import (
	"context"
	"testing"
	"time"
)

func TestInterpretDream_DeterministicAndFallback(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("OPENAI_API_KEY", "")

	if _, err := InterpretDream(context.Background(), DreamRequest{Text: "   "}); err == nil {
		t.Fatal("expected error for empty dream text")
	}

	res, err := InterpretDream(context.Background(), DreamRequest{
		Text: "Я летел над спокойным морем, а потом нашёл золотой ключ от старого дома.",
		Mood: "вдохновлённый",
		Date: time.Date(2026, 3, 15, 9, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("InterpretDream failed: %v", err)
	}
	if res.AIUsed {
		t.Fatal("expected AIUsed=false when API keys are unset")
	}
	if res.DeterministicSummary == "" {
		t.Fatal("expected non-empty deterministic summary")
	}
	if res.MoonContext == "" {
		t.Fatal("expected non-empty moon context")
	}
	if len(res.MatchedSymbols) < 4 {
		t.Fatalf("expected at least 4 matched symbols (flight, water, money/door, house), got %d", len(res.MatchedSymbols))
	}

	// Unmatched symbols should still yield a graceful personal vision fallback.
	unmatched, err := InterpretDream(context.Background(), DreamRequest{
		Text: "Странный абстрактный узор из геометрических линий.",
		Date: time.Date(2026, 3, 15, 9, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("InterpretDream unmatched failed: %v", err)
	}
	if len(unmatched.MatchedSymbols) != 1 || unmatched.MatchedSymbols[0].Key != "personal_vision" {
		t.Fatalf("expected personal_vision fallback, got %+v", unmatched.MatchedSymbols)
	}
}

func TestBuildLunarDayAndMonth(t *testing.T) {
	day := BuildLunarDay(time.Date(2026, 5, 10, 12, 0, 0, 0, time.UTC))
	if day.LunarDay < 1 || day.LunarDay > 30 {
		t.Fatalf("invalid lunar day: %d", day.LunarDay)
	}
	if day.MoonPhase == "" || day.MoonSign == "" || day.Nakshatra == "" {
		t.Fatalf("missing moon metadata: %+v", day)
	}
	for _, sc := range []int{day.HaircutScore, day.SkincareScore, day.HealthScore, day.GardenScore} {
		if sc < 1 || sc > 5 {
			t.Fatalf("score out of [1..5]: %d", sc)
		}
	}
	if day.HaircutAdvice == "" || day.SkincareAdvice == "" || day.HealthAdvice == "" || day.GardenAdvice == "" {
		t.Fatal("expected non-empty advice strings")
	}

	feb := BuildLunarMonth(2024, 2) // leap year
	if len(feb.Days) != 29 {
		t.Fatalf("expected 29 days in Feb 2024, got %d", len(feb.Days))
	}
	if feb.MonthName != "Февраль" {
		t.Fatalf("unexpected month name: %s", feb.MonthName)
	}
}

func TestDrawCardOfTheDay(t *testing.T) {
	date := time.Date(2026, 4, 20, 10, 0, 0, 0, time.UTC)

	c1, err := DrawCardOfTheDay(CardOfDayRequest{System: "tarot", Mode: "daily", Date: date, ProfileID: "p1"})
	if err != nil {
		t.Fatalf("tarot daily failed: %v", err)
	}
	c2, err := DrawCardOfTheDay(CardOfDayRequest{System: "tarot", Mode: "daily", Date: date, ProfileID: "p1"})
	if err != nil {
		t.Fatalf("tarot daily repeat failed: %v", err)
	}
	if c1.Card.ID != c2.Card.ID || c1.Card.Reversed != c2.Card.Reversed {
		t.Fatalf("expected deterministic daily card, got %+v vs %+v", c1.Card, c2.Card)
	}

	runes, err := DrawCardOfTheDay(CardOfDayRequest{System: "runes", Mode: "daily", Date: date})
	if err != nil {
		t.Fatalf("runes daily failed: %v", err)
	}
	if runes.Card.Name == "" {
		t.Fatal("expected non-empty rune name")
	}

	leno, err := DrawCardOfTheDay(CardOfDayRequest{System: "lenormand", Mode: "live", Date: date})
	if err != nil {
		t.Fatalf("lenormand live failed: %v", err)
	}
	if leno.Card.Name == "" || len(leno.ExtraCards) != 2 {
		t.Fatalf("expected lenormand card + 2 extra cards, got %+v (extra=%d)", leno.Card, len(leno.ExtraCards))
	}

	if _, err := DrawCardOfTheDay(CardOfDayRequest{System: "unknown"}); err == nil {
		t.Fatal("expected error for unsupported system")
	}
	if _, err := DrawCardOfTheDay(CardOfDayRequest{System: "tarot", Mode: "badmode"}); err == nil {
		t.Fatal("expected error for invalid mode")
	}
}

func TestBuildEverydayForecast(t *testing.T) {
	res, err := BuildEverydayForecast(EverydayRequest{
		Date:       time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC),
		CardSystem: "tarot",
		CardMode:   "daily",
	})
	if err != nil {
		t.Fatalf("BuildEverydayForecast failed: %v", err)
	}
	if res.Date != "2026-06-01" {
		t.Fatalf("unexpected date: %s", res.Date)
	}
	if len(res.LunarMonth.Days) != 30 {
		t.Fatalf("expected 30 days in June, got %d", len(res.LunarMonth.Days))
	}
	if res.CardOfDay.Card.Name == "" {
		t.Fatal("expected card of the day")
	}
}
