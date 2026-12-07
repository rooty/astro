package algorithms

import (
	"fmt"
	"math"
	"sort"
	"time"

	"astro-service/internal/astro"
	"astro-service/internal/domain"
)

// Algorithm defines a selectable astrological calculation strategy.
type Algorithm interface {
	Info() domain.AlgorithmInfo
	Calculate(input domain.BirthInput) (domain.ChartResult, error)
}

// Registry holds all registered calculation algorithms.
type Registry struct {
	items map[string]Algorithm
	order []string
}

// NewRegistry creates a registry preloaded with the built-in algorithms.
func NewRegistry() *Registry {
	r := &Registry{
		items: make(map[string]Algorithm),
	}

	builtins := []Algorithm{
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "tropical_equal",
				Name:        "Тропический (Равнодомный от ASC)",
				Description: "Западный тропический зодиак (от 0° Овна), равнодомная сетка от Асцендента, классические орбисы.",
			},
			summary: "Расчёт в тропическом зодиаке с равнодомной системой и стандартными орбисами.",
			opts:    calcOptions{HouseMode: houseEqual, OrbScale: 1.0},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "tropical_placidus",
				Name:        "Тропический (Плацидус)",
				Description: "Классическая западная и русская система неравнодомного деления Плацидуса (с переходом на Порфирий выше 66°).",
			},
			summary: "Тропический зодиак с системой домов Плацидуса.",
			opts:    calcOptions{HouseMode: housePlacidus, OrbScale: 1.0},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "tropical_porphyry",
				Name:        "Тропический (Порфирий)",
				Description: "Квадрантная система домов Порфирия — популярна в русской школе для высоких широт.",
			},
			summary: "Тропический зодиак с квадрантной системой домов Порфирия.",
			opts:    calcOptions{HouseMode: housePorphyry, OrbScale: 1.0},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "tropical_koch",
				Name:        "Тропический (Кох)",
				Description: "Система домов Коха — популярная в русской и европейской школах временная система домов.",
			},
			summary: "Тропический зодиак с системой домов Коха.",
			opts:    calcOptions{HouseMode: houseKoch, OrbScale: 1.0},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "tropical_wholesign",
				Name:        "Тропический (Whole Sign / Эллинистический)",
				Description: "Тропический зодиак с цельнознаковыми домами: знак Асцендента целиком является 1-м домом.",
			},
			summary: "Эллинистическая модель: тропический зодиак и цельнознаковые дома.",
			opts:    calcOptions{HouseMode: houseWholeSign, OrbScale: 1.0},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "tropical_solar",
				Name:        "Солнечная карта (1-й дом = Солнце)",
				Description: "Асцендент совмещается с положением Солнца — удобно, когда точное время рождения неизвестно.",
			},
			summary: "Солнечная карта: дома отсчитываются от положения Солнца (Whole Sign).",
			opts:    calcOptions{HouseMode: houseWholeSign, SolarHouses: true, OrbScale: 1.0},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "tropical_tight",
				Name:        "Тропический (Строгие орбисы 50%)",
				Description: "Тропический расчёт с урезанными вдвое орбисами — показывает только самые точные и сильные аспекты.",
			},
			summary: "Тропический расчёт со строгими орбисами (50% от стандарта).",
			opts:    calcOptions{HouseMode: houseEqual, OrbScale: 0.5},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "avestan_globa",
				Name:        "Авестийская космограмма (школа П. Глобы)",
				Description: "Космограмма без домов с фиктивными точками (Лилит, Селена, Северный Узел), авестийской афетикой и творческими/кармическими аспектами (40°, 72°, 80°, 144°).",
			},
			summary: "Авестийская космограмма (П. Глоба): фиктивные точки Лилит/Селена/Раху, мажорные, творческие и кармические аспекты.",
			opts:    calcOptions{HouseMode: houseCosmogram, IncludeFictitious: true, AvestanAspects: true, OrbScale: 1.0},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "formula_dushi",
				Name:        "Формула души (цепочки диспозиторов)",
				Description: "Русская школа (А. Астрогор): космограмма с акцентом на цепочки диспозиторов и выделение планет в центре управления.",
			},
			summary: "Формула души: анализ цепочек диспозиторов и центров управления знаками.",
			opts:    calcOptions{HouseMode: houseCosmogram, OrbScale: 1.0},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "sidereal_lahiri",
				Name:        "Сидерический (Лахири / Whole Sign)",
				Description: "Ведический сидерический зодиак с айанамшей Лахири, цельнознаковыми домами и строгими орбисами.",
			},
			summary: "Сидерический расчёт (айанамша Лахири), цельнознаковые дома.",
			opts:    calcOptions{ShiftFn: astro.LahiriAyanamsha, HouseMode: houseWholeSign, IncludeVedic: true, OrbScale: 0.75},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "sidereal_raman",
				Name:        "Сидерический (Рамана / Whole Sign)",
				Description: "Сидерический зодиак с айанамшей Б. В. Рамана и цельнознаковой системой домов.",
			},
			summary: "Сидерический расчёт (айанамша Рамана), цельнознаковые дома.",
			opts:    calcOptions{ShiftFn: astro.RamanAyanamsha, HouseMode: houseWholeSign, IncludeVedic: true, OrbScale: 0.75},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "sidereal_fagan",
				Name:        "Сидерический (Фаган-Брэдли)",
				Description: "Западная сидерическая школа: айанамша Фагана-Брэдли и равнодомная сетка от Асцендента.",
			},
			summary: "Западный сидерический расчёт (айанамша Фагана-Брэдли).",
			opts:    calcOptions{ShiftFn: astro.FaganBradleyAyanamsha, HouseMode: houseEqual, IncludeVedic: true, OrbScale: 0.85},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "draconic",
				Name:        "Драконический зодиак (от Лунного Узла)",
				Description: "Все долготы отсчитываются от среднего Северного Лунного Узла (Раху = 0° Овна).",
			},
			summary: "Драконическая карта: начало отсчёта (0° Овна) совмещено с Северным Лунным Узлом.",
			opts:    calcOptions{ShiftFn: astro.MeanNorthNode, HouseMode: houseWholeSign, OrbScale: 0.85},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "heliocentric",
				Name:        "Гелиоцентрическая система (центр — Солнце)",
				Description: "Позиции планет относительно Солнца без геоцентрической ретроградности; Земля показана вместо Солнца.",
			},
			summary: "Гелиоцентрический расчёт: долготы планет вычислены относительно центра Солнца.",
			opts:    calcOptions{Heliocentric: true, HouseMode: houseEqual, OrbScale: 0.85},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "harmonic_4",
				Name:        "Гармонический (4-я гармоника — динамика)",
				Description: "Угловая 4-я гармоника (долготы ×4): выделяет точки напряжения, действий и преодоления.",
			},
			summary: "Карта 4-й гармоники (×4): фокус на квадратах, оппозициях и динамике.",
			opts:    calcOptions{Harmonic: 4, HouseMode: houseEqual, OrbScale: 0.85},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "harmonic_5",
				Name:        "Гармонический (5-я гармоника — творчество)",
				Description: "Угловая 5-я гармоника (долготы ×5) для оценки творческих резонансов и квинтильных связей.",
			},
			summary: "Карта 5-й гармоники (×5): выявление квинтильных и творческих резонансов.",
			opts:    calcOptions{Harmonic: 5, HouseMode: houseEqual, OrbScale: 0.85},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "harmonic_7",
				Name:        "Гармонический (7-я гармоника — интуиция)",
				Description: "Угловая 7-я гармоника (долготы ×7): септильные ритмы, вдохновение и нестандартное мышление.",
			},
			summary: "Карта 7-й гармоники (×7): анализ септильных и интуитивных резонансов.",
			opts:    calcOptions{Harmonic: 7, HouseMode: houseEqual, OrbScale: 0.85},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "harmonic_9",
				Name:        "Гармонический (9-я гармоника / Навамша D9)",
				Description: "Угловая 9-я гармоника (долготы ×9): аналог дробной карты Навамша для оценки глубинного потенциала.",
			},
			summary: "Карта 9-й гармоники (×9 / Навамша D9).",
			opts:    calcOptions{Harmonic: 9, HouseMode: houseWholeSign, OrbScale: 0.85},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "harmonic_12",
				Name:        "Гармонический (12-я гармоника / Двадашамша D12)",
				Description: "Угловая 12-я гармоника (долготы ×12): микроструктура знаков и наследственные паттерны.",
			},
			summary: "Карта 12-й гармоники (×12 / Двадашамша D12).",
			opts:    calcOptions{Harmonic: 12, HouseMode: houseWholeSign, OrbScale: 0.85},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "transit",
				Name:        "Транзиты (планеты на дату события)",
				Description: "Реальные положения планет на дату события и их точные аспекты к натальной карте.",
			},
			summary: "Транзитная карта на дату события",
			opts:    calcOptions{Predictive: predTransit, HouseMode: houseEqual, OrbScale: 0.45},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "direction_1deg",
				Name:        "Дирекции (символические 1° = 1 год)",
				Description: "Сдвиг всей натальной карты вперёд на 1° за каждый прожитый год до даты события + аспекты к наталу.",
			},
			summary: "Символические дирекции (1° = 1 год)",
			opts:    calcOptions{Predictive: predDirection, HouseMode: houseEqual, OrbScale: 0.25},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "progression_1d1y",
				Name:        "Вторичные прогрессии (1 день = 1 год)",
				Description: "Карта на N-е сутки после рождения (1 день = 1 год жизни) на дату события + аспекты к наталу.",
			},
			summary: "Вторичные прогрессии (1 день = 1 год)",
			opts:    calcOptions{Predictive: predProgression, HouseMode: houseEqual, OrbScale: 0.35},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "solar_return",
				Name:        "Соляр (Солнечное возвращение)",
				Description: "Карта на точный момент возвращения Солнца в натальный градус в год выбранного события.",
			},
			summary: "Соляр (карта солнечного возвращения)",
			opts:    calcOptions{Predictive: predSolarReturn, HouseMode: housePlacidus, OrbScale: 1.0},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "synastry",
				Name:        "Синастрия (совместимость двух карт)",
				Description: "Сравнение двух натальных карт: межкарточные аспекты совместимости, обе карты рядом и ведический расчёт Аштакута.",
			},
			summary: "Синастрия (совместимость двух карт)",
			opts:    calcOptions{Predictive: predSynastry, HouseMode: housePlacidus, IncludeVedic: true, OrbScale: 0.75},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "lunar_return",
				Name:        "Лунар (Лунное возвращение)",
				Description: "Карта на точный момент возвращения Луны в натальный градус в месяц выбранного события.",
			},
			summary: "Лунар (карта лунного возвращения)",
			opts:    calcOptions{Predictive: predLunarReturn, HouseMode: housePlacidus, OrbScale: 1.0},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "relocation",
				Name:        "Релокация (карта переезда)",
				Description: "Натальное время рождения пересчитывается на выбранные координаты города — показывает сдвиг домов и ASC/MC при переезде.",
			},
			summary: "Карта релокации: натальные планеты в сетке домов нового города.",
			opts:    calcOptions{HouseMode: housePlacidus, OrbScale: 1.0},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "composite",
				Name:        "Композит (средние точки пары)",
				Description: "Единая средняя карта отношений: вычисляет средние точки (midpoints) между одноимёнными планетами двух карт.",
			},
			summary: "Композитная карта (средние точки пары)",
			opts:    calcOptions{Predictive: predComposite, HouseMode: houseEqual, OrbScale: 1.0},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "davison",
				Name:        "Карта Дэвисона (отношения во времени)",
				Description: "Реальная астрологическая карта, построенная на средний момент времени между датами рождения обоих партнёров.",
			},
			summary: "Карта Дэвисона (средний момент времени пары)",
			opts:    calcOptions{Predictive: predDavison, HouseMode: housePlacidus, OrbScale: 1.0},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "tropical_asteroids",
				Name:        "Тропический + Хирон и астероиды (15 тел)",
				Description: "Тропический Плацидус с добавлением Хирона (⚷), Цереры (⚳), Паллады (⚴), Юноны (⚵) и Весты (⚶).",
			},
			summary: "Тропический зодиак (Плацидус) + Хирон и 4 главных астероида.",
			opts:    calcOptions{HouseMode: housePlacidus, IncludeAsteroids: true, OrbScale: 1.0},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "vedic_jyotish",
				Name:        "Ведический Джйотиш (Накшатры, Вимшоттари Даша, Аштакута)",
				Description: "Сидерический зодиак Лахири, Whole Sign, 27 накшатр и пады, активная Махадаша/Антардаша на дату события и совместимость Аштакута (36 баллов).",
			},
			summary: "Ведический расчёт Джйотиш: накшатры, Вимшоттари Даша и Аштакута.",
			opts:    calcOptions{ShiftFn: astro.LahiriAyanamsha, HouseMode: houseWholeSign, IncludeVedic: true, OrbScale: 0.75},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "human_design",
				Name:        "Дизайн Человека (64 ворота: Личность и Дизайн −88°)",
				Description: "Активации 64 ворот и 6 линий И-Цзин для Личности (момент рождения) и Дизайна (Солнце −88°), Профиль и Инкарнационный крест.",
			},
			summary: "Дизайн Человека: 64 ворота И-Цзин, Личность и Дизайн (−88° солнечной дуги).",
			opts:    calcOptions{HouseMode: houseEqual, IncludeHumanDesign: true, OrbScale: 1.0},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "destiny_matrix",
				Name:        "Матрица судьбы (22 Аркана + Карта здоровья + Прогноз по годам)",
				Description: "Метод Н. Ладини: октаграмма 22 Старших Арканов, Карта здоровья (7 чакр), 4 Предназначения, тройка энергий возраста на дату события и разбор в плюсе/минусе.",
			},
			summary: "Матрица судьбы (22 Аркана): чакры, предназначения, финансы/отношения и тройка энергий возраста.",
			opts:    calcOptions{HouseMode: houseEqual, IncludeDestinyMatrix: true, OrbScale: 1.0},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "destiny_matrix_compat",
				Name:        "Матрица совместимости (22 Аркана: Пара / Бизнес / Дети-родители)",
				Description: "Совмещённая Матрица судьбы двух дат рождения с разбором в трёх контекстах: отношения пары, бизнес-партнёрство и детско-родительская связь.",
			},
			summary: "Матрица совместимости (22 Аркана) по двум датам рождения.",
			opts:    calcOptions{Predictive: predSynastry, HouseMode: houseEqual, IncludeDestinyMatrix: true, MatrixCompat: true, OrbScale: 0.75},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "astrocartography",
				Name:        "Астрокартография (Города силы на карте мира)",
				Description: "Расчёт планетарных линий ASC/MC/DSC/IC по всей Земле и рейтинг лучших городов для карьеры, любви, дома и реализации.",
			},
			summary: "Астрокартография: линии планет на карте мира и Топ городов силы.",
			opts:    calcOptions{HouseMode: housePlacidus, IncludeAstrocarto: true, OrbScale: 1.0},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "bazi",
				Name:        "Ба Цзы (Китайские 4 Столпа Судьбы и 5 стихий У-Син)",
				Description: "Расчёт Небесных стволов и Земных ветвей года, месяца, дня и часа, баланс 5 стихий У-Син, Господин Дня и 10-летние такты удачи.",
			},
			summary: "Китайская астрология Ба Цзы: 4 Столпа Судьбы, У-Син и такты удачи.",
			opts:    calcOptions{HouseMode: houseEqual, IncludeBaZi: true, OrbScale: 1.0},
		},
		&configurableAlgorithm{
			info: domain.AlgorithmInfo{
				ID:          "pythagoras",
				Name:        "Квадрат Пифагора (Психоматрица + График Судьбы и Воли)",
				Description: "Классическая психоматрица 3×3 по дате рождения, 8 линий характера, кривая Судьбы и Воли по 12-летним циклам и число имени.",
			},
			summary: "Квадрат Пифагора: психоматрица 3×3, график Судьбы и Воли, число имени.",
			opts:    calcOptions{HouseMode: houseEqual, IncludePythagoras: true, OrbScale: 1.0},
		},
	}

	for _, alg := range builtins {
		r.Register(alg)
	}
	return r
}

