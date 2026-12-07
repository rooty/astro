package domain

import "time"

// BirthInput represents the input parameters for astrological calculations.
type BirthInput struct {
	Date        time.Time  `json:"date"`
	EventDate   *time.Time `json:"event_date,omitempty"`
	PartnerDate *time.Time `json:"partner_date,omitempty"`
	HasTime     bool       `json:"has_time"`
	TimeUnknown bool       `json:"time_unknown,omitempty"`
	Latitude    float64    `json:"latitude"`
	Longitude   float64    `json:"longitude"`
	Label       string     `json:"label,omitempty"`
}

// Element represents one of the four classical elements.
type Element string

const (
	ElementFire  Element = "Огонь"
	ElementEarth Element = "Земля"
	ElementAir   Element = "Воздух"
	ElementWater Element = "Вода"
)

// Modality represents one of the three zodiac modalities.
type Modality string

const (
	ModalityCardinal Modality = "Кардинальный"
	ModalityFixed    Modality = "Фиксированный"
	ModalityMutable  Modality = "Мутабельный"
)

// PlanetPosition describes a celestial body's computed position.
type PlanetPosition struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Symbol       string   `json:"symbol"`
	Longitude    float64  `json:"longitude"`
	SignIndex    int      `json:"sign_index"`
	SignName     string   `json:"sign_name"`
	SignSymbol   string   `json:"sign_symbol"`
	DegreeInSign float64  `json:"degree_in_sign"`
	Element      Element  `json:"element"`
	Modality     Modality `json:"modality"`
	House        int      `json:"house"`
	Dignity      string   `json:"dignity"`
	AfetikaScore int      `json:"afetika_score"`
	Retrograde   bool     `json:"retrograde,omitempty"`
}

// Aspect describes an angular relationship between two celestial bodies.
type Aspect struct {
	BodyA     string  `json:"body_a"`
	BodyB     string  `json:"body_b"`
	Name      string  `json:"name"`
	Symbol    string  `json:"symbol"`
	Group     string  `json:"group"`
	Angle     float64 `json:"angle"`
	Orb       float64 `json:"orb"`
	Exactness float64 `json:"exactness"`
	Harmonic  bool    `json:"harmonic"`
}

// DispositorLink describes a planet-to-sign-ruler link for Formula Dushi (dispositor chains).
type DispositorLink struct {
	Body        string `json:"body"`
	Symbol      string `json:"symbol"`
	SignName    string `json:"sign_name"`
	Ruler       string `json:"ruler"`
	RulerSymbol string `json:"ruler_symbol"`
	InCenter    bool   `json:"in_center"`
}

// AspectPattern describes a geometric aspect configuration (Grand Trine, T-Square, Yod, etc.).
type AspectPattern struct {
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	Points      []string `json:"points"`
	Description string   `json:"description"`
}

// StarHit describes a conjunction between a celestial body and a bright fixed star.
type StarHit struct {
	StarName   string  `json:"star_name"`
	StarNameRu string  `json:"star_name_ru"`
	Body       string  `json:"body"`
	BodySymbol string  `json:"body_symbol"`
	Orb        float64 `json:"orb"`
	Longitude  float64 `json:"longitude"`
}

// HemisphereSummary holds planet distribution across chart hemispheres.
type HemisphereSummary struct {
	East  int `json:"east"`
	West  int `json:"west"`
	North int `json:"north"`
	South int `json:"south"`
}

// TraditionalInfo holds classical Hellenistic/traditional chart metrics.
type TraditionalInfo struct {
	Sect            string  `json:"sect"`
	MoonPhase       string  `json:"moon_phase"`
	MoonIllumPct    float64 `json:"moon_illum_pct"`
	LunarDay        int     `json:"lunar_day"`
	FortuneSign     string  `json:"fortune_sign"`
	FortuneDegree   float64 `json:"fortune_degree"`
	FortuneHouse    int     `json:"fortune_house,omitempty"`
	ProfectionAge   int     `json:"profection_age"`
	ProfectionHouse int     `json:"profection_house"`
	ProfectionSign  string  `json:"profection_sign"`
	ProfectionLord  string  `json:"profection_lord"`
}

// ChartShapeInfo describes the Jones chart shape classification.
type ChartShapeInfo struct {
	Code    string  `json:"code"`
	Name    string  `json:"name"`
	Leading string  `json:"leading"`
	Handle  string  `json:"handle,omitempty"`
	Span    float64 `json:"span"`
}

// DominantPlanet describes one of the top-scoring dominant planets.
type DominantPlanet struct {
	Name    string   `json:"name"`
	Symbol  string   `json:"symbol"`
	Score   float64  `json:"score"`
	Reasons []string `json:"reasons,omitempty"`
}

// DominantSign describes one of the top-weighted zodiac signs.
type DominantSign struct {
	Sign    string `json:"sign"`
	Symbol  string `json:"symbol"`
	Percent int    `json:"percent"`
}

// BalanceEntry holds counts and percentages for a category.
type BalanceEntry struct {
	Label   string  `json:"label"`
	Count   int     `json:"count"`
	Percent float64 `json:"percent"`
}

// ChartResult is the unified output produced by any calculation algorithm.
type ChartResult struct {
	Input         BirthInput       `json:"input"`
	AlgorithmID   string           `json:"algorithm_id"`
	AlgorithmName string           `json:"algorithm_name"`
	Summary       string           `json:"summary"`
	Ascendant      float64          `json:"ascendant"`
	TimeUnknown    bool             `json:"time_unknown,omitempty"`
	HouseCusps     []float64        `json:"house_cusps,omitempty"`
	Positions      []PlanetPosition `json:"positions"`
	Aspects        []Aspect         `json:"aspects"`
	NatalPositions []PlanetPosition `json:"natal_positions,omitempty"`
	NatalAspects   []Aspect         `json:"natal_aspects,omitempty"`
	Elements       []BalanceEntry     `json:"elements"`
	Modalities     []BalanceEntry     `json:"modalities"`
	Dispositors    []DispositorLink   `json:"dispositors,omitempty"`
	Patterns        []AspectPattern    `json:"patterns,omitempty"`
	Stars           []StarHit          `json:"stars,omitempty"`
	Hemispheres     *HemisphereSummary `json:"hemispheres,omitempty"`
	Traditional     *TraditionalInfo   `json:"traditional,omitempty"`
	Shape           *ChartShapeInfo    `json:"shape,omitempty"`
	DominantPlanets []DominantPlanet   `json:"dominant_planets,omitempty"`
	DominantSigns   []DominantSign     `json:"dominant_signs,omitempty"`
}

// AlgorithmInfo describes a selectable calculation algorithm.
type AlgorithmInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// ReportType describes an available chart or table view.
type ReportType string

const (
	ReportWheel       ReportType = "wheel"
	ReportBalance     ReportType = "balance"
	ReportPositions   ReportType = "positions"
	ReportAspects     ReportType = "aspects"
	ReportDispositors ReportType = "dispositors"
	ReportStructure   ReportType = "structure"
)
