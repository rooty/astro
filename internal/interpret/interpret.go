package interpret

import (
	"fmt"
	"strings"

	"astro-service/internal/astro"
	"astro-service/internal/domain"
)

// Section represents one thematic block of astrological interpretation.
type Section struct {
	Title string   `json:"title"`
	Items []string `json:"items"`
}

// Report holds the full human-readable interpretation of a ChartResult.
type Report struct {
	Headline string    `json:"headline"`
	Sections []Section `json:"sections"`
}

var signTraits = map[string]string{
	"Овен":     "прямолинейность, личная инициатива, смелость, стремление действовать сразу и быть первым",
	"Телец":    "устойчивость, практичность, терпение, опора на качество, комфорт и осязаемый результат",
	"Близнецы": "любознательность, живость ума, общительность, потребность в информации и разнообразии",
	"Рак":      "глубокая эмоциональность, заботливость, развитая интуиция, важность дома и близкого круга",
	"Лев":      "яркое самовыражение, творческий размах, великодушие, потребность в признании и лидерстве",
	"Дева":     "внимание к деталям, аналитичность, системность, стремление к порядку и реальной пользе",
	"Весы":     "поиск гармонии, дипломатичность, чувство меры и эстетики, опора на партнёрство",
	"Скорпион": "высокая интенсивность, проницательность, выносливость и способность к глубокой трансформации",
	"Стрелец":  "широта взглядов, оптимизм, поиск смысла, тяга к знаниям, путешествиям и масштабу",
	"Козерог":  "целеустремлённость, дисциплина, выдержка, стратегический взгляд и уважение к структуре",
	"Водолей":  "независимость, оригинальность мышления, свободолюбие, интерес к будущему и единомышленникам",
	"Рыбы":     "тонкая интуиция, эмпатия, богатый внутренний мир, образное мышление и сострадание",
}

var houseThemes = map[int]string{
	1:  "1-й дом (личность, самоподача, личная инициатива, внешний образ и первые шаги)",
	2:  "2-й дом (личные ресурсы, финансы, самооценка, навыки и материальная база)",
	3:  "3-й дом (общение, обучение, поездки, документы, близкое окружение и обмен идеями)",
	4:  "4-й дом (семья, корни, дом, внутренняя опора и приватное пространство)",
	5:  "5-й дом (творчество, радость, романтика, дети, игра и личные проекты)",
	6:  "6-й дом (повседневный труд, режим, здоровье, мастерство и служение делу)",
	7:  "7-й дом (партнёрство, брак, союзы, договоры и взаимодействие с другими людьми)",
	8:  "8-й дом (кризисы и трансформация, общие ресурсы, психология, глубина и риск)",
	9:  "9-й дом (мировоззрение, высшее образование, дальние путешествия, вера и наставничество)",
	10: "10-й дом (карьера, призвание, социальный статус, репутация и главные цели)",
	11: "11-й дом (единомышленники, друзья, сообщества, мечты и планы на будущее)",
	12: "12-й дом (подсознание, уединение, внутренняя работа, тайны и духовный поиск)",
}

var bodyRoles = map[string]string{
	"sun":        "ядро личности, источник жизненной силы, воли и осознанной самореализации",
	"moon":       "эмоциональный мир, подсознательные привычки, реакции и потребность в безопасности",
	"mercury":    "стиль мышления, речь, обучение, работа с информацией и контактами",
	"venus":      "система ценностей, вкус, привязанности, гармония в отношениях и отношение к деньгам",
	"mars":       "способ действовать, энергия прорыва, отстаивание границ и личная смелость",
	"jupiter":    "вектор роста, удача, мировоззрение, авторитет и стремление к расширению",
	"saturn":     "внутренний стержень, дисциплина, ответственность, границы и уроки зрелости",
	"uranus":     "стремление к свободе, оригинальность, инсайты и способность к резким переменам",
	"neptune":    "воображение, тонкое чутьё, вдохновение, идеалы и глубина переживаний",
	"pluto":      "глубинная воля, способность к обновлению, выносливость и влияние на масштабные процессы",
	"lilith":     "точка искушений, крайностей и скрытых страхов, требующая осознанности и меры",
	"selena":     "светлый ориентир, нравственная опора, внутренняя чистота и защита",
	"north_node": "вектор эволюции, новые жизненные задачи и качества, которые важно нарабатывать",
	"chiron":     "«раненый целитель», точка глубинного опыта, мудрости и моста между противоположностями",
	"ceres":      "забота, питание, материнская поддержка, цикличность труда и урожая",
	"pallas":     "стратегический интеллект, распознавание паттернов, мастерство и чувство справедливости",
	"juno":       "партнёрские обязательства, верность, равноправие и формат союза",
	"vesta":      "внутренний огонь, преданность призванию, концентрация и личная целостность",
}

