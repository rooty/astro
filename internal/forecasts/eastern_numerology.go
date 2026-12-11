package forecasts

import (
	"fmt"
	"math"
	"strings"
	"time"

	"astro-service/internal/algorithms"
	"astro-service/internal/astro"
	"astro-service/internal/domain"
)

// EasternNumerologyRequest defines input parameters for Numerology & Eastern Cycles forecasts.
type EasternNumerologyRequest struct {
	BirthDate      time.Time `json:"birth_date"`
	LocalBirthDate string    `json:"local_birth_date,omitempty"`
	TargetDate     time.Time `json:"target_date"`
	TimeUnknown    bool      `json:"time_unknown"`
	PersonName     string    `json:"person_name,omitempty"`
}

// CycleNumber describes a numerological cycle number (Personal Year/Month/Day, Arcana, etc.).
type CycleNumber struct {
	Number   int    `json:"number"`
	Title    string `json:"title"`
	Theme    string `json:"theme"`
	Advice   string `json:"advice"`
	Keywords string `json:"keywords"`
}

// PinnacleCycle describes one of the 4 Life Pinnacles and its paired Challenge number.
type PinnacleCycle struct {
	Index           int    `json:"index"`
	AgeRange        string `json:"age_range"`
	PinnacleNumber  int    `json:"pinnacle_number"`
	PinnacleTitle   string `json:"pinnacle_title"`
	PinnacleMeaning string `json:"pinnacle_meaning"`
	ChallengeNumber int    `json:"challenge_number"`
	ChallengeTitle  string `json:"challenge_title"`
	Active          bool   `json:"active"`
}

// NumerologyForecast holds personal cycles, pinnacles, and reused Pythagoras / Destiny Matrix data.
type NumerologyForecast struct {
	LifePath       int                       `json:"life_path"`
	LifePathTitle  string                    `json:"life_path_title"`
	PersonalYear   CycleNumber               `json:"personal_year"`
	PersonalMonth  CycleNumber               `json:"personal_month"`
	PersonalDay    CycleNumber               `json:"personal_day"`
	YearArcana     CycleNumber               `json:"year_arcana"`
	Pinnacles      []PinnacleCycle           `json:"pinnacles"`
	Pythagoras     *domain.PythagorasInfo    `json:"pythagoras,omitempty"`
	DestinyMatrix  *domain.DestinyMatrixInfo `json:"destiny_matrix,omitempty"`
	Summary        string                    `json:"summary"`
}

// BaZiInteraction describes the interaction between a natal BaZi pillar and the target date pillar.
type BaZiInteraction struct {
	Scope        string `json:"scope"`
	NatalPillar  string `json:"natal_pillar"`
	TargetPillar string `json:"target_pillar"`
	Relation     string `json:"relation"`
	Tone         string `json:"tone"` // harmonious, challenging, neutral
	Description  string `json:"description"`
}

// FlyingStarPalace represents one sector of the 3x3 Lo Shu grid.
type FlyingStarPalace struct {
	Row         int    `json:"row"`
	Col         int    `json:"col"`
	Direction   string `json:"direction"`
	PalaceName  string `json:"palace_name"`
	BaseStar    int    `json:"base_star"`
	AnnualStar  int    `json:"annual_star"`
	MonthlyStar int    `json:"monthly_star"`
	StarTitle   string `json:"star_title"`
	Quality     string `json:"quality"` // Благоприятная, Нейтральная, Осторожность
	Advice      string `json:"advice"`
}

// FlyingStarsChart holds the Annual and Monthly Lo Shu Flying Stars grid.
type FlyingStarsChart struct {
	SolarYear         int                `json:"solar_year"`
	AnnualCenterStar  int                `json:"annual_center_star"`
	MonthlyCenterStar int                `json:"monthly_center_star"`
	Palaces           []FlyingStarPalace `json:"palaces"`
	BestDirection     string             `json:"best_direction"`
	CautionDirection  string             `json:"caution_direction"`
	Summary           string             `json:"summary"`
}

// QiMenHourWindow represents a 2-hour Qi Men Dun Jia time window.
type QiMenHourWindow struct {
	TimeRange   string `json:"time_range"`
	Branch      string `json:"branch"`
	Gate        string `json:"gate"`
	Direction   string `json:"direction"`
	Quality     string `json:"quality"` // Благоприятно, Нейтрально, Осторожно
	Description string `json:"description"`
}

// QiMenForecast holds daily and hourly Qi Men Dun Jia directional & gate guidance.
type QiMenForecast struct {
	DunType             string            `json:"dun_type"`
	JuNumber            int               `json:"ju_number"`
	DailyBestDirection  string            `json:"daily_best_direction"`
	DailyBestGate       string            `json:"daily_best_gate"`
	DailyBestMeaning    string            `json:"daily_best_meaning"`
	DailyAvoidDirection string            `json:"daily_avoid_direction"`
	DailyAvoidGate      string            `json:"daily_avoid_gate"`
	HourlyWindows       []QiMenHourWindow `json:"hourly_windows"`
	Summary             string            `json:"summary"`
}

