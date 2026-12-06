package interpret

import (
	"fmt"
	"strings"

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
	"Овен":     "прямолинейность, инициатива, стремление быть первым",
	"Телец":    "устойчивость, практичность, опора на материальный комфорт",
	"Близнецы": "любознательность, гибкость ума, потребность в обмене идеями",
	"Рак":      "глубокая эмоциональность, забота, привязанность к корням и дому",
	"Лев":      "яркое самовыражение, творческий размах, благородство и лидерство",
	"Дева":     "внимание к деталям, системность, стремление к пользе и порядку",
	"Весы":     "поиск гармонии, дипломатичность, важность партнёрства и эстетики",
	"Скорпион": "интенсивность, проницательность, способность к глубокой трансформации",
	"Стрелец":  "широта взглядов, поиск смысла, тяга к знаниям и новым горизонтам",
	"Козерог":  "целеустремлённость, дисциплина, стратегический взгляд на результат",
	"Водолей":  "независимость, оригинальность, интерес к будущему и единомышленникам",
	"Рыбы":     "тонкая интуиция, эмпатия, богатый внутренний мир и образность",
}

var elementDesc = map[string]string{
	"Огонь":  "высокий запас энергии, импульсивность, энтузиазм и готовность действовать",
	"Земля":  "практичность, терпение, опора на факты и осязаемый результат",
	"Воздух": "ментальная подвижность, общительность, объективность и тяга к связям",
	"Вода":   "эмоциональная глубина, интуиция, чувствительность к атмосфере и людям",
}

var modalityDesc = map[string]string{
	"Кардинальный":  "ориентация на старт, прорыв и быстрое принятие решений",
	"Фиксированный": "упорство, верность курсу и способность удерживать результат",
	"Мутабельный":   "гибкость, быстрая адаптация и умение переключаться между задачами",
}

// Build generates a structured Russian interpretation for a ChartResult.
func Build(res domain.ChartResult) Report {
	var sections []Section

	// 1. Elements & Modalities
	if len(res.Elements) > 0 {
		var items []string
		topElem := res.Elements[0]
		var missing []string
		for _, el := range res.Elements {
			if el.Count > topElem.Count {
				topElem = el
			}
			if el.Count == 0 {
				missing = append(missing, el.Label)
			}
		}
		if desc, ok := elementDesc[topElem.Label]; ok {
			items = append(items, fmt.Sprintf("Ведущая стихия — %s (%.1f%%): %s.", topElem.Label, topElem.Percent, desc))
		}
		if len(missing) > 0 {
			items = append(items, fmt.Sprintf("Недостающая стихия (%s): эту сферу полезно развивать осознанно через опыт и окружение.", strings.Join(missing, ", ")))
		}
		if len(res.Modalities) > 0 {
			topMod := res.Modalities[0]
			for _, m := range res.Modalities {
				if m.Count > topMod.Count {
					topMod = m
				}
			}
			if desc, ok := modalityDesc[topMod.Label]; ok {
				items = append(items, fmt.Sprintf("Ведущая модальность — %s (%.1f%%): %s.", topMod.Label, topMod.Percent, desc))
			}
		}
		sections = append(sections, Section{
			Title: "Темперамент: стихии и качества",
			Items: items,
		})
	}

	// 2. Key Bodies
	var bodyItems []string
	for _, p := range res.Positions {
		trait := signTraits[p.SignName]
		switch p.ID {
		case "sun":
			bodyItems = append(bodyItems, fmt.Sprintf("%s %s в знаке %s (%d-й дом) — ядро самореализации: %s.", p.Symbol, p.Name, p.SignName, p.House, trait))
		case "moon":
			bodyItems = append(bodyItems, fmt.Sprintf("%s %s в знаке %s (%d-й дом) — эмоциональные реакции и зона комфорта: %s.", p.Symbol, p.Name, p.SignName, p.House, trait))
		case "mercury":
			bodyItems = append(bodyItems, fmt.Sprintf("%s %s в знаке %s — стиль мышления и речи: %s.", p.Symbol, p.Name, p.SignName, trait))
		case "venus":
			bodyItems = append(bodyItems, fmt.Sprintf("%s %s в знаке %s — ценности, вкус и привязанности: %s.", p.Symbol, p.Name, p.SignName, trait))
		case "mars":
			bodyItems = append(bodyItems, fmt.Sprintf("%s %s в знаке %s — способ действовать и защищать границы: %s.", p.Symbol, p.Name, p.SignName, trait))
		case "lilith":
			bodyItems = append(bodyItems, fmt.Sprintf("%s %s (Чёрная Луна) в знаке %s — зона повышенных искушений, крайностей и теневых уроков (%s).", p.Symbol, p.Name, p.SignName, trait))
		case "selena":
			bodyItems = append(bodyItems, fmt.Sprintf("%s %s (Белая Луна) в знаке %s — светлый ориентир, моральная опора и поддержка (%s).", p.Symbol, p.Name, p.SignName, trait))
		case "north_node":
			bodyItems = append(bodyItems, fmt.Sprintf("%s %s (Раху) в знаке %s — вектор развития и новых задач (%s).", p.Symbol, p.Name, p.SignName, trait))
		}
	}
	if len(bodyItems) > 0 {
		sections = append(sections, Section{
			Title: "Ключевые положения планет",
			Items: bodyItems,
		})
	}

	// 3. Afetika (Dignities)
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
			afItems = append(afItems, "Сильные опоры (высокий статус): "+strings.Join(strong, ", ")+". Эти качества проявляются естественно и уверенно.")
		}
		if len(weak) > 0 {
			afItems = append(afItems, "Зоны проработки (ослабленный статус): "+strings.Join(weak, ", ")+". Здесь чаще требуется нестандартный подход и осознанный опыт.")
		}
		sections = append(sections, Section{
			Title: "Афетика и сила планет",
			Items: afItems,
		})
	}

	// 4. Top Aspects
	if len(res.Aspects) > 0 {
		limit := 5
		if len(res.Aspects) < limit {
			limit = len(res.Aspects)
		}
		var aspItems []string
		for _, a := range res.Aspects[:limit] {
			nature := "гармоничный поток"
			switch a.Group {
			case "Творческий":
				nature = "творческий импульс и поиск нестандартных решений"
			case "Кармический":
				nature = "кармическая связка и повторяющийся жизненный урок"
			default:
				if !a.Harmonic {
					nature = "динамическое напряжение, стимулирующее рост и действия"
				}
			}
			aspItems = append(aspItems, fmt.Sprintf("%s %s %s (%s, орбис %.2f°, точность %.1f%%) — %s.", a.BodyA, a.Symbol, a.BodyB, a.Name, a.Orb, a.Exactness, nature))
		}
		sections = append(sections, Section{
			Title: "Наиболее точные аспекты",
			Items: aspItems,
		})
	}

	// 5. Formula Dushi Center
	var centerBodies []string
	for _, d := range res.Dispositors {
		if d.InCenter {
			centerBodies = append(centerBodies, fmt.Sprintf("%s %s", d.Symbol, d.Body))
		}
	}
	if len(centerBodies) > 0 {
		sections = append(sections, Section{
			Title: "Центр Формулы души",
			Items: []string{
				"Планеты в центре управления: " + strings.Join(centerBodies, ", ") + ". На их энергии и мотивации опираются остальные планеты цепочки диспозиторов.",
			},
		})
	}

	headline := fmt.Sprintf("Интерпретация для алгоритма «%s»", res.AlgorithmName)
	return Report{
		Headline: headline,
		Sections: sections,
	}
}
