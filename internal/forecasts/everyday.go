package forecasts

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"astro-service/internal/ai"
	"astro-service/internal/algorithms"
	"astro-service/internal/astro"
	"astro-service/internal/divination"
)

// DreamSymbol describes a deterministic dream archetype match.
type DreamSymbol struct {
	Key       string `json:"key"`
	Title     string `json:"title"`
	Icon      string `json:"icon"`
	Archetype string `json:"archetype"`
	Meaning   string `json:"meaning"`
	Advice    string `json:"advice"`
}

// DreamRequest specifies inputs for dream interpretation.
type DreamRequest struct {
	Text  string    `json:"text"`
	Mood  string    `json:"mood,omitempty"`
	Date  time.Time `json:"date,omitempty"`
	UseAI *bool     `json:"use_ai,omitempty"`
}

// DreamResult holds deterministic symbol analysis and optional AI synthesis.
type DreamResult struct {
	Text                 string        `json:"text"`
	Mood                 string        `json:"mood,omitempty"`
	Date                 string        `json:"date"`
	MoonContext          string        `json:"moon_context"`
	MatchedSymbols       []DreamSymbol `json:"matched_symbols"`
	DominantArchetype    string        `json:"dominant_archetype"`
	DeterministicSummary string        `json:"deterministic_summary"`
	AISynthesis          string        `json:"ai_synthesis,omitempty"`
	AIUsed               bool          `json:"ai_used"`
	AIError              string        `json:"ai_error,omitempty"`
}

type dreamDictEntry struct {
	symbol   DreamSymbol
	keywords []string
}