// EasternCyclesForecast holds BaZi interactions, Flying Stars, and Qi Men Dun Jia.
type EasternCyclesForecast struct {
	NatalBaZi    *domain.BaZiInfo  `json:"natal_bazi"`
	TargetBaZi   *domain.BaZiInfo  `json:"target_bazi"`
	Interactions []BaZiInteraction `json:"interactions"`
	FlyingStars  FlyingStarsChart  `json:"flying_stars"`
	QiMen        QiMenForecast     `json:"qi_men"`
	Summary      string            `json:"summary"`
}

// EasternNumerologyForecast is the complete Module B response.
type EasternNumerologyForecast struct {
	BirthDateStr  string                `json:"birth_date"`
	TargetDateStr string                `json:"target_date"`
	Age           int                   `json:"age"`
	Numerology    NumerologyForecast    `json:"numerology"`
	Eastern       EasternCyclesForecast `json:"eastern"`
}

// CalculateEasternNumerology computes personal numerology cycles and Eastern BaZi / Flying Stars / Qi Men forecasts.
func CalculateEasternNumerology(req EasternNumerologyRequest) EasternNumerologyForecast {
	birth := normalizeDate(req.BirthDate, req.LocalBirthDate)
	target := req.TargetDate.UTC()
	if target.IsZero() {
		target = time.Now().UTC()
	}
	targetDateOnly := time.Date(target.Year(), target.Month(), target.Day(), 12, 0, 0, 0, time.UTC)

	age := targetDateOnly.Year() - birth.Year()
	if targetDateOnly.Month() < birth.Month() || (targetDateOnly.Month() == birth.Month() && targetDateOnly.Day() < birth.Day()) {
		age--
	}
	if age < 0 {
		age = 0
	}

	numForecast := buildNumerologyForecast(birth, req.LocalBirthDate, targetDateOnly, req.PersonName, age)
	eastForecast := buildEasternForecast(req.BirthDate, req.LocalBirthDate, req.TimeUnknown, targetDateOnly)

	return EasternNumerologyForecast{
		BirthDateStr:  birth.Format("2006-01-02"),
		TargetDateStr: targetDateOnly.Format("2006-01-02"),
		Age:           age,
		Numerology:    numForecast,
		Eastern:       eastForecast,
	}
}

func normalizeDate(t time.Time, localStr string) time.Time {
	if strings.TrimSpace(localStr) != "" {
		if parsed, err := time.Parse("2006-01-02", strings.TrimSpace(localStr)); err == nil {
			return parsed
		}
	}
	if t.IsZero() {
		return time.Date(1990, 1, 1, 12, 0, 0, 0, time.UTC)
	}
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), u.Hour(), u.Minute(), 0, 0, time.UTC)
}

func sumDecimalDigits(n int) int {
	if n < 0 {
		n = -n
	}
	s := 0
	for n > 0 {
		s += n % 10
		n /= 10
	}
	return s
}

func reduce1to9(n int) int {
	if n < 0 {
		n = -n
	}
	if n == 0 {
		return 9
	}
	for n > 9 {
		n = sumDecimalDigits(n)
	}
	return n
}