// Register adds an algorithm to the registry.
func (r *Registry) Register(alg Algorithm) {
	info := alg.Info()
	if _, exists := r.items[info.ID]; !exists {
		r.order = append(r.order, info.ID)
	}
	r.items[info.ID] = alg
}

// Get returns an algorithm by ID.
func (r *Registry) Get(id string) (Algorithm, bool) {
	alg, ok := r.items[id]
	return alg, ok
}

// List returns metadata for all registered algorithms in registration order.
func (r *Registry) List() []domain.AlgorithmInfo {
	out := make([]domain.AlgorithmInfo, 0, len(r.order))
	for _, id := range r.order {
		out = append(out, r.items[id].Info())
	}
	return out
}

type houseMode int

const (
	houseEqual houseMode = iota
	houseWholeSign
	housePorphyry
	housePlacidus
	houseKoch
	houseCosmogram
)

type predictiveMode int

const (
	predNone predictiveMode = iota
	predTransit
	predDirection
	predProgression
	predSolarReturn
	predLunarReturn
	predSynastry
	predComposite
	predDavison
)

type aspectSpec struct {
	Name     string
	Symbol   string
	Group    string
	Angle    float64
	MaxOrb   float64
	Harmonic bool
}

var majorAspects = []aspectSpec{
	{Name: "Соединение", Symbol: "☌", Group: "Мажорный", Angle: 0, MaxOrb: 7, Harmonic: true},
	{Name: "Секстиль", Symbol: "⚹", Group: "Мажорный", Angle: 60, MaxOrb: 5, Harmonic: true},
	{Name: "Квадрат", Symbol: "□", Group: "Мажорный", Angle: 90, MaxOrb: 6, Harmonic: false},
	{Name: "Тригон", Symbol: "△", Group: "Мажорный", Angle: 120, MaxOrb: 6, Harmonic: true},
	{Name: "Оппозиция", Symbol: "☍", Group: "Мажорный", Angle: 180, MaxOrb: 7, Harmonic: false},
}