var centerMeanings = map[string]string{
	"Солнце":  "опора на собственную яркость, творчество, радость и самостоятельное лидерство",
	"Луна":    "опора на заботу, семью, эмоциональную чуткость и умение создавать уютную среду",
	"Меркурий": "опора на интеллект, слово, обучение, коммуникации и быструю обработку идей",
	"Венера":  "опора на гармонию, эстетику, дипломатию, чувства и созидательные ценности",
	"Марс":    "опора на личную волю, активность, спорт, смелые решения и прямое действие",
	"Юпитер":  "опора на широту взглядов, наставничество, авторитет, стратегию и общественное влияние",
	"Сатурн":  "опора на порядок, системность, профессионализм, выдержку и долгосрочные цели",
	"Уран":    "опора на нестандартность, технологии, свободу мысли и поиск новых путей",
	"Нептун":  "опора на интуицию, искусство, психологию, эмпатию и глубокие смыслы",
	"Плутон":  "опора на внутреннюю мощь, управление кризисами, концентрацию и масштабные задачи",
}

var elementDesc = map[string]string{
	"Огонь":  "высокий запас энергии, импульсивность, энтузиазм, потребность вдохновлять и вести за собой",
	"Земля":  "практичность, терпение, реализм, опора на факты, порядок и осязаемый результат",
	"Воздух": "ментальная подвижность, общительность, объективность и тяга к связям и идеям",
	"Вода":   "эмоциональная глубина, интуиция, сопереживание и тонкая чувствительность к атмосфере",
}

var modalityDesc = map[string]string{
	"Кардинальный":  "ориентация на старт, прорыв, инициативу и быстрое принятие решений",
	"Фиксированный": "упорство, верность выбранному курсу, надёжность и способность удерживать результат",
	"Мутабельный":   "гибкость, быстрая адаптация, многозадачность и умение договариваться с обстоятельствами",
}