func buildNumerologyForecast(birth time.Time, localBirth string, target time.Time, personName string, age int) NumerologyForecast {
	pyth := algorithms.ComputePythagoras(birth, localBirth, personName)
	matrix := algorithms.ComputeDestinyMatrix(birth, localBirth, target)

	bDay := birth.Day()
	bMonth := int(birth.Month())
	bYear := birth.Year()

	tDay := target.Day()
	tMonth := int(target.Month())
	tYear := target.Year()

	pyNum := reduce1to9(sumDecimalDigits(bDay) + sumDecimalDigits(bMonth) + sumDecimalDigits(tYear))
	pmNum := reduce1to9(pyNum + sumDecimalDigits(tMonth))
	pdNum := reduce1to9(pmNum + sumDecimalDigits(tDay))

	arcanaNum := algorithms.Reduce22(algorithms.Reduce22(bDay) + algorithms.Reduce22(bMonth) + algorithms.Reduce22(sumDecimalDigits(tYear)))
	arcana := astro.LookupArcana(arcanaNum)

	lifePath := 1
	if pyth != nil && pyth.LifePath > 0 {
		lifePath = pyth.LifePath
	} else {
		lifePath = reduce1to9(sumDecimalDigits(bDay) + sumDecimalDigits(bMonth) + sumDecimalDigits(bYear))
	}
	lpSimple := reduce1to9(lifePath)

	// 4 Pinnacles & 4 Challenges
	mRed := reduce1to9(bMonth)
	dRed := reduce1to9(bDay)
	yRed := reduce1to9(sumDecimalDigits(bYear))

	p1 := reduce1to9(mRed + dRed)
	p2 := reduce1to9(dRed + yRed)
	p3 := reduce1to9(p1 + p2)
	p4 := reduce1to9(mRed + yRed)

	c1 := int(math.Abs(float64(mRed - dRed)))
	c2 := int(math.Abs(float64(dRed - yRed)))
	c3 := int(math.Abs(float64(c1 - c2)))
	c4 := int(math.Abs(float64(mRed - yRed)))

	end1 := 36 - lpSimple
	end2 := end1 + 9
	end3 := end2 + 9

	pinnacleVals := [4]int{p1, p2, p3, p4}
	challengeVals := [4]int{c1, c2, c3, c4}
	ranges := [4]struct {
		label string
		match bool
	}{
		{label: fmt.Sprintf("0–%d лет", end1), match: age <= end1},
		{label: fmt.Sprintf("%d–%d лет", end1+1, end2), match: age > end1 && age <= end2},
		{label: fmt.Sprintf("%d–%d лет", end2+1, end3), match: age > end2 && age <= end3},
		{label: fmt.Sprintf("%d+ лет", end3+1), match: age > end3},
	}

	pinnacles := make([]PinnacleCycle, 0, 4)
	for i := 0; i < 4; i++ {
		pMeta := cycleMeta1to9(pinnacleVals[i])
		cMeta := challengeMeta0to8(challengeVals[i])
		pinnacles = append(pinnacles, PinnacleCycle{
			Index:           i + 1,
			AgeRange:        ranges[i].label,
			PinnacleNumber:  pinnacleVals[i],
			PinnacleTitle:   pMeta.Title,
			PinnacleMeaning: pMeta.YearTheme,
			ChallengeNumber: challengeVals[i],
			ChallengeTitle:  cMeta,
			Active:          ranges[i].match,
		})
	}

	pyMeta := cycleMeta1to9(pyNum)
	pmMeta := cycleMeta1to9(pmNum)
	pdMeta := cycleMeta1to9(pdNum)

	lpTitle := cycleMeta1to9(lpSimple).Title
	if lifePath == 11 {
		lpTitle = "Мастер-число 11: Интуиция и вдохновение"
	} else if lifePath == 22 {
		lpTitle = "Мастер-число 22: Мастер-строитель"
	}

	summary := fmt.Sprintf(
		"Персональный год %d («%s»), месяц %d («%s»), день %d («%s»). Аркан года — %d %s.",
		pyNum, pyMeta.Title, pmNum, pmMeta.Title, pdNum, pdMeta.Title, arcana.Number, arcana.Name,
	)

	return NumerologyForecast{
		LifePath:      lifePath,
		LifePathTitle: lpTitle,
		PersonalYear: CycleNumber{
			Number:   pyNum,
			Title:    pyMeta.Title,
			Theme:    pyMeta.YearTheme,
			Advice:   pyMeta.Advice,
			Keywords: pyMeta.Keywords,
		},
		PersonalMonth: CycleNumber{
			Number:   pmNum,
			Title:    pmMeta.Title,
			Theme:    pmMeta.MonthTheme,
			Advice:   pmMeta.Advice,
			Keywords: pmMeta.Keywords,
		},
		PersonalDay: CycleNumber{
			Number:   pdNum,
			Title:    pdMeta.Title,
			Theme:    pdMeta.DayTheme,
			Advice:   pdMeta.Advice,
			Keywords: pdMeta.Keywords,
		},
		YearArcana: CycleNumber{
			Number:   arcana.Number,
			Title:    fmt.Sprintf("Аркан %d — %s", arcana.Number, arcana.Name),
			Theme:    arcana.Plus,
			Advice:   arcana.WorkOut,
			Keywords: arcana.Keywords,
		},
		Pinnacles:     pinnacles,
		Pythagoras:    pyth,
		DestinyMatrix: matrix,
		Summary:       summary,
	}
}

type numMeta struct {
	Title      string
	Keywords   string
	YearTheme  string
	MonthTheme string
	DayTheme   string
	Advice     string
}