var avestanExtraAspects = []aspectSpec{
	{Name: "Нонагон", Symbol: "N", Group: "Кармический", Angle: 40, MaxOrb: 2.0, Harmonic: false},
	{Name: "Квинтиль", Symbol: "Q", Group: "Творческий", Angle: 72, MaxOrb: 2.0, Harmonic: true},
	{Name: "Бинонагон", Symbol: "2N", Group: "Кармический", Angle: 80, MaxOrb: 2.0, Harmonic: false},
	{Name: "Биквинтиль", Symbol: "bQ", Group: "Творческий", Angle: 144, MaxOrb: 2.0, Harmonic: true},
}

type calcOptions struct {
	ShiftFn              func(jd float64) float64
	Heliocentric         bool
	SolarHouses          bool
	HouseMode            houseMode
	Predictive           predictiveMode
	Harmonic             float64
	OrbScale             float64
	IncludeFictitious    bool
	IncludeAsteroids     bool
	IncludeVedic         bool
	IncludeHumanDesign   bool
	IncludeDestinyMatrix bool
	MatrixCompat         bool
	IncludeAstrocarto    bool
	IncludeBaZi          bool
	IncludePythagoras    bool
	AvestanAspects       bool
}

type configurableAlgorithm struct {
	info    domain.AlgorithmInfo
	summary string
	opts    calcOptions
}