var dreamDictionary = []dreamDictEntry{
	{
		symbol: DreamSymbol{
			Key: "water", Title: "Вода, море или река", Icon: "🌊",
			Archetype: "Стихия Воды — Бессознательное и эмоции",
			Meaning:   "Вода отражает глубину чувств и текущее эмоциональное состояние: спокойная вода говорит о гармонии, бурная — о внутреннем волнении и переменах.",
			Advice:    "Прислушайтесь к своим переживаниям и не подавляйте эмоции.",
		},
		keywords: []string{"вод", "море", "океан", "река", "рек", "озер", "волн", "плыв", "плава", "тону", "руче"},
	},
	{
		symbol: DreamSymbol{
			Key: "fire", Title: "Огонь, пламя или свеча", Icon: "🔥",
			Archetype: "Стихия Огня — Воля и трансформация",
			Meaning:   "Огонь символизирует страсть, внутреннюю энергию, очищение или выгорание, требующее бережного обращения с ресурсами.",
			Advice:    "Направьте импульс в созидательное действие и берегите силы.",
		},
		keywords: []string{"огон", "огн", "плам", "пожар", "горел", "горит", "свеч", "костер", "костр", "искр"},
	},
	{
		symbol: DreamSymbol{
			Key: "flight", Title: "Полёт и высота", Icon: "🕊️",
			Archetype: "Стихия Воздуха — Свобода и перспектива",
			Meaning:   "Полёт во сне указывает на стремление выйти за привычные рамки, обрести лёгкость и увидеть ситуацию сверху.",
			Advice:    "Доверьтесь вдохновению и не бойтесь нестандартных решений.",
		},
		keywords: []string{"полет", "полёт", "лечу", "летел", "лета", "парил", "крыл", "небо", "небе"},
	},
	{
		symbol: DreamSymbol{
			Key: "fall", Title: "Падение или потеря опоры", Icon: "🌀",
			Archetype: "Тень и проверка устойчивости",
			Meaning:   "Падение сигнализирует о страхе потерять контроль, переутомлении или необходимости отпустить то, за что вы слишком крепко держитесь.",
			Advice:    "Снизьте темп и проверьте, где вам нужна реальная поддержка.",
		},
		keywords: []string{"пада", "паден", "упал", "провал", "обрыв", "пропаст"},
	},
	{
		symbol: DreamSymbol{
			Key: "house", Title: "Дом, комнаты и убежище", Icon: "🏠",
			Archetype: "Архетип Самости — Внутренний мир",
			Meaning:   "Дом во сне олицетворяет вашу психику и личные границы. Новые или незнакомые комнаты говорят о скрытых талантах и новых этапах.",
			Advice:    "Обратите внимание на порядок в делах и ощущение безопасности дома.",
		},
		keywords: []string{"дом", "квартир", "комнат", "крыш", "подвал", "чердак", "лестниц", "окн"},
	},
	{
		symbol: DreamSymbol{
			Key: "road", Title: "Дорога, путь и путешествие", Icon: "🛤️",
			Archetype: "Архетип Пути — Выбор направления",
			Meaning:   "Дорога отражает жизненный курс, планы и готовность двигаться вперёд. Развилка указывает на предстоящее решение.",
			Advice:    "Уточните цель ближайшего месяца и не торопитесь на развилках.",
		},
		keywords: []string{"дорог", "пут", "троп", "шоссе", "мост", "перекрест", "поезд", "машин", "вокзал", "билет"},
	},
	{
		symbol: DreamSymbol{
			Key: "forest", Title: "Лес и деревья", Icon: "🌲",
			Archetype: "Природный лабиринт и рост",
			Meaning:   "Лес символизирует неизвестность, поиск себя и контакт с интуицией; крепкое дерево — жизненную силу, здоровье и корни.",
			Advice:    "Ищите ориентиры внутри себя и уделите время восстановлению на природе.",
		},
		keywords: []string{"лес", "дерев", "рощ", "чащ", "ветк", "корн", "парк", "сад"},
	},
	{
		symbol: DreamSymbol{
			Key: "snake", Title: "Змея", Icon: "🐍",
			Archetype: "Мудрость и скрытая трансформация",
			Meaning:   "Змея соединяет в себе интуитивную мудрость, исцеление и скрытое напряжение или необходимость сменить старую «кожу».",
			Advice:    "Будьте наблюдательны к скрытым мотивам и смело обновляйте привычки.",
		},
		keywords: []string{"зме", "уж", "гадюк", "кобр"},
	},
	{
		symbol: DreamSymbol{
			Key: "cat", Title: "Кошка", Icon: "🐈",
			Archetype: "Интуиция и независимость",
			Meaning:   "Кошка символизирует тонкое чутьё, независимость, мягкую магию быта или потребность в личном пространстве.",
			Advice:    "Доверьтесь первому внутреннему впечатлению.",
		},
		keywords: []string{"кош", "кот", "котён", "котен"},
	},
	{
		symbol: DreamSymbol{
			Key: "dog", Title: "Собака", Icon: "🐕",
			Archetype: "Верность и защита",
			Meaning:   "Собака во сне отражает дружбу, преданность, поддержку союзников или инстинкт защиты своих границ.",
			Advice:    "Опирайтесь на проверенных людей и цените искреннюю поддержку.",
		},
		keywords: []string{"собак", "пёс", "пес", "щен"},
	},
	{
		symbol: DreamSymbol{
			Key: "bird", Title: "Птица или перо", Icon: "🪶",
			Archetype: "Вестник перемен",
			Meaning:   "Птицы приносят новости, идеи и предчувствие скорого обновления или важного сообщения.",
			Advice:    "Будьте открыты неожиданным вестям и новым знакомствам.",
		},
		keywords: []string{"птиц", "ворон", "голуб", "орёл", "орел", "сов", "перо", "перья", "лебед"},
	},
	{
		symbol: DreamSymbol{
			Key: "fish", Title: "Рыба", Icon: "🐟",
			Archetype: "Плодородие и тихий дар",
			Meaning:   "Рыба из глубин приносит скрытую удачу, плодотворную идею, прибыль или интуитивное озарение.",
			Advice:    "Фиксируйте приходящие идеи — среди них есть ценная находка.",
		},
		keywords: []string{"рыб", "аквариум", "улов"},
	},
	{
		symbol: DreamSymbol{
			Key: "mirror", Title: "Зеркало и отражение", Icon: "🪞",
			Archetype: "Самопознание и Персона",
			Meaning:   "Зеркало приглашает честно посмотреть на себя, свои роли и то, как вы предъявляете себя миру.",
			Advice:    "Оцените ситуацию объективно, без самокритики и иллюзий.",
		},
		keywords: []string{"зеркал", "отражен"},
	},
	{
		symbol: DreamSymbol{
			Key: "door", Title: "Дверь, замок или ключ", Icon: "🗝️",
			Archetype: "Порог и новые возможности",
			Meaning:   "Дверь и ключ символизируют переход к новому этапу, поиск ответа или доступ к закрытой ранее теме.",
			Advice:    "Не бойтесь постучаться в новую дверь или пересмотреть подход к задаче.",
		},
		keywords: []string{"двер", "ключ", "замок", "замк", "ворота", "порог"},
	},
	{
		symbol: DreamSymbol{
			Key: "money", Title: "Деньги, монеты или золото", Icon: "🪙",
			Archetype: "Ценность и энергообмен",
			Meaning:   "Образ богатства связан не только с финансами, но и с самооценкой, признанием и обменом энергией.",
			Advice:    "Проверьте баланс между тем, сколько вы отдаёте и сколько получаете.",
		},
		keywords: []string{"деньг", "денег", "монет", "золот", "кошел", "клад", "богат"},
	},
	{
		symbol: DreamSymbol{
			Key: "rain", Title: "Дождь, гроза или снег", Icon: "🌧️",
			Archetype: "Обновление и разрядка",
			Meaning:   "Осадки символизируют эмоциональную разрядку, очищение пространства (дождь/гроза) или паузу и охлаждение чувств (снег/лёд).",
			Advice:    "Позвольте себе перезагрузку и не форсируйте события в непогоду.",
		},
		keywords: []string{"дожд", "ливн", "гроз", "молн", "снег", "лёд", "лед", "метел", "туман"},
	},
	{
		symbol: DreamSymbol{
			Key: "celestial", Title: "Солнце, Луна или звёзды", Icon: "🌙",
			Archetype: "Высший смысл и ритм времени",
			Meaning:   "Светила во сне напоминают о большом жизненном цикле, ясности цели (Солнце), интуиции (Луна) или путеводной надежде (звёзды).",
			Advice:    "Сверьте текущие шаги со своими долгосрочными ценностями.",
		},
		keywords: []string{"солнц", "лун", "звезд", "звёзд", "затмен", "рассвет", "закат"},
	},
	{
		symbol: DreamSymbol{
			Key: "mountain", Title: "Гора и вершина", Icon: "⛰️",
			Archetype: "Амбиции и преодоление",
			Meaning:   "Гора обозначает высокую цель, испытание характера и награду за последовательные усилия.",
			Advice:    "Разбейте большую задачу на понятные шаги и двигайтесь спокойно.",
		},
		keywords: []string{"гор", "вершин", "скал", "холм", "подъем", "подъём"},
	},
	{
		symbol: DreamSymbol{
			Key: "exam", Title: "Экзамен или опоздание", Icon: "⏳",
			Archetype: "Самопроверка и ответственность",
			Meaning:   "Сон об экзамене или опоздании часто возникает при высокой ответственности, внутреннем перфекционизме или страхе не успеть.",
			Advice:    "Вы уже готовы больше, чем кажется; снимите лишнее давление с себя.",
		},
		keywords: []string{"экзамен", "опозд", "тест", "урок", "школ", "универ", "час", "время", "успеть"},
	},
	{
		symbol: DreamSymbol{
			Key: "child", Title: "Ребёнок и новая жизнь", Icon: "🌱",
			Archetype: "Архетип Дитя — Новое начинание",
			Meaning:   "Ребёнок символизирует зарождение нового проекта, искренность, уязвимость и живой творческий импульс.",
			Advice:    "Поддержите зарождающуюся идею мягко и с заботой.",
		},
		keywords: []string{"ребен", "ребён", "малыш", "младен", "дет", "цветок", "цветы", "росток"},
	},
	{
		symbol: DreamSymbol{
			Key: "chase", Title: "Погоня или тень", Icon: "🌑",
			Archetype: "Встреча с Тенью",
			Meaning:   "Преследование во сне указывает на тему, эмоцию или решение, от которого вы уклоняетесь наяву.",
			Advice:    "Остановитесь и назовите тревогу по имени — в ясности она теряет силу.",
		},
		keywords: []string{"погон", "убега", "преслед", "тень", "темнот", "монстр", "чудовищ"},
	},
	{
		symbol: DreamSymbol{
			Key: "teeth", Title: "Зубы и перемены", Icon: "🦷",
			Archetype: "Перестройка и уязвимость",
			Meaning:   "Сны о зубах традиционно связаны с переживанием перемен, утратой старой опоры, стрессом или заботой о здоровье и словах.",
			Advice:    "Берегите нервную систему, проверьте режим сна и не копите невысказанное.",
		},
		keywords: []string{"зуб", "челюст"},
	},
	{
		symbol: DreamSymbol{
			Key: "book", Title: "Книга или письмо", Icon: "📖",
			Archetype: "Знание и послание",
			Meaning:   "Книга, текст или письмо во сне говорят о поиске ответа, обучении и важном осмыслении прошлого опыта.",
			Advice:    "Запишите утренние мысли — в них может быть готовая подсказка.",
		},
		keywords: []string{"книг", "письм", "чита", "запис", "тетрад", "бумаг"},
	},
}