// Build generates a comprehensive, multi-section Russian interpretation for a ChartResult.
func Build(res domain.ChartResult) Report {
	var sections []Section

	// 1. General Synthesis (Elements, Modalities, Aspect Balance)
	if len(res.Elements) > 0 {
		var items []string
		if res.TimeUnknown {
			items = append(items, "Примечание: время рождения не указано — расчёт выполнен на полдень, сетка домов и Асцендент не учитываются.")
		}
		topElem := res.Elements[0]
		var missingElems []string
		for _, el := range res.Elements {
			if el.Count > topElem.Count {
				topElem = el
			}
			if el.Count == 0 {
				missingElems = append(missingElems, el.Label)
			}
		}
		if desc, ok := elementDesc[topElem.Label]; ok {
			items = append(items, fmt.Sprintf("Ведущая стихия — %s (%.1f%%, планет: %d): %s.", topElem.Label, topElem.Percent, topElem.Count, desc))
		}
		for _, el := range res.Elements {
			if el.Label != topElem.Label && el.Count > 0 {
				items = append(items, fmt.Sprintf("Дополнительная стихия %s: %.1f%% (%d) — поддерживает баланс и расширяет арсенал реакций.", el.Label, el.Percent, el.Count))
			}
		}
		if len(missingElems) > 0 {
			items = append(items, fmt.Sprintf("Отсутствующая стихия (%s): качества этой стихии не даются «на автомате», поэтому их полезно развивать осознанно через практику и окружение.", strings.Join(missingElems, ", ")))
		}

		if len(res.Modalities) > 0 {
			topMod := res.Modalities[0]
			for _, m := range res.Modalities {
				if m.Count > topMod.Count {
					topMod = m
				}
			}
			if desc, ok := modalityDesc[topMod.Label]; ok {
				items = append(items, fmt.Sprintf("Ведущий крест (модальность) — %s (%.1f%%): %s.", topMod.Label, topMod.Percent, desc))
			}
		}

		harmCount, tenseCount, creativeCount, karmicCount := 0, 0, 0, 0
		for _, a := range res.Aspects {
			switch a.Group {
			case "Творческий":
				creativeCount++
			case "Кармический":
				karmicCount++
			default:
				if a.Harmonic {
					harmCount++
				} else {
					tenseCount++
				}
			}
		}
		items = append(items, fmt.Sprintf(
			"Аспектный профиль карты: гармоничных связей — %d, напряжённых (динамических) — %d, творческих — %d, кармических — %d. Преобладание гармоничных даёт лёгкость и поток, а напряжённых — высокую мотивацию, выносливость и стремление к преодолению.",
			harmCount, tenseCount, creativeCount, karmicCount,
		))

		sections = append(sections, Section{
			Title: "1. Общий синтез карты: темперамент и динамика",
			Items: items,
		})
	}

	// 2. Detailed Planet-by-Planet Breakdown (All bodies with Sign, House, Dignity)
	var bodyItems []string
	for _, p := range res.Positions {
		role := bodyRoles[p.ID]
		trait := signTraits[p.SignName]
		houseTheme := houseThemes[p.House]

		var line strings.Builder
		if p.House > 0 {
			line.WriteString(fmt.Sprintf("%s %s (%.2f° %s, %d-й дом)", p.Symbol, p.Name, p.DegreeInSign, p.SignName, p.House))
		} else {
			line.WriteString(fmt.Sprintf("%s %s (%.2f° %s)", p.Symbol, p.Name, p.DegreeInSign, p.SignName))
		}
		if role != "" {
			line.WriteString(" — " + role + ".")
		}
		if trait != "" {
			line.WriteString(fmt.Sprintf(" В знаке %s проявляется через %s.", p.SignName, trait))
		}
		if p.House > 0 && houseTheme != "" {
			line.WriteString(fmt.Sprintf(" Фокус активности: %s.", houseTheme))
		}
		if p.AfetikaScore >= 4 {
			line.WriteString(fmt.Sprintf(" Статус сильный (%s, +%d): качества раскрываются естественно и уверенно.", p.Dignity, p.AfetikaScore))
		} else if p.AfetikaScore <= -4 {
			line.WriteString(fmt.Sprintf(" Статус ослабленный (%s, %d): требует нестандартного подхода и осознанной проработки.", p.Dignity, p.AfetikaScore))
		}
		if p.Retrograde {
			line.WriteString(" Ретроградная (℞): энергия направлена внутрь, на переосмысление и нестандартный личный путь.")
		}
		if p.Stationary {
			line.WriteString(" Стационарная (S): точка остановки перед разворотом — качество планеты звучит предельно концентрированно.")
		}
		if p.OutOfBounds {
			line.WriteString(fmt.Sprintf(" Вне границ склонения (OOB, %+.1f°): нестандартное, яркое проявление за рамками обычных правил.", p.Declination))
		}
		bodyItems = append(bodyItems, line.String())
	}
	if len(bodyItems) > 0 {
		sections = append(sections, Section{
			Title: "2. Подробный разбор всех небесных тел",
			Items: bodyItems,
		})
	}

	// 3. Stelliums (Concentrations in Signs and Houses)
	signGroups := make(map[string][]string)
	houseGroups := make(map[int][]string)
	for _, p := range res.Positions {
		if p.ID == "lilith" || p.ID == "selena" || p.ID == "north_node" {
			continue
		}
		label := p.Symbol + " " + p.Name
		signGroups[p.SignName] = append(signGroups[p.SignName], label)
		houseGroups[p.House] = append(houseGroups[p.House], label)
	}
	var stelliumItems []string
	for sign, list := range signGroups {
		if len(list) >= 3 {
			stelliumItems = append(stelliumItems, fmt.Sprintf("Стеллиум в знаке %s (%d планеты: %s) — мощная концентрация энергии в качествах этого знака (%s).", sign, len(list), strings.Join(list, ", "), signTraits[sign]))
		}
	}
	for house, list := range houseGroups {
		if len(list) >= 3 {
			stelliumItems = append(stelliumItems, fmt.Sprintf("Стеллиум в %s (%d планеты: %s) — эта жизненная сфера становится ключевой точкой притяжения событий и усилий.", houseThemes[house], len(list), strings.Join(list, ", ")))
		}
	}
	if len(stelliumItems) > 0 {
		sections = append(sections, Section{
			Title: "3. Ключевые акценты и стеллиумы",
			Items: stelliumItems,
		})
	}

	// 4. Afetika Summary
	var strong, weak []string
	for _, p := range res.Positions {
		if p.AfetikaScore >= 4 {
			strong = append(strong, fmt.Sprintf("%s %s (%s, +%d)", p.Symbol, p.Name, p.Dignity, p.AfetikaScore))
		} else if p.AfetikaScore <= -4 {
			weak = append(weak, fmt.Sprintf("%s %s (%s, %d)", p.Symbol, p.Name, p.Dignity, p.AfetikaScore))
		}
	}
	if len(strong) > 0 || len(weak) > 0 {
		var afItems []string
		if len(strong) > 0 {
			afItems = append(afItems, "Главные опоры (высокий статус): "+strings.Join(strong, ", ")+". На эти функции можно смело опираться в работе и решениях.")
		}
		if len(weak) > 0 {
			afItems = append(afItems, "Зоны роста (нестандартный статус): "+strings.Join(weak, ", ")+". Они не слабее по силе импульса, но работают нешаблонно и требуют внимания.")
		}
		sections = append(sections, Section{
			Title: "4. Афетика: сильные стороны и зоны роста",
			Items: afItems,
		})
	}

	// 5. Detailed Aspects (up to 12 most exact)
	if len(res.Aspects) > 0 {
		limit := 12
		if len(res.Aspects) < limit {
			limit = len(res.Aspects)
		}
		var aspItems []string
		for _, a := range res.Aspects[:limit] {
			aspItems = append(aspItems, describeAspect(a))
		}
		sections = append(sections, Section{
			Title: "5. Разбор значимых аспектов",
			Items: aspItems,
		})
	}

	// 6. Formula Dushi Center & Recommendations
	var centerBodies []string
	var centerDetails []string
	for _, d := range res.Dispositors {
		if d.InCenter {
			centerBodies = append(centerBodies, fmt.Sprintf("%s %s", d.Symbol, d.Body))
			if m, ok := centerMeanings[d.Body]; ok {
				centerDetails = append(centerDetails, fmt.Sprintf("%s %s в центре — %s.", d.Symbol, d.Body, m))
			}
		}
	}
	if len(centerBodies) > 0 {
		items := []string{
			fmt.Sprintf("Центр Формулы души: %s. Через эти планеты проходит главный внутренний мотив и источник энергии всей карты.", strings.Join(centerBodies, ", ")),
		}
		items = append(items, centerDetails...)
		sections = append(sections, Section{
			Title: "6. Центр Формулы души и мотивация",
			Items: items,
		})
	}

	// 7. Aspect Patterns, Fixed Stars & Hemispheres
	var structItems []string
	for _, pat := range res.Patterns {
		structItems = append(structItems, fmt.Sprintf("Фигура «%s» (%s): %s", pat.Name, strings.Join(pat.Points, ", "), pat.Description))
	}
	for _, st := range res.Stars {
		structItems = append(structItems, fmt.Sprintf("Звезда %s (%s, %.2f°) в соединении с %s %s (орбис %.2f°) — усиливает яркость и судьбоносность проявления этой планеты.", st.StarNameRu, st.StarName, st.Longitude, st.BodySymbol, st.Body, st.Orb))
	}
	if res.Hemispheres != nil {
		h := res.Hemispheres
		structItems = append(structItems, fmt.Sprintf(
			"Полусферы: Восточная (личная инициатива) — %d, Западная (партнёрство и среда) — %d; Северная (внутренний мир) — %d, Южная (социальная реализация) — %d.",
			h.East, h.West, h.North, h.South,
		))
	}
	if res.Traditional != nil {
		tr := res.Traditional
		fortuneLoc := fmt.Sprintf("%.2f° %s", tr.FortuneDegree, tr.FortuneSign)
		if tr.FortuneHouse > 0 {
			fortuneLoc += fmt.Sprintf(" (%d-й дом)", tr.FortuneHouse)
		}
		structItems = append(structItems,
			fmt.Sprintf("Секта карты: %s (влияет на баланс дневных и ночных планет).", tr.Sect),
			fmt.Sprintf("Фаза Луны при рождении: %s (освещённость %.1f%%, %d-й лунный день).", tr.MoonPhase, tr.MoonIllumPct, tr.LunarDay),
			fmt.Sprintf("Жребий (Колесо) Фортуны: %s — точка естественной удачи и материальной гармонии.", fortuneLoc),
			fmt.Sprintf("Годовая профекция (возраст %d): активирован %d-й дом (%s), владыка года — %s.", tr.ProfectionAge, tr.ProfectionHouse, tr.ProfectionSign, tr.ProfectionLord),
		)
	}
	if res.Shape != nil {
		handleInfo := ""
		if res.Shape.Handle != "" {
			handleInfo = fmt.Sprintf(", планета-«ручка» — %s", res.Shape.Handle)
		}
		structItems = append(structItems, fmt.Sprintf("Форма карты по Джонсу: «%s» (размах %.1f°, ведущая планета — %s%s).", res.Shape.Name, res.Shape.Span, res.Shape.Leading, handleInfo))
	}
	if len(res.DominantPlanets) > 0 {
		var dp []string
		for _, p := range res.DominantPlanets {
			dp = append(dp, fmt.Sprintf("%s %s (%.1f)", p.Symbol, p.Name, p.Score))
		}
		structItems = append(structItems, "Доминантные планеты (Топ-3): "+strings.Join(dp, ", ")+".")
	}
	if len(res.DominantSigns) > 0 {
		var ds []string
		for _, s := range res.DominantSigns {
			ds = append(ds, fmt.Sprintf("%s %s (%d%%)", s.Symbol, s.Sign, s.Percent))
		}
		structItems = append(structItems, "Доминантные знаки (Топ-3): "+strings.Join(ds, ", ")+".")
	}
	for _, mr := range res.MutualReceptions {
		structItems = append(structItems, fmt.Sprintf("Взаимная рецепция: %s (%s) ⇄ %s (%s) — планеты поддерживают и усиливают друг друга по управлению.", mr.BodyA, mr.SignA, mr.BodyB, mr.SignB))
	}
	for _, da := range res.DeclinationAspects {
		structItems = append(structItems, fmt.Sprintf("Аспект склонения (%s): %s — %s (орбис %.2f°) усиливает резонанс планет на уровне экваториальной высоты.", da.Type, da.BodyA, da.BodyB, da.Orb))
	}
	if res.Vedic != nil {
		v := res.Vedic
		structItems = append(structItems,
			fmt.Sprintf("Джйотиш — Накшатра Луны: %s (пада %d, управитель — %s).", v.MoonNakshatra, v.MoonPada, v.MoonLord),
			fmt.Sprintf("Вимшоттари Даша: Махадаша %s (%s — %s), текущая Антардаша %s (до %s).", v.Mahadasha, v.MahadashaStart, v.MahadashaEnd, v.Antardasha, v.AntardashaEnd),
		)
		if v.AshtakootaMax > 0 {
			structItems = append(structItems, fmt.Sprintf("Ведическая совместимость (Аштакута): %.1f из %.0f баллов — %s.", v.AshtakootaScore, v.AshtakootaMax, v.AshtakootaVerdict))
		}
	}
	if res.HumanDesign != nil {
		hd := res.HumanDesign
		structItems = append(structItems,
			fmt.Sprintf("Дизайн Человека — Профиль %s, Инкарнационный крест %s (расчёт Дизайна −88°: %s UTC).", hd.Profile, hd.Cross, hd.DesignTime.UTC().Format("2006-01-02 15:04")),
		)
		if len(hd.Personality) > 0 && len(hd.Design) > 0 {
			structItems = append(structItems, fmt.Sprintf("Ключевые ворота Солнца/Земли: Личность %d.%d / %d.%d · Дизайн %d.%d / %d.%d.",
				hd.Personality[0].Gate, hd.Personality[0].Line, hd.Personality[1].Gate, hd.Personality[1].Line,
				hd.Design[0].Gate, hd.Design[0].Line, hd.Design[1].Gate, hd.Design[1].Line))
		}
	}
	if len(structItems) > 0 {
		sections = append(sections, Section{
			Title: "7. Структура карты: фигуры, звёзды и полусферы",
			Items: structItems,
		})
	}

	if res.DestinyMatrix != nil {
		sections = append(sections, buildDestinyMatrixSections(res.DestinyMatrix)...)
	}
	if res.Astrocarto != nil {
		var items []string
		for i, c := range res.Astrocarto.TopCities {
			if i >= 8 {
				break
			}
			items = append(items, fmt.Sprintf("%s (%s): линия %s %s (%s, орбис %.2f°) — %s.", c.City, c.Country, c.Symbol, c.Body, c.Angle, c.Orb, c.Theme))
		}
		if len(items) > 0 {
			sections = append(sections, Section{Title: "Астрокартография: ключевые города силы", Items: items})
		}
	}
	if res.BaZi != nil {
		bz := res.BaZi
		items := []string{bz.Summary}
		for _, p := range bz.Pillars {
			items = append(items, fmt.Sprintf("%s: %s (%s %s) / %s (%s, %s).", p.Label, p.Stem, p.StemElement, p.StemPolarity, p.Branch, p.BranchAnimal, p.BranchElement))
		}
		items = append(items, fmt.Sprintf("Баланс У-Син: Дерево %d, Огонь %d, Земля %d, Металл %d, Вода %d.",
			bz.WuXing["Дерево"], bz.WuXing["Огонь"], bz.WuXing["Земля"], bz.WuXing["Металл"], bz.WuXing["Вода"]))
		sections = append(sections, Section{Title: "Ба Цзы: 4 Столпа Судьбы и У-Син", Items: items})
	}
	if res.Pythagoras != nil {
		py := res.Pythagoras
		items := []string{
			fmt.Sprintf("Число жизненного пути: %d · Рабочие числа: %d, %d, %d, %d.", py.LifePath, py.WorkingNumbers[0], py.WorkingNumbers[1], py.WorkingNumbers[2], py.WorkingNumbers[3]),
		}
		if py.NameSummary != "" {
			items = append(items, py.NameSummary)
		}
		for _, l := range py.Lines {
			if l.Count >= 4 {
				items = append(items, fmt.Sprintf("Сильная линия «%s» (баллов: %d) — %s", l.Name, l.Count, l.Meaning))
			}
		}
		sections = append(sections, Section{Title: "Квадрат Пифагора и Психоматрица", Items: items})
	}

	headline := fmt.Sprintf("Подробная интерпретация (%s)", res.AlgorithmName)
	return Report{
		Headline: headline,
		Sections: sections,
	}
}