func cycleMeta1to9(n int) numMeta {
	table := map[int]numMeta{
		1: {
			Title:      "Старт и инициатива",
			Keywords:   "Новые начинания, лидерство, самостоятельность",
			YearTheme:  "Год обновления и закладки фундамента на ближайшие 9 лет. Время смелых решений.",
			MonthTheme: "Месяц запуска новых проектов и личной инициативы.",
			DayTheme:   "День решительных шагов, первых контактов и самостоятельных задач.",
			Advice:     "Берите управление в свои руки и не откладывайте старт важных дел.",
		},
		2: {
			Title:      "Партнёрство и дипломатия",
			Keywords:   "Сотрудничество, терпение, интуиция, баланс",
			YearTheme:  "Год созревания посеянного в 1-м году. Важны союзы, мягкость и внимание к деталям.",
			MonthTheme: "Месяц переговоров, укрепления связей и спокойной настройки.",
			DayTheme:   "День диалога, чуткости и поиска компромиссов без спешки.",
			Advice:     "Действуйте через союзников, прислушивайтесь к интуиции и избегайте конфронтации.",
		},
		3: {
			Title:      "Творчество и общение",
			Keywords:   "Самовыражение, вдохновение, коммуникации, радость",
			YearTheme:  "Год социальной активности, креатива, публичности и расширения круга общения.",
			MonthTheme: "Месяц презентаций, обучения, переписки и лёгких идей.",
			DayTheme:   "День для выступлений, творчества, встреч и позитивного обмена.",
			Advice:     "Делитесь идеями, не распыляйтесь на пустые обещания и поддерживайте вдохновение.",
		},
		4: {
			Title:      "Система и фундамент",
			Keywords:   "Порядок, дисциплина, труд, практичность",
			YearTheme:  "Год планомерной работы, укрепления здоровья, финансов, документов и быта.",
			MonthTheme: "Месяц структурирования, графиков, аудита и доведения начатого до качества.",
			DayTheme:   "День рутины, планирования, наведения порядка и точных расчётов.",
			Advice:     "Опирайтесь на факты, режим и пошаговые планы — дисциплина даст прочный результат.",
		},
		5: {
			Title:      "Перемены и свобода",
			Keywords:   "Движение, адаптация, поездки, новизна",
			YearTheme:  "Год поворотов, смены формата, путешествий и выхода из привычных рамок.",
			MonthTheme: "Месяц динамики, неожиданных предложений и переключения внимания.",
			DayTheme:   "День гибкости, коротких поездок, экспериментов и свежих новостей.",
			Advice:     "Принимайте перемены спокойно и оставляйте пространство для манёвра.",
		},
		6: {
			Title:      "Дом, забота и гармония",
			Keywords:   "Семья, ответственность, красота, поддержка",
			YearTheme:  "Год семьи, отношений, обустройства пространства и зрелой ответственности.",
			MonthTheme: "Месяц заботы о близких, уюта, дизайна и примирения.",
			DayTheme:   "День тёплого общения, семейных дел, эстетики и помощи другим.",
			Advice:     "Уделите внимание близким и собственному комфорту, не забывая о личных границах.",
		},
		7: {
			Title:      "Анализ и глубина",
			Keywords:   "Мудрость, исследование, уединение, стратегия",
			YearTheme:  "Год внутренней работы, обучения, переосмысления целей и глубокой экспертизы.",
			MonthTheme: "Месяц тишины, аналитики, чтения и проверки гипотез.",
			DayTheme:   "День сосредоточенности, изучения деталей и спокойного уединения.",
			Advice:     "Не торопитесь с внешними рывками — ценность дня в осмыслении и точности.",
		},
		8: {
			Title:      "Реализация и ресурсы",
			Keywords:   "Масштаб, финансы, авторитет, результат",
			YearTheme:  "Год материальных плодов, карьерного веса, крупных сделок и управления ресурсами.",
			MonthTheme: "Месяц финансовых решений, деловых амбиций и оценки эффективности.",
			DayTheme:   "День переговоров о деньгах, ответственности и уверенного лидерства.",
			Advice:     "Мыслите масштабно, соблюдайте честный баланс «брать и давать» и фиксируйте договорённости.",
		},
		9: {
			Title:      "Завершение и обновление",
			Keywords:   "Итоги, освобождение, щедрость, мудрость",
			YearTheme:  "Год закрытия старых циклов, подведения итогов и освобождения места для нового.",
			MonthTheme: "Месяц завершения хвостов, прощения и мягкого подведения черты.",
			DayTheme:   "День избавления от лишнего, благотворительности и завершения затянутых дел.",
			Advice:     "Отпускайте отжившее без сожалений и завершайте начатое перед новым стартом.",
		},
	}
	if m, ok := table[n]; ok {
		return m
	}
	return table[1]
}