func (a *configurableAlgorithm) Info() domain.AlgorithmInfo {
	return a.info
}

func (a *configurableAlgorithm) Calculate(input domain.BirthInput) (domain.ChartResult, error) {
	return buildChart(input, a.info, a.summary, a.opts)
}

func buildChart(input domain.BirthInput, info domain.AlgorithmInfo, summary string, opts calcOptions) (domain.ChartResult, error) {
	if input.Date.IsZero() {
		return domain.ChartResult{}, fmt.Errorf("birth date is required")
	}

	natalJD := astro.JulianDay(input.Date)
	eventTime := time.Now().UTC()
	if input.EventDate != nil && !input.EventDate.IsZero() {
		eventTime = input.EventDate.UTC()
	}

	calcTime := input.Date.UTC()
	var dirShiftDeg float64
	var crossGroup string

	switch opts.Predictive {
	case predTransit:
		calcTime = eventTime
		crossGroup = "Транзит → Натал"
		summary = fmt.Sprintf("Транзиты на %s к наталу от %s.", eventTime.Format("2006-01-02"), input.Date.Format("2006-01-02"))
	case predDirection:
		years := eventTime.Sub(input.Date.UTC()).Hours() / (24.0 * 365.2422)
		dirShiftDeg = years
		crossGroup = "Дирекция → Натал"
		summary = fmt.Sprintf("Дирекции 1°=1 год на %s (возраст %.2f лет, сдвиг %.2f°).", eventTime.Format("2006-01-02"), years, dirShiftDeg)
	case predProgression:
		years := eventTime.Sub(input.Date.UTC()).Hours() / (24.0 * 365.2422)
		calcTime = input.Date.UTC().Add(time.Duration(years * 24.0 * float64(time.Hour)))
		crossGroup = "Прогрессия → Натал"
		summary = fmt.Sprintf("Вторичные прогрессии на %s (возраст %.2f лет, эфемериды %s).", eventTime.Format("2006-01-02"), years, calcTime.Format("2006-01-02 15:04 UTC"))
	case predSolarReturn:
		natalSunLon := astro.ComputeTropicalLongitudes(natalJD)["sun"]
		approx := time.Date(eventTime.Year(), input.Date.UTC().Month(), input.Date.UTC().Day(), input.Date.UTC().Hour(), input.Date.UTC().Minute(), 0, 0, time.UTC)
		calcTime = astro.FindSolarReturn(natalSunLon, approx)
		summary = fmt.Sprintf("Соляр %d года: точное возвращение Солнца %s.", eventTime.Year(), calcTime.Format("2006-01-02 15:04 UTC"))
	case predLunarReturn:
		natalMoonLon := astro.ComputeTropicalLongitudes(natalJD)["moon"]
		approx := time.Date(eventTime.Year(), eventTime.Month(), 15, 12, 0, 0, 0, time.UTC)
		calcTime = astro.FindLunarReturn(natalMoonLon, approx)
		summary = fmt.Sprintf("Лунар (%s): точное возвращение Луны %s.", eventTime.Format("2006-01"), calcTime.Format("2006-01-02 15:04 UTC"))
	case predSynastry:
		partnerTime := eventTime
		if input.PartnerDate != nil && !input.PartnerDate.IsZero() {
			partnerTime = input.PartnerDate.UTC()
		}
		calcTime = partnerTime
		crossGroup = "Синастрия"
		summary = fmt.Sprintf("Синастрия: %s и %s.", input.Date.Format("2006-01-02"), partnerTime.Format("2006-01-02"))
	case predComposite:
		partnerTime := eventTime
		if input.PartnerDate != nil && !input.PartnerDate.IsZero() {
			partnerTime = input.PartnerDate.UTC()
		}
		calcTime = partnerTime
		summary = fmt.Sprintf("Композитная карта (средние точки): %s и %s.", input.Date.Format("2006-01-02"), partnerTime.Format("2006-01-02"))
	case predDavison:
		partnerTime := eventTime
		if input.PartnerDate != nil && !input.PartnerDate.IsZero() {
			partnerTime = input.PartnerDate.UTC()
		}
		calcTime = input.Date.UTC().Add(partnerTime.Sub(input.Date.UTC()) / 2)
		summary = fmt.Sprintf("Карта Дэвисона (среднее время %s): %s и %s.", calcTime.Format("2006-01-02 15:04 UTC"), input.Date.Format("2006-01-02"), partnerTime.Format("2006-01-02"))
	}

	jd := astro.JulianDay(calcTime)

	var rawLons map[string]float64
	var rawDecls map[string]float64
	var rawBefore, rawAfter map[string]float64
	if opts.Heliocentric {
		rawLons = astro.ComputeHeliocentricLongitudes(jd)
	} else if opts.Predictive == predComposite {
		c1 := astro.ComputeGeocentricCoords(natalJD, opts.IncludeAsteroids)
		c2 := astro.ComputeGeocentricCoords(jd, opts.IncludeAsteroids)
		rawLons = make(map[string]float64, len(c1))
		rawDecls = make(map[string]float64, len(c1))
		for k, v1 := range c1 {
			v2 := c2[k]
			rawLons[k] = midpointLon(v1.Longitude, v2.Longitude)
			rawDecls[k] = (v1.Declination + v2.Declination) / 2.0
		}
	} else {
		coords := astro.ComputeGeocentricCoords(jd, opts.IncludeAsteroids)
		coordsBefore := astro.ComputeGeocentricCoords(jd-0.25, opts.IncludeAsteroids)
		coordsAfter := astro.ComputeGeocentricCoords(jd+0.25, opts.IncludeAsteroids)
		rawLons = make(map[string]float64, len(coords))
		rawDecls = make(map[string]float64, len(coords))
		rawBefore = make(map[string]float64, len(coords))
		rawAfter = make(map[string]float64, len(coords))
		for k, c := range coords {
			rawLons[k] = c.Longitude
			rawDecls[k] = c.Declination
			rawBefore[k] = coordsBefore[k].Longitude
			rawAfter[k] = coordsAfter[k].Longitude
		}
	}

	var shiftDeg float64
	if opts.ShiftFn != nil {
		shiftDeg = opts.ShiftFn(jd)
		summary = fmt.Sprintf("%s (смещение %.2f°).", summary, shiftDeg)
	}

	transform := func(deg float64) float64 {
		d := astro.NormalizeDeg(deg - shiftDeg + dirShiftDeg)
		if opts.Harmonic > 1 {
			d = astro.NormalizeDeg(d * opts.Harmonic)
		}
		return d
	}

	var asc float64
	if opts.SolarHouses {
		asc = transform(rawLons["sun"])
	} else {
		asc = transform(astro.Ascendant(jd, input.Latitude, input.Longitude))
	}
	ascSign := int(asc / 30.0)

	var cusps [12]float64
	var houseCusps []float64
	if !input.TimeUnknown && opts.HouseMode != houseCosmogram {
		switch opts.HouseMode {
		case housePorphyry:
			mc := transform(astro.MC(jd, input.Longitude))
			cusps = astro.PorphyryCusps(asc, mc)
		case housePlacidus:
			cusps = astro.PlacidusCusps(jd, input.Latitude, input.Longitude)
			for i := range cusps {
				cusps[i] = transform(cusps[i])
			}
		case houseKoch:
			cusps = astro.KochCusps(jd, input.Latitude, input.Longitude)
			for i := range cusps {
				cusps[i] = transform(cusps[i])
			}
		case houseWholeSign:
			base := float64(ascSign * 30)
			for i := 0; i < 12; i++ {
				cusps[i] = astro.NormalizeDeg(base + float64(i*30))
			}
		default: // houseEqual
			for i := 0; i < 12; i++ {
				cusps[i] = astro.NormalizeDeg(asc + float64(i*30))
			}
		}
		houseCusps = make([]float64, 12)
		for i := 0; i < 12; i++ {
			houseCusps[i] = math.Round(cusps[i]*100) / 100
		}
	} else if input.TimeUnknown {
		summary += " Время рождения неизвестно — дома и ASC условны."
	}

	bodyList := make([]astro.BodySpec, len(astro.Bodies))
	copy(bodyList, astro.Bodies)
	if opts.IncludeFictitious {
		rawLons["lilith"] = astro.MeanLilith(jd)
		rawLons["selena"] = astro.Selena(jd)
		rawLons["north_node"] = astro.MeanNorthNode(jd)
		if rawDecls != nil {
			rawDecls["lilith"] = astro.EclipticToDeclination(jd, rawLons["lilith"], 0)
			rawDecls["selena"] = astro.EclipticToDeclination(jd, rawLons["selena"], 0)
			rawDecls["north_node"] = astro.EclipticToDeclination(jd, rawLons["north_node"], 0)
		}
		bodyList = append(bodyList,
			astro.BodySpec{ID: "lilith", Name: "Лилит", Symbol: "⚸"},
			astro.BodySpec{ID: "selena", Name: "Селена", Symbol: "⚪"},
			astro.BodySpec{ID: "north_node", Name: "Сев. Узел", Symbol: "☊"},
		)
	}
	if opts.IncludeAsteroids {
		bodyList = append(bodyList, astro.AsteroidBodies...)
	}

	lahiri := astro.LahiriAyanamsha(jd)
	positions := make([]domain.PlanetPosition, 0, len(bodyList))
	for _, body := range bodyList {
		name := body.Name
		symbol := body.Symbol
		if opts.Heliocentric && body.ID == "sun" {
			name = "Земля"
			symbol = "⊕"
		}

		lon := transform(rawLons[body.ID])
		signIdx := int(lon/30.0) % 12
		sign := astro.Signs[signIdx]
		degInSign := math.Mod(lon, 30.0)
		decan := int(degInSign/10.0) + 1
		if decan > 3 {
			decan = 3
		}

		var house int
		if input.TimeUnknown && !opts.SolarHouses {
			house = 0
		} else {
			switch opts.HouseMode {
			case houseCosmogram:
				house = signIdx + 1
			case houseWholeSign:
				house = ((signIdx - ascSign + 12) % 12) + 1
			case housePorphyry, housePlacidus, houseKoch:
				house = astro.HouseForCusps(lon, cusps)
			default:
				house = (int(astro.NormalizeDeg(lon-asc)/30.0) % 12) + 1
			}
		}

		dignity, score := computeDignity(body.ID, signIdx)

		retro := false
		stationary := false
		speedDeg := 0.0
		if rawBefore != nil && rawAfter != nil && body.ID != "sun" && body.ID != "moon" && body.ID != "lilith" && body.ID != "selena" && body.ID != "north_node" {
			diff := rawAfter[body.ID] - rawBefore[body.ID]
			for diff > 180 {
				diff -= 360
			}
			for diff < -180 {
				diff += 360
			}
			speedDeg = math.Round((diff/0.5)*1000) / 1000
			if diff < 0 {
				retro = true
			}
			stationary = isStationarySpeed(body.ID, speedDeg)
		}

		var decl float64
		var oob bool
		if rawDecls != nil {
			decl = math.Round(rawDecls[body.ID]*100) / 100
			if !isFictitiousBody(body.ID) {
				oob = math.Abs(rawDecls[body.ID]) > 23.4393
			}
		}

		sidLon := astro.NormalizeDeg(rawLons[body.ID] - lahiri)
		nakName, pada, _, _ := NakshatraAt(sidLon)

		positions = append(positions, domain.PlanetPosition{
			ID:           body.ID,
			Name:         name,
			Symbol:       symbol,
			Longitude:    math.Round(lon*100) / 100,
			Declination:  decl,
			OutOfBounds:  oob,
			Stationary:   stationary,
			SpeedDeg:     speedDeg,
			SignIndex:    signIdx,
			SignName:     sign.Name,
			SignSymbol:   sign.Symbol,
			DegreeInSign: math.Round(degInSign*100) / 100,
			Decan:        decan,
			Element:      sign.Element,
			Modality:     sign.Modality,
			House:        house,
			Dignity:      dignity,
			AfetikaScore: score,
			Retrograde:   retro,
			Nakshatra:    nakName,
			Pada:         pada,
		})
	}

	aspectTable := majorAspects
	if opts.AvestanAspects {
		aspectTable = append(append([]aspectSpec{}, majorAspects...), avestanExtraAspects...)
	}

	var aspects []domain.Aspect
	var natalPositions []domain.PlanetPosition
	var natalAspects []domain.Aspect
	if opts.Predictive != predNone {
		natalLons := astro.ComputeTropicalLongitudes(natalJD)
		natalAsc := astro.Ascendant(natalJD, input.Latitude, input.Longitude)
		natalAscSign := int(natalAsc / 30.0)
		natalPositions = make([]domain.PlanetPosition, 0, len(astro.Bodies))
		for _, body := range astro.Bodies {
			lon := natalLons[body.ID]
			signIdx := int(lon/30.0) % 12
			sign := astro.Signs[signIdx]
			house := ((signIdx - natalAscSign + 12) % 12) + 1
			dignity, score := computeDignity(body.ID, signIdx)
			natalPositions = append(natalPositions, domain.PlanetPosition{
				ID:           body.ID,
				Name:         body.Name,
				Symbol:       body.Symbol,
				Longitude:    math.Round(lon*100) / 100,
				SignIndex:    signIdx,
				SignName:     sign.Name,
				SignSymbol:   sign.Symbol,
				DegreeInSign: math.Round(math.Mod(lon, 30.0)*100) / 100,
				Element:      sign.Element,
				Modality:     sign.Modality,
				House:        house,
				Dignity:      dignity,
				AfetikaScore: score,
			})
		}
		natalAspects = computeAspects(natalPositions, majorAspects, 1.0)
	}

	if crossGroup != "" {
		aspects = computeCrossAspects(positions, natalPositions, aspectTable, crossGroup, opts.OrbScale)
	} else {
		aspects = computeAspects(positions, aspectTable, opts.OrbScale)
	}
	elements, modalities := computeBalances(positions)
	dispositors := computeDispositors(positions)
	patterns := DetectAspectPatterns(positions)
	stars := FindStarConjunctions(jd, positions, 1.5)
	hemispheres := ComputeHemispheres(positions)
	traditional := ComputeTraditionalInfo(positions, asc, input.Date.UTC(), eventTime, input.TimeUnknown)
	shape := ComputeChartShape(positions)
	domPlanets, domSigns := ComputeDominants(positions, asc, input.TimeUnknown)
	var declAspects []domain.DeclinationAspect
	if !opts.Heliocentric && opts.Harmonic <= 1 {
		declAspects = ComputeDeclinationAspects(positions, 1.0)
	}
	mutualReceptions := ComputeMutualReceptions(positions)
	var vedic *domain.VedicInfo
	if opts.IncludeVedic {
		vedic = ComputeVedicInfo(input.Date.UTC(), eventTime, input.PartnerDate)
	}
	var hd *domain.HumanDesignInfo
	if opts.IncludeHumanDesign {
		hd = ComputeHumanDesign(input.Date.UTC())
	}
	var matrix *domain.DestinyMatrixInfo
	if opts.IncludeDestinyMatrix {
		if opts.MatrixCompat {
			partnerTime := eventTime
			localPartner := ""
			if input.PartnerDate != nil && !input.PartnerDate.IsZero() {
				partnerTime = input.PartnerDate.UTC()
				localPartner = input.LocalPartnerDate
			}
			matrix = ComputeDestinyMatrixCompat(input.Date.UTC(), input.LocalDate, partnerTime, localPartner, eventTime)
		} else {
			matrix = ComputeDestinyMatrix(input.Date.UTC(), input.LocalDate, eventTime)
		}
	}
	var astrocarto *domain.AstrocartoInfo
	if opts.IncludeAstrocarto {
		astrocarto = ComputeAstrocartography(input.Date.UTC())
	}
	var bazi *domain.BaZiInfo
	if opts.IncludeBaZi {
		bazi = ComputeBaZi(input.Date.UTC(), input.LocalDate, input.TimeUnknown)
	}
	var pythagoras *domain.PythagorasInfo
	if opts.IncludePythagoras {
		pythagoras = ComputePythagoras(input.Date.UTC(), input.LocalDate, input.PersonName)
	}

	return domain.ChartResult{
		Input:              input,
		AlgorithmID:        info.ID,
		AlgorithmName:      info.Name,
		Summary:            summary,
		Ascendant:          math.Round(asc*100) / 100,
		TimeUnknown:        input.TimeUnknown,
		HouseCusps:         houseCusps,
		Positions:          positions,
		Aspects:            aspects,
		NatalPositions:     natalPositions,
		NatalAspects:       natalAspects,
		Elements:           elements,
		Modalities:         modalities,
		Dispositors:        dispositors,
		Patterns:           patterns,
		Stars:              stars,
		Hemispheres:        hemispheres,
		Traditional:        traditional,
		Shape:              shape,
		DominantPlanets:    domPlanets,
		DominantSigns:      domSigns,
		DeclinationAspects: declAspects,
		MutualReceptions:   mutualReceptions,
		Vedic:              vedic,
		HumanDesign:        hd,
		DestinyMatrix:      matrix,
		Astrocarto:         astrocarto,
		BaZi:               bazi,
		Pythagoras:         pythagoras,
	}, nil
}