func formatArcanaZone(label string, num int) string {
	a := astro.LookupArcana(num)
	return fmt.Sprintf("%s — %d Аркан «%s» (%s). В плюсе: %s В минусе: %s Проработка: %s",
		label, a.Number, a.Name, a.Keywords, a.Plus, a.Minus, a.WorkOut)
}

func buildDestinyMatrixSections(m *domain.DestinyMatrixInfo) []Section {
	var sections []Section

	// 8. Core & Talents (A, B, Center, B2)
	sections = append(sections, Section{
		Title: "8. Матрица судьбы: Визитка, Зона комфорта и Таланты (в плюсе и минусе)",
		Items: []string{
			formatArcanaZone("Визитка (точка А, 0 лет)", m.A),
			formatArcanaZone("Талант и связь с Высшим (точка Б, 20 лет)", m.B),
			formatArcanaZone("Зона комфорта и характер (центр Д)", m.Center),
			formatArcanaZone("Главный творческий талант (Б2)", m.B2),
		},
	})

	// 9. Money ($) & Love (❤️) & Karmic Tail
	moneyArc := astro.LookupArcana(m.MoneyO)
	moneyInArc := astro.LookupArcana(m.C2)
	loveArc := astro.LookupArcana(m.LoveN)
	tailArc := astro.LookupArcana(m.D)
	balArc := astro.LookupArcana(m.BalanceM)
	sections = append(sections, Section{
		Title: "9. Финансовый канал ($), Отношения (❤️) и Кармический хвост",
		Items: []string{
			fmt.Sprintf("Вход в денежный канал (Л = %d «%s»): %s", m.C2, moneyInArc.Name, moneyInArc.WorkOut),
			fmt.Sprintf("Денежный канал (О = %d «%s»): %s", m.MoneyO, moneyArc.Name, moneyArc.Money),
			fmt.Sprintf("Канал отношений (Н = %d «%s»): %s", m.LoveN, loveArc.Name, loveArc.Love),
			fmt.Sprintf("Точка баланса любви и денег (М = %d «%s»): в плюсе даёт %s В минусе: %s", m.BalanceM, balArc.Name, strings.ToLower(balArc.Plus), balArc.Minus),
			fmt.Sprintf("Кармический хвост (%d — %d — %d): главная задача — перевести %d Аркан («%s») из минуса в плюс: %s", m.D2, m.D1, m.D, m.D, tailArc.Name, tailArc.WorkOut),
		},
	})

	// 10. 4 Purposes, Ancestral Power & Period Prognostics
	p1 := astro.LookupArcana(m.Purpose1)
	p2 := astro.LookupArcana(m.Purpose2)
	p3 := astro.LookupArcana(m.Purpose3)
	e1 := astro.LookupArcana(m.PeriodE1)
	e2 := astro.LookupArcana(m.PeriodE2)
	e3 := astro.LookupArcana(m.PeriodE3)
	progItems := []string{
		fmt.Sprintf("1-е предназначение (20–40 лет, личное): %d «%s» (Небо %d / Земля %d) — %s", m.Purpose1, p1.Name, m.Sky, m.Earth, p1.Plus),
		fmt.Sprintf("2-е предназначение (40–60 лет, социальное): %d «%s» (Муж. род %d / Жен. род %d) — %s", m.Purpose2, p2.Name, m.MaleLine, m.FemaleLine, p2.Plus),
		fmt.Sprintf("3-е (духовное, 60+) и 4-е (планетарное): %d «%s» и %d «%s».", m.Purpose3, p3.Name, m.Purpose4, astro.LookupArcana(m.Purpose4).Name),
		fmt.Sprintf("Сила рода: %d · Код внутренней силы: %s.", m.AncestralPower, m.InnerPowerCode),
		fmt.Sprintf("Тройка энергий возраста (%d лет): %d («%s») — %d (+40 лет, «%s») — %d («%s»). Фокус периода: %s",
			m.EventAge, m.PeriodE1, e1.Name, m.PeriodE2, e2.Name, m.PeriodE3, e3.Name, e3.WorkOut),
		fmt.Sprintf("Энергии календарного цикла на дату события: Общий год %d · Личный год %d · Месяц %d · День %d.",
			m.CalendarYearArc, m.PersonalYearArc, m.PersonalMonthArc, m.PersonalDayArc),
	}
	if m.SolarWindowNotice != "" {
		progItems = append(progItems, m.SolarWindowNotice)
	}
	progItems = append(progItems, m.Triggers...)
	sections = append(sections, Section{
		Title: "10. Предназначения, Родовая сила и Прогноз периода",
		Items: progItems,
	})

	if len(m.CompatContexts) > 0 {
		var cItems []string
		for _, cc := range m.CompatContexts {
			cItems = append(cItems, fmt.Sprintf("%s [%s]: %s", cc.Title, cc.Triplet, cc.Summary))
		}
		sections = append(sections, Section{
			Title: "11. Контексты совместимости пары (Любовь / Бизнес / Дети-родители)",
			Items: cItems,
		})
	}

	return sections
}