func challengeMeta0to8(n int) string {
	switch n {
	case 0:
		return "Вызов 0: Свобода выбора — отсутствие жёстких ограничений, важно не терять фокус"
	case 1:
		return "Вызов 1: Уверенность в себе — преодоление сомнений и отстаивание границ"
	case 2:
		return "Вызов 2: Чувствительность — баланс между эмпатией и обидчивостью"
	case 3:
		return "Вызов 3: Самовыражение — преодоление страха критики и распыления"
	case 4:
		return "Вызов 4: Дисциплина — преодоление упрямства и страха рутины"
	case 5:
		return "Вызов 5: Мера в свободе — умение доводить дела до конца среди перемен"
	case 6:
		return "Вызов 6: Ответственность — отказ от гиперопеки и перфекционизма"
	case 7:
		return "Вызов 7: Доверие миру — выход из чрезмерной замкнутости и скепсиса"
	case 8:
		return "Вызов 8: Зрелая сила — гармония между материальным успехом и духовностью"
	default:
		return "Вызов цикла: осознанная работа с энергией числа"
	}
}

func buildEasternForecast(birth time.Time, localBirth string, timeUnknown bool, target time.Time) EasternCyclesForecast {
	if birth.IsZero() {
		birth = time.Date(1990, 1, 1, 12, 0, 0, 0, time.UTC)
	}
	natalBaZi := algorithms.ComputeBaZi(birth, localBirth, timeUnknown)
	targetBaZi := algorithms.ComputeBaZi(target, target.Format("2006-01-02"), false)

	interactions := computeBaZiInteractions(natalBaZi, targetBaZi)
	flyingStars := computeFlyingStars(target)
	qiMen := computeQiMen(target, targetBaZi)

	summary := fmt.Sprintf(
		"Господин Дня: %s. Годовая звезда центра: %d, месячная: %d. Ци Мэнь: %s (расклад %d), лучшее направление дня — %s (%s).",
		natalBaZi.DayMaster,
		flyingStars.AnnualCenterStar,
		flyingStars.MonthlyCenterStar,
		qiMen.DunType,
		qiMen.JuNumber,
		qiMen.DailyBestDirection,
		qiMen.DailyBestGate,
	)

	return EasternCyclesForecast{
		NatalBaZi:    natalBaZi,
		TargetBaZi:   targetBaZi,
		Interactions: interactions,
		FlyingStars:  flyingStars,
		QiMen:        qiMen,
		Summary:      summary,
	}
}

var sixHarmonies = map[string]string{
	"Крыса":    "Бык",
	"Бык":      "Крыса",
	"Тигр":     "Свинья",
	"Свинья":   "Тигр",
	"Кролик":   "Собака",
	"Собака":   "Кролик",
	"Дракон":   "Петух",
	"Петух":    "Дракон",
	"Змея":     "Обезьяна",
	"Обезьяна": "Змея",
	"Лошадь":   "Коза",
	"Коза":     "Лошадь",
}

var sixClashes = map[string]string{
	"Крыса":    "Лошадь",
	"Лошадь":   "Крыса",
	"Бык":      "Коза",
	"Коза":     "Бык",
	"Тигр":     "Обезьяна",
	"Обезьяна": "Тигр",
	"Кролик":   "Петух",
	"Петух":    "Кролик",
	"Дракон":   "Собака",
	"Собака":   "Дракон",
	"Змея":     "Свинья",
	"Свинья":   "Змея",
}

func wuXingGenerates(a, b string) bool {
	gen := map[string]string{
		"Дерево": "Огонь",
		"Огонь":  "Земля",
		"Земля":  "Металл",
		"Металл": "Вода",
		"Вода":   "Дерево",
	}
	return gen[a] == b
}

func wuXingControls(a, b string) bool {
	ctrl := map[string]string{
		"Дерево": "Земля",
		"Земля":  "Вода",
		"Вода":   "Огонь",
		"Огонь":  "Металл",
		"Металл": "Дерево",
	}
	return ctrl[a] == b
}