func midpointLon(a, b float64) float64 {
	diff := b - a
	for diff > 180 {
		diff -= 360
	}
	for diff < -180 {
		diff += 360
	}
	return astro.NormalizeDeg(a + diff/2.0)
}

// signRulerID maps sign index (0=Aries..11=Pisces) to its modern/Russian-school planetary ruler ID.
var signRulerID = [12]string{
	"mars",    // Овен
	"venus",   // Телец
	"mercury", // Близнецы
	"moon",    // Рак
	"sun",     // Лев
	"mercury", // Дева
	"venus",   // Весы
	"pluto",   // Скорпион
	"jupiter", // Стрелец
	"saturn",  // Козерог
	"uranus",  // Водолей
	"neptune", // Рыбы
}

var exaltationSign = map[string]int{
	"sun":     0,  // Овен
	"moon":    1,  // Телец
	"jupiter": 3,  // Рак
	"mercury": 5,  // Дева
	"saturn":  6,  // Весы
	"uranus":  7,  // Скорпион
	"mars":    9,  // Козерог
	"neptune": 10, // Водолей
	"venus":   11, // Рыбы
	"pluto":   4,  // Лев (в русской школе)
}

func isStationarySpeed(bodyID string, dailySpeed float64) bool {
	abs := math.Abs(dailySpeed)
	switch bodyID {
	case "mercury", "venus":
		return abs < 0.08
	case "mars":
		return abs < 0.05
	case "jupiter", "saturn", "uranus", "neptune", "pluto", "chiron", "ceres", "pallas", "juno", "vesta":
		return abs < 0.02
	default:
		return false
	}
}