// InterpretDream analyzes a dream deterministically and optionally enriches it with AI synthesis.
func InterpretDream(ctx context.Context, req DreamRequest) (DreamResult, error) {
	text := strings.TrimSpace(req.Text)
	if text == "" {
		return DreamResult{}, fmt.Errorf("опишите ваш сон: поле текста не должно быть пустым")
	}
	now := req.Date.UTC()
	if now.IsZero() {
		now = time.Now().UTC()
	}

	lunar := BuildLunarDay(now)
	moonCtx := fmt.Sprintf("%d-й лунный день, %s, Луна в знаке %s %s",
		lunar.LunarDay, lunar.MoonPhase, lunar.MoonSignSymbol, lunar.MoonSign)

	lower := strings.ToLower(text)
	var matched []DreamSymbol
	archCounts := make(map[string]int)
	for _, entry := range dreamDictionary {
		for _, kw := range entry.keywords {
			if strings.Contains(lower, kw) {
				matched = append(matched, entry.symbol)
				archCounts[entry.symbol.Archetype]++
				break
			}
		}
	}

	dominant := "Индивидуальный образ бессознательного"
	bestCount := 0
	for arch, cnt := range archCounts {
		if cnt > bestCount {
			bestCount = cnt
			dominant = arch
		}
	}

	if len(matched) == 0 {
		matched = append(matched, DreamSymbol{
			Key:       "personal_vision",
			Title:     "Личный образ сновидения",
			Icon:      "✨",
			Archetype: dominant,
			Meaning:   "Сон опирается на ваши уникальные личные ассоциации, настроение момента и скрытые переработки впечатлений дня.",
			Advice:    "Отметьте главную эмоцию сна — именно она точнее всего подсказывает, на что обратить внимание наяву.",
		})
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Лунный фон: %s.\n", moonCtx))
	if strings.TrimSpace(req.Mood) != "" {
		sb.WriteString(fmt.Sprintf("Эмоциональный тон: %s.\n", strings.TrimSpace(req.Mood)))
	}
	sb.WriteString(fmt.Sprintf("Ведущий архетип: %s.\n\n", dominant))
	sb.WriteString("Ключевые символы сна:\n")
	for _, sym := range matched {
		sb.WriteString(fmt.Sprintf("- %s %s: %s Совет: %s\n", sym.Icon, sym.Title, sym.Meaning, sym.Advice))
	}
	detSummary := strings.TrimSpace(sb.String())

	res := DreamResult{
		Text:                 text,
		Mood:                 strings.TrimSpace(req.Mood),
		Date:                 now.Format("2006-01-02"),
		MoonContext:          moonCtx,
		MatchedSymbols:       matched,
		DominantArchetype:    dominant,
		DeterministicSummary: detSummary,
	}

	wantAI := true
	if req.UseAI != nil {
		wantAI = *req.UseAI
	}
	if wantAI && ai.Configured() {
		client := ai.NewClientFromEnv()
		reportMD := fmt.Sprintf("# Сон (%s)\n\nТекст сна: %s\n\n%s", res.Date, res.Text, detSummary)
		question := "Истолкуй этот сон бережно, психологически точно и практично на русском языке: раскрой символы, связь с лунным фоном и дай 2–3 конкретных совета на день."
		if syn, err := client.Synthesize(ctx, reportMD, question); err == nil && strings.TrimSpace(syn) != "" {
			res.AISynthesis = strings.TrimSpace(syn)
			res.AIUsed = true
		} else if err != nil {
			res.AIError = err.Error()
		}
	}

	return res, nil
}

// LunarDayForecast holds lunar calendar data and practical recommendations for one day.
type LunarDayForecast struct {
	Date           string `json:"date"`
	Day            int    `json:"day"`
	WeekdayName    string `json:"weekday_name"`
	LunarDay       int    `json:"lunar_day"`
	MoonPhase      string `json:"moon_phase"`
	IsWaxing       bool   `json:"is_waxing"`
	MoonSign       string `json:"moon_sign"`
	MoonSignSymbol string `json:"moon_sign_symbol"`
	MoonElement    string `json:"moon_element"`
	Nakshatra      string `json:"nakshatra"`
	NakshatraPada  int    `json:"nakshatra_pada"`
	NakshatraLord  string `json:"nakshatra_lord"`
	HaircutScore   int    `json:"haircut_score"`
	HaircutAdvice  string `json:"haircut_advice"`
	SkincareScore  int    `json:"skincare_score"`
	SkincareAdvice string `json:"skincare_advice"`
	HealthScore    int    `json:"health_score"`
	HealthAdvice   string `json:"health_advice"`
	GardenScore    int    `json:"garden_score"`
	GardenAdvice   string `json:"garden_advice"`
	OverallTone    string `json:"overall_tone"`
}

// LunarMonthCalendar aggregates lunar beauty, health, and garden recommendations for a month.
type LunarMonthCalendar struct {
	Year            int                `json:"year"`
	Month           int                `json:"month"`
	MonthName       string             `json:"month_name"`
	Days            []LunarDayForecast `json:"days"`
	BestHaircutDays []int              `json:"best_haircut_days"`
	BestGardenDays  []int              `json:"best_garden_days"`
	BestDetoxDays   []int              `json:"best_detox_days"`
}

var ruWeekdays = [7]string{"Вс", "Пн", "Вт", "Ср", "Чт", "Пт", "Сб"}
var ruMonths = [13]string{
	"", "Январь", "Февраль", "Март", "Апрель", "Май", "Июнь",
	"Июль", "Август", "Сентябрь", "Октябрь", "Ноябрь", "Декабрь",
}

func moonPhaseName(angle float64) (string, bool) {
	isWaxing := angle < 180.0
	switch {
	case angle < 22.5 || angle >= 337.5:
		return "Новолуние", true
	case angle < 67.5:
		return "Растущий серп", isWaxing
	case angle < 112.5:
		return "Первая четверть", isWaxing
	case angle < 157.5:
		return "Растущая Луна", isWaxing
	case angle < 202.5:
		return "Полнолуние", false
	case angle < 247.5:
		return "Убывающая Луна", isWaxing
	case angle < 292.5:
		return "Последняя четверть", isWaxing
	default:
		return "Старая Луна", isWaxing
	}
}

func isCriticalLunarDay(ld int) bool {
	return ld == 1 || ld == 9 || ld == 15 || ld == 19 || ld == 23 || ld == 29 || ld == 30
}

func clampLunarScore(v int) int {
	if v < 1 {
		return 1
	}
	if v > 5 {
		return 5
	}
	return v
}

// BuildLunarDay computes lunar beauty, health, and garden recommendations for the given date.
func BuildLunarDay(date time.Time) LunarDayForecast {
	d := time.Date(date.UTC().Year(), date.UTC().Month(), date.UTC().Day(), 12, 0, 0, 0, time.UTC)
	jd := astro.JulianDay(d)
	lons := astro.ComputeTropicalLongitudes(jd)
	sunLon := lons["sun"]
	moonLon := lons["moon"]
	phaseAngle := astro.NormalizeDeg(moonLon - sunLon)

	lunarDay := int(math.Floor(phaseAngle/12.0)) + 1
	if lunarDay < 1 {
		lunarDay = 1
	} else if lunarDay > 30 {
		lunarDay = 30
	}

	phase, isWaxing := moonPhaseName(phaseAngle)
	signIdx := int(math.Floor(astro.NormalizeDeg(moonLon)/30.0)) % 12
	sign := astro.Signs[signIdx]

	sidMoon := astro.NormalizeDeg(moonLon - astro.LahiriAyanamsha(jd))
	nakName, nakPada, nakLord, _ := algorithms.NakshatraAt(sidMoon)

	crit := isCriticalLunarDay(lunarDay)

	// Haircut logic
	hairScore := 3
	var hairAdvice string
	switch {
	case crit:
		hairScore = 1
		hairAdvice = "Критический лунный день: лучше перенести стрижку и окрашивание, ограничиться мягким уходом."
	case sign.Name == "Лев" || sign.Name == "Дева" || sign.Name == "Телец" || sign.Name == "Весы" || sign.Name == "Козерог":
		hairScore = 5
		if isWaxing {
			hairAdvice = fmt.Sprintf("Луна в знаке %s на росте: отличное время для стрижки, густоты и быстрого роста волос.", sign.Name)
		} else {
			hairAdvice = fmt.Sprintf("Луна в знаке %s на убывании: стрижка долго сохранит форму и укрепит корни.", sign.Name)
		}
	case sign.Name == "Рак" || sign.Name == "Рыбы":
		hairScore = 2
		hairAdvice = "Водная Луна: волосы хуже держат укладку; лучше сделать питательную маску вместо стрижки."
	default:
		hairScore = 4
		if isWaxing {
			hairAdvice = "Растущая Луна поддерживает обновление и объём; подойдёт освежающая стрижка."
		} else {
			hairAdvice = "Убывающая Луна: хороши укладки, подравнивание кончиков и укрепляющий уход."
		}
	}

	// Skincare logic
	skinScore := 3
	var skinAdvice string
	if isWaxing {
		if phase == "Новолуние" {
			skinScore = 2
			skinAdvice = "В Новолуние кожа чувствительна: избегайте агрессивных пилингов и инъекций, выбирайте увлажнение."
		} else {
			skinScore = 4
			if string(sign.Element) == "Вода" || string(sign.Element) == "Земля" {
				skinScore = 5
			}
			skinAdvice = "Растущая Луна: кожа активно впитывает сыворотки, витаминные и увлажняющие маски."
		}
	} else {
		if phase == "Полнолуние" {
			skinScore = 2
			skinAdvice = "В Полнолуние возможна отёчность: используйте лёгкий лимфодренаж и успокаивающий уход."
		} else {
			skinScore = 5
			skinAdvice = "Убывающая Луна: идеальное окно для чистки, мягкого пилинга, детокс-масок и борьбы с несовершенствами."
		}
	}

	// Health & detox logic
	healthScore := 3
	var healthAdvice string
	switch {
	case phase == "Новолуние" || phase == "Полнолуние" || crit:
		healthScore = 2
		healthAdvice = "Энергетически чувствительный день: снизьте нагрузку, пейте больше воды и избегайте переедания."
	case isWaxing:
		healthScore = 4
		healthAdvice = "Растущая фаза: хороши тонизирующие тренировки, восполнение витаминов и постепенный набор сил."
	default:
		healthScore = 5
		healthAdvice = "Убывающая фаза: удачно проходят детокс, разгрузочное питание, сауна и освобождение от лишнего."
	}

	// Garden logic
	gardenScore := 3
	var gardenAdvice string
	switch {
	case phase == "Новолуние" || phase == "Полнолуние":
		gardenScore = 1
		gardenAdvice = "В Новолуние и Полнолуние растения уязвимы: отложите посадку и пересадку, ограничьтесь осмотром."
	case sign.Name == "Телец" || sign.Name == "Рак" || sign.Name == "Скорпион" || sign.Name == "Рыбы" || sign.Name == "Козерог":
		gardenScore = 5
		if isWaxing {
			gardenAdvice = fmt.Sprintf("Плодородный знак %s на росте Луны: сажайте зелень, томаты, огурцы и надземные культуры.", sign.Name)
		} else {
			gardenAdvice = fmt.Sprintf("Плодородный знак %s на убывании Луны: отлично для корнеплодов, луковичных и укрепления корней.", sign.Name)
		}
	case sign.Name == "Водолей" || sign.Name == "Лев":
		gardenScore = 2
		gardenAdvice = fmt.Sprintf("Малоплодный знак %s: лучше заняться прополкой, рыхлением и защитой от вредителей.", sign.Name)
	default:
		gardenScore = 4
		if isWaxing {
			gardenAdvice = "Умеренно благоприятный день для полива, подкормки и ухода за вершками."
		} else {
			gardenAdvice = "Подходит для обрезки сухих ветвей, рыхления почвы и обработки корневой зоны."
		}
	}

	avg := float64(hairScore+skinScore+healthScore+gardenScore) / 4.0
	tone := "Нейтральный"
	if avg >= 4.0 {
		tone = "Благоприятный"
	} else if avg <= 2.25 {
		tone = "Деликатный"
	}

	return LunarDayForecast{
		Date:           d.Format("2006-01-02"),
		Day:            d.Day(),
		WeekdayName:    ruWeekdays[int(d.Weekday())],
		LunarDay:       lunarDay,
		MoonPhase:      phase,
		IsWaxing:       isWaxing,
		MoonSign:       sign.Name,
		MoonSignSymbol: sign.Symbol,
		MoonElement:    string(sign.Element),
		Nakshatra:      nakName,
		NakshatraPada:  nakPada,
		NakshatraLord:  nakLord,
		HaircutScore:   clampLunarScore(hairScore),
		HaircutAdvice:  hairAdvice,
		SkincareScore:  clampLunarScore(skinScore),
		SkincareAdvice: skinAdvice,
		HealthScore:    clampLunarScore(healthScore),
		HealthAdvice:   healthAdvice,
		GardenScore:    clampLunarScore(gardenScore),
		GardenAdvice:   gardenAdvice,
		OverallTone:    tone,
	}
}

// BuildLunarMonth computes the full lunar beauty/health/garden calendar for year and month.
func BuildLunarMonth(year, month int) LunarMonthCalendar {
	if month < 1 {
		month = 1
	} else if month > 12 {
		month = 12
	}
	if year < 1900 {
		year = 1900
	} else if year > 2100 {
		year = 2100
	}

	first := time.Date(year, time.Month(month), 1, 12, 0, 0, 0, time.UTC)
	daysInMonth := first.AddDate(0, 1, -1).Day()

	cal := LunarMonthCalendar{
		Year:      year,
		Month:     month,
		MonthName: ruMonths[month],
		Days:      make([]LunarDayForecast, 0, daysInMonth),
	}

	for day := 1; day <= daysInMonth; day++ {
		d := time.Date(year, time.Month(month), day, 12, 0, 0, 0, time.UTC)
		f := BuildLunarDay(d)
		cal.Days = append(cal.Days, f)
		if f.HaircutScore >= 4 {
			cal.BestHaircutDays = append(cal.BestHaircutDays, day)
		}
		if f.GardenScore >= 4 {
			cal.BestGardenDays = append(cal.BestGardenDays, day)
		}
		if f.HealthScore >= 4 && !f.IsWaxing {
			cal.BestDetoxDays = append(cal.BestDetoxDays, day)
		}
	}
	return cal
}

// CardOfDayRequest specifies parameters for drawing the Card of the Day.
type CardOfDayRequest struct {
	System    string    `json:"system"`
	Mode      string    `json:"mode,omitempty"` // "daily" (deterministic) or "live" (fresh draw)
	Question  string    `json:"question,omitempty"`
	ProfileID string    `json:"profile_id,omitempty"`
	Date      time.Time `json:"date,omitempty"`
}

// CardOfDayResult holds the drawn Card of the Day and sky context.
type CardOfDayResult struct {
	Date       string                      `json:"date"`
	System     string                      `json:"system"`
	SystemName string                      `json:"system_name"`
	Mode       string                      `json:"mode"`
	Card       divination.DivinationCard   `json:"card"`
	ExtraCards []divination.DivinationCard `json:"extra_cards,omitempty"`
	Sky        divination.SkyBackdrop      `json:"sky"`
	Synthesis  string                      `json:"synthesis"`
}

// DrawCardOfTheDay draws a Card of the Day using Tarot, Runes, or Lenormand via divination.Cast.
func DrawCardOfTheDay(req CardOfDayRequest) (CardOfDayResult, error) {
	sys := strings.ToLower(strings.TrimSpace(req.System))
	if sys == "" {
		sys = "tarot"
	}
	var spread string
	switch sys {
	case "tarot":
		spread = "single"
	case "runes":
		spread = "odin"
	case "lenormand":
		spread = "len_3"
	default:
		return CardOfDayResult{}, fmt.Errorf("неподдерживаемая система для карты дня: %s (допустимы tarot, runes, lenormand)", req.System)
	}

	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if mode == "" {
		mode = "daily"
	}
	if mode != "daily" && mode != "live" {
		return CardOfDayResult{}, fmt.Errorf("неизвестный режим карты дня: %s (допустимы daily или live)", req.Mode)
	}

	at := req.Date.UTC()
	if at.IsZero() {
		at = time.Now().UTC()
	}

	castRes, err := divination.Cast(divination.DivinationRequest{
		System:        sys,
		Spread:        spread,
		Mode:          mode,
		Question:      strings.TrimSpace(req.Question),
		ProfileID:     strings.TrimSpace(req.ProfileID),
		AllowReversed: sys == "tarot",
		At:            at,
	})
	if err != nil {
		return CardOfDayResult{}, err
	}
	if len(castRes.Items) == 0 {
		return CardOfDayResult{}, fmt.Errorf("не удалось вытянуть карту дня для %s", sys)
	}

	out := CardOfDayResult{
		Date:       at.Format("2006-01-02"),
		System:     castRes.System,
		SystemName: castRes.SystemName,
		Mode:       castRes.Mode,
		Card:       castRes.Items[0],
		Sky:        castRes.Sky,
		Synthesis:  castRes.Synthesis,
	}
	if len(castRes.Items) > 1 {
		out.ExtraCards = castRes.Items[1:]
	}
	return out, nil
}

// EverydayRequest specifies inputs for the combined everyday forecast snapshot.
type EverydayRequest struct {
	Date       time.Time `json:"date,omitempty"`
	CardSystem string    `json:"card_system,omitempty"`
	CardMode   string    `json:"card_mode,omitempty"`
	Question   string    `json:"question,omitempty"`
	ProfileID  string    `json:"profile_id,omitempty"`
}

// EverydayForecast combines the lunar day, monthly lunar calendar, and card of the day.
type EverydayForecast struct {
	Date       string             `json:"date"`
	LunarDay   LunarDayForecast   `json:"lunar_day"`
	LunarMonth LunarMonthCalendar `json:"lunar_month"`
	CardOfDay  CardOfDayResult    `json:"card_of_day"`
}

// BuildEverydayForecast computes the combined everyday forecast for a date.
func BuildEverydayForecast(req EverydayRequest) (EverydayForecast, error) {
	at := req.Date.UTC()
	if at.IsZero() {
		at = time.Now().UTC()
	}
	card, err := DrawCardOfTheDay(CardOfDayRequest{
		System:    req.CardSystem,
		Mode:      req.CardMode,
		Question:  req.Question,
		ProfileID: req.ProfileID,
		Date:      at,
	})
	if err != nil {
		return EverydayForecast{}, err
	}
	return EverydayForecast{
		Date:       at.Format("2006-01-02"),
		LunarDay:   BuildLunarDay(at),
		LunarMonth: BuildLunarMonth(at.Year(), int(at.Month())),
		CardOfDay:  card,
	}, nil
}
