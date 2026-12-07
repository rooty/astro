package domain

import "time"

// BirthInput represents the input parameters for astrological calculations.
type BirthInput struct {
	Date             time.Time  `json:"date"`
	LocalDate        string     `json:"local_date,omitempty"`
	EventDate        *time.Time `json:"event_date,omitempty"`
	PartnerDate      *time.Time `json:"partner_date,omitempty"`
	LocalPartnerDate string     `json:"local_partner_date,omitempty"`
	HasTime          bool       `json:"has_time"`
	TimeUnknown      bool       `json:"time_unknown,omitempty"`
	Latitude         float64    `json:"latitude"`
	Longitude        float64    `json:"longitude"`
	Label            string     `json:"label,omitempty"`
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
	Declination  float64  `json:"declination"`
	OutOfBounds  bool     `json:"out_of_bounds,omitempty"`
	Stationary   bool     `json:"stationary,omitempty"`
	SpeedDeg     float64  `json:"speed_deg,omitempty"`
	SignIndex    int      `json:"sign_index"`
	SignName     string   `json:"sign_name"`
	SignSymbol   string   `json:"sign_symbol"`
	DegreeInSign float64  `json:"degree_in_sign"`
	Decan        int      `json:"decan,omitempty"`
	Element      Element  `json:"element"`
	Modality     Modality `json:"modality"`
	House        int      `json:"house"`
	Dignity      string   `json:"dignity"`
	AfetikaScore int      `json:"afetika_score"`
	Retrograde   bool     `json:"retrograde,omitempty"`
	Nakshatra    string   `json:"nakshatra,omitempty"`
	Pada         int      `json:"pada,omitempty"`
}

// DeclinationAspect describes a Parallel or Contra-Parallel in equatorial declination.
type DeclinationAspect struct {
	BodyA string  `json:"body_a"`
	BodyB string  `json:"body_b"`
	Type  string  `json:"type"`
	Orb   float64 `json:"orb"`
}

// MutualReception describes two planets occupying each other's domicile signs.
type MutualReception struct {
	BodyA string `json:"body_a"`
	SignA string `json:"sign_a"`
	BodyB string `json:"body_b"`
	SignB string `json:"sign_b"`
}

// KootaItem describes one factor of the 36-point Vedic Ashtakoota compatibility score.
type KootaItem struct {
	Name  string  `json:"name"`
	Score float64 `json:"score"`
	Max   float64 `json:"max"`
	Note  string  `json:"note,omitempty"`
}

// VedicInfo holds Jyotish metrics (Moon Nakshatra, Vimshottari Dasha, Ashtakoota compatibility).
type VedicInfo struct {
	MoonNakshatra     string      `json:"moon_nakshatra"`
	MoonPada          int         `json:"moon_pada"`
	MoonLord          string      `json:"moon_lord"`
	Mahadasha         string      `json:"mahadasha"`
	MahadashaStart    string      `json:"mahadasha_start"`
	MahadashaEnd      string      `json:"mahadasha_end"`
	Antardasha        string      `json:"antardasha"`
	AntardashaEnd     string      `json:"antardasha_end"`
	AshtakootaScore   float64     `json:"ashtakoota_score,omitempty"`
	AshtakootaMax     float64     `json:"ashtakoota_max,omitempty"`
	AshtakootaVerdict string      `json:"ashtakoota_verdict,omitempty"`
	Kootas            []KootaItem `json:"kootas,omitempty"`
}

// HumanDesignGate describes a single planetary activation in the 64-gate Rave Mandala.
type HumanDesignGate struct {
	Body      string  `json:"body"`
	Symbol    string  `json:"symbol"`
	Gate      int     `json:"gate"`
	Line      int     `json:"line"`
	Longitude float64 `json:"longitude"`
}

// HumanDesignInfo holds Personality (birth) and Design (-88° solar arc) 64-gate activations.
type HumanDesignInfo struct {
	DesignTime  time.Time         `json:"design_time"`
	Profile     string            `json:"profile"`
	Cross       string            `json:"cross"`
	Personality []HumanDesignGate `json:"personality"`
	Design      []HumanDesignGate `json:"design"`
}