func computeDignity(bodyID string, signIdx int) (string, int) {
	if isFictitiousBody(bodyID) {
		return "Фиктивная", 0
	}
	if bodyID == "chiron" || bodyID == "ceres" || bodyID == "pallas" || bodyID == "juno" || bodyID == "vesta" {
		return "Астероид", 0
	}
	if signRulerID[signIdx] == bodyID {
		return "Обитель", 5
	}
	if signRulerID[(signIdx+6)%12] == bodyID {
		return "Изгнание", -5
	}
	if exSign, ok := exaltationSign[bodyID]; ok {
		if exSign == signIdx {
			return "Экзальтация", 4
		}
		if (exSign+6)%12 == signIdx {
			return "Падение", -4
		}
	}
	return "Перегрин", 0
}

func computeDispositors(positions []domain.PlanetPosition) []domain.DispositorLink {
	byID := make(map[string]domain.PlanetPosition, len(positions))
	rulerOf := make(map[string]string, 10)
	for _, p := range positions {
		byID[p.ID] = p
		if !isExtraBody(p.ID) {
			rulerOf[p.ID] = signRulerID[p.SignIndex]
		}
	}

	// Detect nodes that belong to any cycle (Formula Dushi center)
	inCenter := make(map[string]bool)
	for startID := range rulerOf {
		visited := make(map[string]int)
		cur := startID
		step := 1
		for cur != "" {
			if visited[cur] > 0 {
				// Found a cycle; mark all nodes in this cycle
				if cur == startID {
					inCenter[startID] = true
				}
				break
			}
			visited[cur] = step
			step++
			cur = rulerOf[cur]
		}
	}

	links := make([]domain.DispositorLink, 0, len(rulerOf))
	for _, p := range positions {
		rID, ok := rulerOf[p.ID]
		if !ok {
			continue
		}
		ruler := byID[rID]
		links = append(links, domain.DispositorLink{
			Body:        p.Name,
			Symbol:      p.Symbol,
			SignName:    p.SignName,
			Ruler:       ruler.Name,
			RulerSymbol: ruler.Symbol,
			InCenter:    inCenter[p.ID],
		})
	}
	return links
}

