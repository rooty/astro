package divination

import "time"

// DivinationRequest specifies parameters for casting Tarot, Runes, I-Ching, or AstroDice.
type DivinationRequest struct {
	System        string    `json:"system"`
	Spread        string    `json:"spread"`
	Question      string    `json:"question,omitempty"`
	Mode          string    `json:"mode,omitempty"` // "live" (crypto/rand) or "daily" (deterministic)
	AllowReversed bool      `json:"allow_reversed"`
	IncludeWyrd   bool      `json:"include_wyrd"`
	RuneTradition string    `json:"rune_tradition,omitempty"` // "futhark", "slavic", "ogham"
	ManualCards   []string  `json:"manual_cards,omitempty"`
	ExtraForPos   int       `json:"extra_for_pos,omitempty"`
	Significator  string    `json:"significator,omitempty"`
	ProfileID     string    `json:"profile_id,omitempty"`
	At            time.Time `json:"at,omitempty"`
}

// SpreadOption describes an available spread for a divination system.
type SpreadOption struct {
	ID          string `json:"id"`
	System      string `json:"system"`
	Name        string `json:"name"`
	Count       int    `json:"count"`
	Description string `json:"description"`
}

// DivinationCard represents a drawn Tarot card, Elder Futhark Rune, or AstroDice face.
type DivinationCard struct {
	Position        int    `json:"position"`
	PositionName    string `json:"position_name"`
	PositionMeaning string `json:"position_meaning"`
	ID              string `json:"id"`
	Name            string `json:"name"`
	Symbol          string `json:"symbol"`
	Subtitle        string `json:"subtitle,omitempty"`
	Element         string `json:"element,omitempty"`
	AstroLink       string `json:"astro_link,omitempty"`
	Number          int    `json:"number"`
	Reversed        bool   `json:"reversed,omitempty"`
	CanReverse      bool   `json:"can_reverse"`
	Keywords        string `json:"keywords"`
	Meaning         string `json:"meaning"`
	Advice          string `json:"advice"`
}

// IChingLine represents a single line (bottom 1 to top 6) of an I-Ching hexagram.
type IChingLine struct {
	Number   int    `json:"number"`
	Value    int    `json:"value"` // 6=old yin (changing), 7=young yang, 8=young yin, 9=old yang (changing)
	Yang     bool   `json:"yang"`
	Changing bool   `json:"changing"`
	Label    string `json:"label"`
}

// IChingResult holds the primary and optional transformed I-Ching hexagram.
type IChingResult struct {
	PrimaryNumber      int          `json:"primary_number"`
	PrimaryName        string       `json:"primary_name"`
	PrimarySymbol      string       `json:"primary_symbol"`
	PrimarySummary     string       `json:"primary_summary"`
	PrimaryAdvice      string       `json:"primary_advice"`
	NuclearNumber      int          `json:"nuclear_number,omitempty"`
	NuclearName        string       `json:"nuclear_name,omitempty"`
	NuclearSymbol      string       `json:"nuclear_symbol,omitempty"`
	NuclearSummary     string       `json:"nuclear_summary,omitempty"`
	ChangedLines       []string     `json:"changed_lines,omitempty"`
	HasChanging        bool         `json:"has_changing"`
	TransformedNumber  int          `json:"transformed_number,omitempty"`
	TransformedName    string       `json:"transformed_name,omitempty"`
	TransformedSymbol  string       `json:"transformed_symbol,omitempty"`
	TransformedSummary string       `json:"transformed_summary,omitempty"`
	Lines              []IChingLine `json:"lines"`
}

// SkyBackdrop captures real astronomical conditions at the moment of the reading.
type SkyBackdrop struct {
	Timestamp    string   `json:"timestamp"`
	MoonPhase    string   `json:"moon_phase"`
	LunarDay     int      `json:"lunar_day"`
	MoonSign     string   `json:"moon_sign"`
	RetroPlanets []string `json:"retro_planets,omitempty"`
	Note         string   `json:"note"`
}

// DivinationResult is the unified output for any divination cast.
type DivinationResult struct {
	System         string           `json:"system"`
	SystemName     string           `json:"system_name"`
	Spread         string           `json:"spread"`
	SpreadName     string           `json:"spread_name"`
	Mode           string           `json:"mode"`
	Question       string           `json:"question,omitempty"`
	CreatedAt      time.Time        `json:"created_at"`
	Sky            SkyBackdrop      `json:"sky"`
	Items          []DivinationCard `json:"items,omitempty"`
	IChing         *IChingResult    `json:"iching,omitempty"`
	Quintessence   string           `json:"quintessence,omitempty"`
	RuneFormula    string           `json:"rune_formula,omitempty"`
	BindruneSVG    string           `json:"bindrune_svg,omitempty"`
	BottomCard     *DivinationCard  `json:"bottom_card,omitempty"`
	Patterns       []string         `json:"patterns,omitempty"`
	Significator   string           `json:"significator,omitempty"`
	ElementBalance map[string]int   `json:"element_balance,omitempty"`
	Synthesis      string           `json:"synthesis"`
}