func computeBaZiInteractions(natal, target *domain.BaZiInfo) []BaZiInteraction {
	if natal == nil || target == nil {
		return nil
	}
	var out []BaZiInteraction
	scopes := []string{"Год", "Месяц", "День"}
	for i := 0; i < 3 && i < len(natal.Pillars) && i < len(target.Pillars); i++ {
		np := natal.Pillars[i]
		tp := target.Pillars[i]

		relation := "Нейтральный обмен стихий"
		tone := "neutral"
		desc := fmt.Sprintf("Стихия приходящего столпа (%s / %s) спокойно взаимодействует с вашим столпом (%s / %s).",
			tp.StemElement, tp.BranchElement, np.StemElement, np.BranchElement)

		if sixHarmonies[np.BranchAnimal] == tp.BranchAnimal {
			relation = "Шесть гармоний (Лю Хэ)"
			tone = "harmonious"
			desc = fmt.Sprintf("Ветви %s и %s образуют союз гармонии — период даёт поддержку, договорённости и мягкий рост.",
				np.BranchAnimal, tp.BranchAnimal)
		} else if sixClashes[np.BranchAnimal] == tp.BranchAnimal {
			relation = "Столкновение ветвей (Лю Чун)"
			tone = "challenging"
			desc = fmt.Sprintf("Ветви %s и %s вступают в столкновение — возможны перемены, проверка планов и потребность в гибкости.",
				np.BranchAnimal, tp.BranchAnimal)
		} else if np.BranchAnimal == tp.BranchAnimal {
			relation = "Резонанс ветви (Фу Инь)"
			tone = "neutral"
			desc = fmt.Sprintf("Повтор ветви %s усиливает темы этого столпа и привлекает внимание к привычным сценариям.", np.BranchAnimal)
		} else if wuXingGenerates(tp.StemElement, natal.DayMasterElement) {
			relation = "Ресурс и поддержка (Порождение)"
			tone = "harmonious"
			desc = fmt.Sprintf("Стихия %s питает ваш Господин Дня (%s), давая силы, идеи и защиту.", tp.StemElement, natal.DayMasterElement)
		} else if wuXingControls(tp.StemElement, natal.DayMasterElement) {
			relation = "Дисциплина и вызов (Контроль)"
			tone = "challenging"
			desc = fmt.Sprintf("Стихия %s контролирует ваш Господин Дня (%s) — время собранности, правил и проверки границ.", tp.StemElement, natal.DayMasterElement)
		} else if tp.StemElement == natal.DayMasterElement {
			relation = "Братство и союзники"
			tone = "harmonious"
			desc = fmt.Sprintf("Стихия %s совпадает с вашим Господином Дня — опора на личную волю и единомышленников.", tp.StemElement)
		}

		out = append(out, BaZiInteraction{
			Scope:        scopes[i],
			NatalPillar:  fmt.Sprintf("%s / %s (%s)", np.Stem, np.Branch, np.BranchAnimal),
			TargetPillar: fmt.Sprintf("%s / %s (%s)", tp.Stem, tp.Branch, tp.BranchAnimal),
			Relation:     relation,
			Tone:         tone,
			Description:  desc,
		})
	}
	return out
}

type loShuSlot struct {
	row        int
	col        int
	direction  string
	palaceName string
	baseStar   int
}

var loShuGridOrder = []loShuSlot{
	{row: 0, col: 0, direction: "ЮВ", palaceName: "Сюнь (Дерево)", baseStar: 4},
	{row: 0, col: 1, direction: "Ю", palaceName: "Ли (Огонь)", baseStar: 9},
	{row: 0, col: 2, direction: "ЮЗ", palaceName: "Кунь (Земля)", baseStar: 2},
	{row: 1, col: 0, direction: "В", palaceName: "Чжэнь (Дерево)", baseStar: 3},
	{row: 1, col: 1, direction: "Центр", palaceName: "Тай Цзи (Земля)", baseStar: 5},
	{row: 1, col: 2, direction: "З", palaceName: "Дуй (Металл)", baseStar: 7},
	{row: 2, col: 0, direction: "СВ", palaceName: "Гэнь (Земля)", baseStar: 8},
	{row: 2, col: 1, direction: "С", palaceName: "Кань (Вода)", baseStar: 1},
	{row: 2, col: 2, direction: "СЗ", palaceName: "Цянь (Металл)", baseStar: 6},
}

func starMeta(star int) (title, quality, advice string) {
	switch star {
	case 1:
		return "1 Белая (Тань Лан — Мудрость и карьера)", "Благоприятная", "Отличный сектор для обучения, переговоров, карьеры и репутации."
	case 2:
		return "2 Чёрная (Цзюй Мэнь — Болезни и накопление)", "Осторожность", "Сектор требует покоя и внимания к здоровью; избегайте шума и ремонта."
	case 3:
		return "3 Нефритовая (Лу Цунь — Споры и импульс)", "Осторожность", "Возможны конфликты и суета; контролируйте эмоции и тон общения."
	case 4:
		return "4 Зелёная (Вэнь Цюй — Знания и романтика)", "Благоприятная", "Поддерживает творчество, учёбу, экзамены и гармоничные отношения."
	case 5:
		return "5 Жёлтая (Лянь Чжэнь — Нестабильность)", "Осторожность", "Не тревожьте сектор активными переменами; сохраняйте спокойствие и порядок."
	case 6:
		return "6 Белая (У Цюй — Авторитет и помощь)", "Благоприятная", "Благоприятно для статуса, дисциплины, наставников и системных дел."
	case 7:
		return "7 Красная (По Цзюнь — Речь и риски)", "Нейтральная", "Хорошо для ораторства и продаж, но будьте аккуратнее с резкими словами."
	case 8:
		return "8 Белая (Цзо Фу — Благосостояние)", "Благоприятная", "Сектор стабильного дохода, труда, недвижимости и надёжного роста."
	case 9:
		return "9 Фиолетовая (Ю Би — Успех и будущее)", "Благоприятная", "Главная звезда процветания 9-го периода: яркость, радость и признание."
	default:
		return "Звезда Ло Шу", "Нейтральная", "Соблюдайте баланс активности и отдыха."
	}
}