func computeCrossAspects(eventPos, natalPos []domain.PlanetPosition, specs []aspectSpec, groupLabel string, orbScale float64) []domain.Aspect {
	if orbScale <= 0 {
		orbScale = 1.0
	}
	var aspects []domain.Aspect
	for _, ep := range eventPos {
		for _, np := range natalPos {
			diff := math.Abs(ep.Longitude - np.Longitude)
			if diff > 180 {
				diff = 360 - diff
			}
			for _, spec := range specs {
				maxOrb := spec.MaxOrb * orbScale
				orb := math.Abs(diff - spec.Angle)
				if orb <= maxOrb {
					exactness := (1.0 - orb/maxOrb) * 100.0
					aspects = append(aspects, domain.Aspect{
						BodyA:     ep.Name,
						BodyB:     np.Name,
						Name:      spec.Name,
						Symbol:    spec.Symbol,
						Group:     groupLabel,
						Angle:     spec.Angle,
						Orb:       math.Round(orb*100) / 100,
						Exactness: math.Round(exactness*10) / 10,
						Harmonic:  spec.Harmonic,
					})
					break
				}
			}
		}
	}
	sort.Slice(aspects, func(i, j int) bool {
		return aspects[i].Orb < aspects[j].Orb
	})
	return aspects
}

