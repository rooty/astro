package geo

import "testing"

func TestSearchCities(t *testing.T) {
	// Empty query returns default top cities
	def := Search("", 5)
	if len(def) != 5 {
		t.Fatalf("expected 5 default cities, got %d", len(def))
	}

	// Russian prefix match
	ru := Search("моск", 5)
	if len(ru) == 0 || ru[0].Name != "Москва" {
		t.Fatalf("expected Москва first, got %+v", ru)
	}

	// English match
	en := Search("berlin", 5)
	if len(en) == 0 || en[0].Name != "Берлин" {
		t.Fatalf("expected Берлин for 'berlin', got %+v", en)
	}

	// Country match
	byCountry := Search("Украина", 10)
	if len(byCountry) < 3 {
		t.Fatalf("expected multiple cities for Украина, got %d", len(byCountry))
	}

	// ё ≈ е normalization
	yo := Search("орел", 5)
	if len(yo) == 0 || yo[0].Name != "Орёл" {
		t.Fatalf("expected Орёл for 'орел', got %+v", yo)
	}
}