func computeFlyingStars(target time.Time) FlyingStarsChart {
	jd := astro.JulianDay(target.UTC())
	sunLon := astro.ComputeTropicalLongitudes(jd)["sun"]

	solarYear := target.Year()
	if (target.Month() == time.January || target.Month() == time.February) && sunLon >= 270.0 && sunLon < 315.0 {
		solarYear--
	}

	// Annual center star: 2024->3, 2025->2, 2026->1, 2027->9
	annualCenter := (11 - (solarYear % 9)) % 9
	if annualCenter == 0 {
		annualCenter = 9
	}

	// Monthly center star based on solar year Earthly Branch & solar month index
	yBranch := ((solarYear-4)%12 + 12) % 12
	monthIdx := int(astro.NormalizeDeg(sunLon-315.0)/30.0) % 12
	var startMonthStar int
	switch yBranch % 3 {
	case 0: // Zi, Mao, Wu, You
		startMonthStar = 8
	case 1: // Chou, Chen, Wei, Xu
		startMonthStar = 5
	default: // Yin, Si, Shen, Hai
		startMonthStar = 2
	}
	monthlyCenter := ((startMonthStar-monthIdx-1)%9 + 9) % 9 + 1

	palaces := make([]FlyingStarPalace, 0, 9)
	bestDir := "Ю"
	cautionDir := "Центр"
	bestFound := false
	cautionFound := false

	for _, slot := range loShuGridOrder {
		offset := (slot.baseStar - 5 + 9) % 9
		annStar := ((annualCenter - 1 + offset) % 9) + 1
		monStar := ((monthlyCenter - 1 + offset) % 9) + 1
		title, qual, adv := starMeta(annStar)

		if (annStar == 9 || annStar == 8 || annStar == 1) && slot.direction != "Центр" && !bestFound {
			bestDir = fmt.Sprintf("%s (звезда %d)", slot.direction, annStar)
			bestFound = true
		}
		if (annStar == 5 || annStar == 2) && !cautionFound {
			cautionDir = fmt.Sprintf("%s (звезда %d)", slot.direction, annStar)
			cautionFound = true
		}

		palaces = append(palaces, FlyingStarPalace{
			Row:         slot.row,
			Col:         slot.col,
			Direction:   slot.direction,
			PalaceName:  slot.palaceName,
			BaseStar:    slot.baseStar,
			AnnualStar:  annStar,
			MonthlyStar: monStar,
			StarTitle:   title,
			Quality:     qual,
			Advice:      adv,
		})
	}

	return FlyingStarsChart{
		SolarYear:         solarYear,
		AnnualCenterStar:  annualCenter,
		MonthlyCenterStar: monthlyCenter,
		Palaces:           palaces,
		BestDirection:     bestDir,
		CautionDirection:  cautionDir,
		Summary:           fmt.Sprintf("Солнечный год %d: годовая звезда центра %d, месячная %d. Активный сектор: %s; осторожность: %s.", solarYear, annualCenter, monthlyCenter, bestDir, cautionDir),
	}
}

type qiMenGateSpec struct {
	name    string
	quality string
	meaning string
}

var qiMenGates = [8]qiMenGateSpec{
	{name: "Отдых (Сю Мэнь)", quality: "Благоприятно", meaning: "Восстановление, доверительные переговоры, поддержка влиятельных людей."},
	{name: "Жизнь (Шэн Мэнь)", quality: "Благоприятно", meaning: "Финансовый рост, прибыль, инвестиции, здоровье и созидание."},
	{name: "Ранение (Шан Мэнь)", quality: "Осторожно", meaning: "Активность, спорт, конкуренция, но высокий риск споров и травм."},
	{name: "Преграда (Ду Мэнь)", quality: "Нейтрально", meaning: "Защита, скрытность, техническая работа, уединение."},
	{name: "Сцена (Цзин Мэнь)", quality: "Нейтрально", meaning: "Презентации, документы, реклама и яркое проявление."},
	{name: "Смерть (Сы Мэнь)", quality: "Осторожно", meaning: "Застой, завершение старого; не подходит для новых начинаний."},
	{name: "Шок (Цзин Мэнь)", quality: "Осторожно", meaning: "Тревога, проверки, дебаты; требует выдержки и осторожности."},
	{name: "Открытие (Кай Мэнь)", quality: "Благоприятно", meaning: "Старт проектов, карьера, поездки, открытие новых возможностей."},
}