func describeAspect(a domain.Aspect) string {
	var meaning string
	switch a.Name {
	case "Соединение":
		meaning = "слияние двух энергий в один мощный узел: они всегда включаются одновременно и усиливают друг друга"
	case "Тригон":
		meaning = "естественный, свободный поток и врождённая согласованность — талант, который раскрывается без лишнего сопротивления"
	case "Секстиль":
		meaning = "конструктивная возможность: даёт отличный результат при личной инициативе и практических шагах"
	case "Квадрат":
		meaning = "внутренний вызов и точка трения: создаёт напряжение, которое подталкивает к активным действиям и росту мастерства"
	case "Оппозиция":
		meaning = "полярность и поиск баланса между двумя крайностями, часто проявляющаяся через отношения и внешний выбор"
	case "Квинтиль", "Биквинтиль":
		meaning = "творческий авестийский аспект: нестандартный талант, оригинальность и способность находить красивые обходные решения"
	case "Нонагон", "Бинонагон":
		meaning = "кармический авестийский аспект: повторяющийся сюжет, требующий внутренней дисциплины и закрытия старых уроков"
	default:
		meaning = "значимая угловая связь между функциями этих планет"
	}
	prefix := ""
	if a.Group == "Синастрия" || strings.Contains(a.Group, "→") {
		prefix = fmt.Sprintf("[%s] ", a.Group)
	}
	return fmt.Sprintf("%s%s %s %s (%s %.0f°, орбис %.2f°, точность %.1f%%) — %s.", prefix, a.BodyA, a.Symbol, a.BodyB, a.Name, a.Angle, a.Orb, a.Exactness, meaning)
}