func computeAspects(positions []domain.PlanetPosition, specs []aspectSpec, orbScale float64) []domain.Aspect {
	if orbScale <= 0 {
		orbScale = 1.0
	}
	var aspects []domain.Aspect
	for i := 0; i < len(positions); i++ {
		for j := i + 1; j < len(positions); j++ {
			diff := math.Abs(positions[i].Longitude - positions[j].Longitude)
			if diff > 180 {
				diff = 360 - diff
			}
			for _, spec := range specs {
				maxOrb := spec.MaxOrb * orbScale
				orb := math.Abs(diff - spec.Angle)
				if orb <= maxOrb {
					exactness := (1.0 - orb/maxOrb) * 100.0
					aspects = append(aspects, domain.Aspect{
						BodyA:     positions[i].Name,
						BodyB:     positions[j].Name,
						Name:      spec.Name,
						Symbol:    spec.Symbol,
						Group:     spec.Group,
						Angle:     spec.Angle,
						Orb:       math.Round(orb*100) / 100,
						Exactness: math.Round(exactness*10) / 10,
						Harmonic:  spec.Harmonic,
					})
					break
				}
			}
		}
	}
	sort.Slice(aspects, func(i, j int) bool {
		return aspects[i].Orb < aspects[j].Orb
	})
	return aspects
}

func computeBalances(positions []domain.PlanetPosition) ([]domain.BalanceEntry, []domain.BalanceEntry) {
	total := float64(len(positions))
	elemOrder := []domain.Element{domain.ElementFire, domain.ElementEarth, domain.ElementAir, domain.ElementWater}
	modOrder := []domain.Modality{domain.ModalityCardinal, domain.ModalityFixed, domain.ModalityMutable}

	elemCounts := make(map[domain.Element]int, 4)
	modCounts := make(map[domain.Modality]int, 3)
	for _, p := range positions {
		elemCounts[p.Element]++
		modCounts[p.Modality]++
	}

	elements := make([]domain.BalanceEntry, 0, len(elemOrder))
	for _, el := range elemOrder {
		c := elemCounts[el]
		elements = append(elements, domain.BalanceEntry{
			Label:   string(el),
			Count:   c,
			Percent: math.Round((float64(c)/total)*1000) / 10,
		})
	}

	modalities := make([]domain.BalanceEntry, 0, len(modOrder))
	for _, mod := range modOrder {
		c := modCounts[mod]
		modalities = append(modalities, domain.BalanceEntry{
			Label:   string(mod),
			Count:   c,
			Percent: math.Round((float64(c)/total)*1000) / 10,
		})
	}
	return elements, modalities
}