var compassOrder = [8]string{"С", "СВ", "В", "ЮВ", "Ю", "ЮЗ", "З", "СЗ"}

var shiChenWindows = [8]struct {
	timeRange string
	branch    string
}{
	{timeRange: "07:00–09:00", branch: "Дракон (Чэнь)"},
	{timeRange: "09:00–11:00", branch: "Змея (Сы)"},
	{timeRange: "11:00–13:00", branch: "Лошадь (У)"},
	{timeRange: "13:00–15:00", branch: "Коза (Вэй)"},
	{timeRange: "15:00–17:00", branch: "Обезьяна (Шэнь)"},
	{timeRange: "17:00–19:00", branch: "Петух (Ю)"},
	{timeRange: "19:00–21:00", branch: "Собака (Сюй)"},
	{timeRange: "21:00–23:00", branch: "Свинья (Хай)"},
}

func computeQiMen(target time.Time, targetBaZi *domain.BaZiInfo) QiMenForecast {
	jd := astro.JulianDay(target.UTC())
	sunLon := astro.ComputeTropicalLongitudes(jd)["sun"]

	// Yang Dun: Winter Solstice (270°) to Summer Solstice (90°)
	isYang := sunLon >= 270.0 || sunLon < 90.0
	dunType := "Ян Дунь (Восходящая энергия)"
	if !isYang {
		dunType = "Инь Дунь (Нисходящая энергия)"
	}

	jdn := int(math.Floor(jd + 0.5))
	solarTermIdx := int(astro.NormalizeDeg(sunLon-270.0)/15.0) % 24
	juNumber := ((solarTermIdx + (jdn % 3)) % 9) + 1

	dayShift := ((jdn + juNumber) % 8 + 8) % 8

	// Find where Живая/Открытие/Отдых and Смерть land for the day
	var bestDir, bestGate, bestMeaning string
	var avoidDir, avoidGate string
	for i := 0; i < 8; i++ {
		var gateIdx int
		if isYang {
			gateIdx = (i - dayShift + 8) % 8
		} else {
			gateIdx = (i + dayShift) % 8
		}
		g := qiMenGates[gateIdx]
		if g.name == "Жизнь (Шэн Мэнь)" || (bestDir == "" && g.quality == "Благоприятно") {
			bestDir = compassOrder[i]
			bestGate = g.name
			bestMeaning = g.meaning
		}
		if g.name == "Смерть (Сы Мэнь)" || (avoidDir == "" && g.quality == "Осторожно") {
			avoidDir = compassOrder[i]
			avoidGate = g.name
		}
	}

	windows := make([]QiMenHourWindow, 0, len(shiChenWindows))
	for idx, w := range shiChenWindows {
		hourShift := (dayShift + idx) % 8
		var gateIdx int
		if isYang {
			gateIdx = (idx + hourShift) % 8
		} else {
			gateIdx = (idx - hourShift + 8) % 8
		}
		// Pick an auspicious gate direction for that hour window if possible, else show the active palace
		bestHourDirIdx := 0
		bestHourGate := qiMenGates[gateIdx]
		for p := 0; p < 8; p++ {
			candIdx := (p + hourShift) % 8
			if !isYang {
				candIdx = (p - hourShift + 8) % 8
			}
			if qiMenGates[candIdx].name == "Жизнь (Шэн Мэнь)" || qiMenGates[candIdx].name == "Открытие (Кай Мэнь)" {
				bestHourDirIdx = p
				bestHourGate = qiMenGates[candIdx]
				break
			}
		}

		windows = append(windows, QiMenHourWindow{
			TimeRange:   w.timeRange,
			Branch:      w.branch,
			Gate:        bestHourGate.name,
			Direction:   compassOrder[bestHourDirIdx],
			Quality:     bestHourGate.quality,
			Description: bestHourGate.meaning,
		})
	}

	dayPillarStr := ""
	if targetBaZi != nil && len(targetBaZi.Pillars) >= 3 {
		dayPillarStr = targetBaZi.Pillars[2].Stem + " / " + targetBaZi.Pillars[2].Branch
	}

	summary := fmt.Sprintf(
		"%s, расклад %d (столп дня: %s). Лучшее направление дня — %s (%s); избегать — %s (%s).",
		dunType, juNumber, dayPillarStr, bestDir, bestGate, avoidDir, avoidGate,
	)

	return QiMenForecast{
		DunType:             dunType,
		JuNumber:            juNumber,
		DailyBestDirection:  bestDir,
		DailyBestGate:       bestGate,
		DailyBestMeaning:    bestMeaning,
		DailyAvoidDirection: avoidDir,
		DailyAvoidGate:      avoidGate,
		HourlyWindows:       windows,
		Summary:             summary,
	}
}