// MatrixChakraRow represents one row in the 7-chakra Health Card table.
type MatrixChakraRow struct {
	Number   int    `json:"number"`
	Name     string `json:"name"`
	Theme    string `json:"theme"`
	Organs   string `json:"organs"`
	Color    string `json:"color"`
	Physics  int    `json:"physics"`
	Energy   int    `json:"energy"`
	Emotions int    `json:"emotions"`
}

// MatrixYearNode represents one point on the 0..80 year octagon perimeter.
type MatrixYearNode struct {
	Index    int     `json:"index"`
	AgeStart float64 `json:"age_start"`
	Label    string  `json:"label"`
	Arcana   int     `json:"arcana"`
}

// MatrixCompatibilityContext describes one of the 3 compatibility focus areas (Love, Business, Parent-Child).
type MatrixCompatibilityContext struct {
	Title   string `json:"title"`
	Triplet string `json:"triplet"`
	Summary string `json:"summary"`
}

// DestinyMatrixInfo holds the complete 22-Arcana Matrix of Destiny calculation.
type DestinyMatrixInfo struct {
	IsCompatibility bool   `json:"is_compatibility,omitempty"`
	PartnerLabel    string `json:"partner_label,omitempty"`

	A      int `json:"a"`
	B      int `json:"b"`
	C      int `json:"c"`
	D      int `json:"d"`
	Center int `json:"center"`

	E int `json:"e"`
	F int `json:"f"`
	G int `json:"g"`
	H int `json:"h"`

	A1 int `json:"a1"`
	A2 int `json:"a2"`
	A3 int `json:"a3"`
	B1 int `json:"b1"`
	B2 int `json:"b2"`
	B3 int `json:"b3"`
	C1 int `json:"c1"`
	C2 int `json:"c2"`
	D1 int `json:"d1"`
	D2 int `json:"d2"`

	E1 int `json:"e1"`
	E2 int `json:"e2"`
	F1 int `json:"f1"`
	F2 int `json:"f2"`
	G1 int `json:"g1"`
	G2 int `json:"g2"`
	H1 int `json:"h1"`
	H2 int `json:"h2"`

	BalanceM int `json:"balance_m"`
	LoveN    int `json:"love_n"`
	MoneyO   int `json:"money_o"`

	AncestralPower int    `json:"ancestral_power"`
	InnerPowerCode string `json:"inner_power_code"`
	Sky            int    `json:"sky"`
	Earth          int    `json:"earth"`
	Purpose1       int    `json:"purpose_1"`
	MaleLine       int    `json:"male_line"`
	FemaleLine     int    `json:"female_line"`
	Purpose2       int    `json:"purpose_2"`
	Purpose3       int    `json:"purpose_3"`
	Purpose4       int    `json:"purpose_4"`

	Chakras       []MatrixChakraRow `json:"chakras"`
	TotalPhysics  int               `json:"total_physics"`
	TotalEnergy   int               `json:"total_energy"`
	TotalEmotions int               `json:"total_emotions"`

	YearNodes         []MatrixYearNode `json:"year_nodes"`
	EventAge          int              `json:"event_age"`
	ActiveNodeIndex   int              `json:"active_node_index"`
	PeriodE1          int              `json:"period_e1"`
	PeriodE2          int              `json:"period_e2"`
	PeriodE3          int              `json:"period_e3"`
	CalendarYearArc   int              `json:"calendar_year_arc"`
	PersonalYearArc   int              `json:"personal_year_arc"`
	PersonalMonthArc  int              `json:"personal_month_arc"`
	PersonalDayArc    int              `json:"personal_day_arc"`
	SolarWindowNotice string           `json:"solar_window_notice,omitempty"`
	Triggers          []string         `json:"triggers,omitempty"`

	CompatContexts []MatrixCompatibilityContext `json:"compat_contexts,omitempty"`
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
	DominantPlanets    []DominantPlanet    `json:"dominant_planets,omitempty"`
	DominantSigns      []DominantSign      `json:"dominant_signs,omitempty"`
	DeclinationAspects []DeclinationAspect `json:"declination_aspects,omitempty"`
	MutualReceptions   []MutualReception   `json:"mutual_receptions,omitempty"`
	Vedic              *VedicInfo          `json:"vedic,omitempty"`
	HumanDesign        *HumanDesignInfo    `json:"human_design,omitempty"`
	DestinyMatrix      *DestinyMatrixInfo  `json:"destiny_matrix,omitempty"`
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
	ReportAspectGrid  ReportType = "aspect_grid"
)
