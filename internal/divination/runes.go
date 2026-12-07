package divination

import (
	"fmt"
	"strings"
	"time"
)

type runeSpec struct {
	ID         string
	Name       string
	Symbol     string
	Aett       string
	Element    string
	Number     int
	CanReverse bool
	Keywords   string
	Upright    string
	Reversed   string
	Advice     string
}

var runeSpreads = []SpreadOption{
	{ID: "odin", System: "runes", Name: "Руна Одина (1 руна)", Count: 1, Description: "Прямой и ёмкий символ момента: суть ситуации и главный совет."},
	{ID: "norns", System: "runes", Name: "Три Норны: Урд — Верданди — Скульд (3 руны)", Count: 3, Description: "Корни прошлого (Урд), происходящее сейчас (Верданди) и грядущая развязка (Скульд)."},
	{ID: "thor_hammer", System: "runes", Name: "Рунический крест / Молот Тора (5 рун)", Count: 5, Description: "Суть вопроса, истоки, преграда, скрытый ресурс и итог."},
	{ID: "nine_worlds", System: "runes", Name: "Девять миров Иггдрасиля (9 рун)", Count: 9, Description: "Полная картина жизненного этапа, скрытых влияний и итогового вектора."},
}

var runePositions = map[string][]spreadPos{
	"odin": {
		{Name: "Руна Одина", Meaning: "Главный знак и ключ к ситуации."},
	},
	"norns": {
		{Name: "Урд (Прошлое)", Meaning: "Что заложило фундамент нынешней ситуации."},
		{Name: "Верданди (Настоящее)", Meaning: "Главный процесс, разворачивающийся прямо сейчас."},
		{Name: "Скульд (Будущее)", Meaning: "К чему всё закономерно движется."},
	},
	"thor_hammer": {
		{Name: "1. Суть вопроса", Meaning: "Ядро ситуации."},
		{Name: "2. Прошлое", Meaning: "Причина и исток."},
		{Name: "3. Преграда", Meaning: "Что тормозит или требует преодоления."},
		{Name: "4. Помощь / Ресурс", Meaning: "На что можно опереться."},
		{Name: "5. Итог", Meaning: "Результат при активном действии."},
	},
	"nine_worlds": {
		{Name: "1. Асгард (Высший смысл)", Meaning: "Духовный урок и идеал."},
		{Name: "2. Ванахейм (Ресурсы и гармония)", Meaning: "Плодородие, деньги и чувства."},
		{Name: "3. Альвхейм (Вдохновение)", Meaning: "Светлые идеи и озарения."},
		{Name: "4. Мидгард (Вы сейчас)", Meaning: "Текущая реальность и действия."},
		{Name: "5. Йотунхейм (Вызов)", Meaning: "Внешнее сопротивление и дикая сила."},
		{Name: "6. Муспельхейм (Искра)", Meaning: "Энергия прорыва и страсть."},
		{Name: "7. Нифльхейм (Туман)", Meaning: "Скрытые сомнения и холод."},
		{Name: "8. Свартальвхейм (Мастерство)", Meaning: "Ремесло, труд и детали."},
		{Name: "9. Хельхейм (Итог и трансформация)", Meaning: "Завершение и глубинный результат."},
	},
}

// ElderFuthark lists all 24 Elder Futhark runes across 3 Aetts.
var ElderFuthark = []runeSpec{
	// 1st Aett (Freya)
	{ID: "fehu", Name: "Феху (Fehu)", Symbol: "ᚠ", Aett: "Атт Фрейра", Element: "Огонь", Number: 1, CanReverse: true, Keywords: "богатство, ресурс, старт", Upright: "Приток ресурсов, удачное начало дела, материальная отдача и рост достатка.", Reversed: "Потеря ресурса, задержки выплат или неразумные траты.", Advice: "Распоряжайтесь ресурсом бережно и пускайте его в оборот."},
	{ID: "uruz", Name: "Уруз (Uruz)", Symbol: "ᚢ", Aett: "Атт Фрейра", Element: "Земля", Number: 2, CanReverse: true, Keywords: "сила, здоровье, прорыв", Upright: "Мощный запас жизненной силы, решительность и преодоление преград.", Reversed: "Усталость, упущенный момент или приложение силы не в том направлении.", Advice: "Берегите физический тонус и действуйте смело."},
	{ID: "thurisaz", Name: "Турисаз (Thurisaz)", Symbol: "ᚦ", Aett: "Атт Фрейра", Element: "Огонь", Number: 3, CanReverse: true, Keywords: "шип, защита, порог", Upright: "Необходимость защитить границы, расчистить путь и принять твёрдое решение.", Reversed: "Опасность поспешности, конфликтность или внутреннее сопротивление.", Advice: "Не рубите сплеча — продумайте шаг перед прорывом."},
	{ID: "ansuz", Name: "Ансуз (Ansuz)", Symbol: "ᚨ", Aett: "Атт Фрейра", Element: "Воздух", Number: 4, CanReverse: true, Keywords: "слово, весть, мудрость", Upright: "Важное известие, мудрый совет, удачные переговоры и ясность мысли.", Reversed: "Недосказанность, пустые разговоры, искажённая информация.", Advice: "Слушайте внимательно и формулируйте мысли предельно ясно."},
	{ID: "raidho", Name: "Райдо (Raidho)", Symbol: "ᚱ", Aett: "Атт Фрейра", Element: "Воздух", Number: 5, CanReverse: true, Keywords: "путь, дорога, ритм", Upright: "Движение, поездка, верный ритм событий и согласованный путь.", Reversed: "Задержка в дороге, сбой плана или отклонение от верного курса.", Advice: "Двигайтесь в своём ритме и сверьте маршрут."},
	{ID: "kenaz", Name: "Кеназ (Kenaz)", Symbol: "ᚲ", Aett: "Атт Фрейра", Element: "Огонь", Number: 6, CanReverse: true, Keywords: "факел, озарение, мастерство", Upright: "Прояснение ситуации, творческий огонь, талант и раскрытие истины.", Reversed: "Потеря вдохновения, неясность или угасание интереса.", Advice: "Зажгите интерес и оттачивайте мастерство."},
	{ID: "gebo", Name: "Гебо (Gebo)", Symbol: "ᚷ", Aett: "Атт Фрейра", Element: "Воздух", Number: 7, CanReverse: false, Keywords: "дар, союз, равновесие", Upright: "Гармоничное партнёрство, равноценный обмен, подарок судьбы и согласие.", Advice: "Соблюдайте баланс «брать и давать» в любом союзе."},
	{ID: "wunjo", Name: "Вуньо (Wunjo)", Symbol: "ᚹ", Aett: "Атт Фрейра", Element: "Земля", Number: 8, CanReverse: true, Keywords: "радость, свет, гармония", Upright: "Радостный исход, согласие в коллективе или семье, светлая полоса.", Reversed: "Разочарование, усталость от ожиданий, временная хандра.", Advice: "Цените простые радости и берегите тёплые связи."},

	// 2nd Aett (Heimdall)
	{ID: "hagalaz", Name: "Хагалаз (Hagalaz)", Symbol: "ᚺ", Aett: "Атт Хеймдалля", Element: "Вода", Number: 9, CanReverse: false, Keywords: "град, очищение, стихия", Upright: "Резкая внешняя перемена, разрушающая застой и расчищающая пространство для нового.", Advice: "Не сопротивляйтесь буре — она убирает лишнее."},
	{ID: "nauthiz", Name: "Наутиз (Nauthiz)", Symbol: "ᚾ", Aett: "Атт Хеймдалля", Element: "Огонь", Number: 10, CanReverse: false, Keywords: "нужда, выдержка, урок", Upright: "Испытание терпения, ограничение ресурсов ради концентрации на главном.", Advice: "Соберите волю, сократите лишнее и проявите выдержку."},
	{ID: "isa", Name: "Иса (Isa)", Symbol: "ᛁ", Aett: "Атт Хеймдалля", Element: "Вода", Number: 11, CanReverse: false, Keywords: "лёд, пауза, заморозка", Upright: "Временная остановка дел: сейчас время сохранять покой, а не форсировать события.", Advice: "Возьмите паузу и дайте ситуации отстояться."},
	{ID: "jera", Name: "Йера (Jera)", Symbol: "ᛃ", Aett: "Атт Хеймдалля", Element: "Земля", Number: 12, CanReverse: false, Keywords: "урожай, цикл, год", Upright: "Заслуженный урожай за прежние усилия; процесс созревает в свой естественный срок.", Advice: "Работайте ритмично и доверьтесь естественному циклу."},
	{ID: "eihwaz", Name: "Эйваз (Eihwaz)", Symbol: "ᛇ", Aett: "Атт Хеймдалля", Element: "Земля", Number: 13, CanReverse: false, Keywords: "тис, стержень, защита", Upright: "Глубокая внутренняя опора, защита в испытании и переход на новый уровень.", Advice: "Сохраняйте внутренний стержень, что бы ни происходило вокруг."},
	{ID: "perthro", Name: "Перто (Perthro)", Symbol: "ᛈ", Aett: "Атт Хеймдалля", Element: "Вода", Number: 14, CanReverse: true, Keywords: "тайна, жребий, судьба", Upright: "Раскрытие тайны, неожиданный поворот судьбы, интуитивная находка.", Reversed: "Скрытые препятствия, непредсказуемость, лучше не рисковать вслепую.", Advice: "Доверьтесь интуиции и примите элемент тайны."},
	{ID: "algiz", Name: "Альгиз (Algiz)", Symbol: "ᛉ", Aett: "Атт Хеймдалля", Element: "Воздух", Number: 15, CanReverse: true, Keywords: "защита, щит, чутье", Upright: "Надёжная защита, предупреждение об опасности и поддержка свыше.", Reversed: "Ослабленные границы, уязвимость и невнимательность к знакам.", Advice: "Укрепите личные границы и прислушайтесь к предчувствию."},
	{ID: "sowilo", Name: "Соулу (Sowilo)", Symbol: "ᛊ", Aett: "Атт Хеймдалля", Element: "Огонь", Number: 16, CanReverse: false, Keywords: "солнце, победа, ясность", Upright: "Ясный успех, прилив энергии, здоровье и освещение любых сомнений.", Advice: "Светите уверенно и воплощайте задуманное."},

	// 3rd Aett (Tyr)
	{ID: "tiwaz", Name: "Тейваз (Tiwaz)", Symbol: "ᛏ", Aett: "Атт Тюра", Element: "Воздух", Number: 17, CanReverse: true, Keywords: "честь, победа, вектор", Upright: "Справедливая победа, мужество, чёткий курс и верность принципам.", Reversed: "Нехватка решимости, потеря цели или борьба не по правилам.", Advice: "Держите слово и идите прямо к цели."},
	{ID: "berkano", Name: "Беркана (Berkano)", Symbol: "ᛒ", Aett: "Атт Тюра", Element: "Земля", Number: 18, CanReverse: true, Keywords: "рост, забота, семья", Upright: "Мягкий рост, рождение нового проекта, обновление, семейное тепло и исцеление.", Reversed: "Задержка роста, семейные хлопоты или нехватка заботы о себе.", Advice: "Взращивайте новое бережно и терпеливо."},
	{ID: "ehwaz", Name: "Эваз (Ehwaz)", Symbol: "ᛖ", Aett: "Атт Тюра", Element: "Земля", Number: 19, CanReverse: true, Keywords: "движение, доверие, партнёр", Upright: "Синхронное движение вперёд, верный соратник, переезд и быстрый прогресс.", Reversed: "Расхождение темпов с партнёром, временная остановка.", Advice: "Двигайтесь в тандеме и доверяйте союзникам."},
	{ID: "mannaz", Name: "Манназ (Mannaz)", Symbol: "ᛗ", Aett: "Атт Тюра", Element: "Воздух", Number: 20, CanReverse: true, Keywords: "человек, социум, разум", Upright: "Поддержка людей, ясность ума, самопознание и конструктивное сотрудничество.", Reversed: "Изоляция, эгоцентризм или недопонимание в окружении.", Advice: "Опирайтесь на разум и здоровое сотрудничество."},
	{ID: "laguz", Name: "Лагуз (Laguz)", Symbol: "ᛚ", Aett: "Атт Тюра", Element: "Вода", Number: 21, CanReverse: true, Keywords: "поток, интуиция, гибкость", Upright: "Жизненный поток, тонкая интуиция, творчество и мягкое огибание преград.", Reversed: "Растерянность, страх глубины, попытка плыть против течения.", Advice: "Будьте гибки, как вода, и доверяйте чутью."},
	{ID: "ingwaz", Name: "Ингуз (Ingwaz)", Symbol: "ᛜ", Aett: "Атт Тюра", Element: "Земля", Number: 22, CanReverse: false, Keywords: "семя, завершение, плод", Upright: "Накопленная энергия готова дать плод: завершение старого и уверенный переход дальше.", Advice: "Доведите цикл до конца — результат уже созрел."},
	{ID: "dagaz", Name: "Дагаз (Dagaz)", Symbol: "ᛞ", Aett: "Атт Тюра", Element: "Огонь", Number: 23, CanReverse: false, Keywords: "рассвет, прорыв, преображение", Upright: "Момент рассвета и качественного прорыва, когда старые сомнения сменяются ясностью.", Advice: "Приветствуйте новый день и смело меняйте масштаб."},
	{ID: "othala", Name: "Одал (Othala)", Symbol: "ᛟ", Aett: "Атт Тюра", Element: "Земля", Number: 24, CanReverse: true, Keywords: "род, дом, наследие", Upright: "Укрепление дома, семьи, собственности, опора на традиции и опыт предков.", Reversed: "Разлад в семье, устаревшие привычки или вопросы с недвижимостью.", Advice: "Цените свои корни и создавайте надёжный тыл."},
}

var wyrdRune = runeSpec{
	ID: "wyrd", Name: "Вирд (Пустая руна Одина)", Symbol: "☐", Aett: "Вне аттов", Element: "Эфир", Number: 0, CanReverse: false,
	Keywords: "непознанное, судьба, доверие",
	Upright:  "Ситуация ещё не определена окончательно и находится в руках Высшего замысла; многое зависит от вашего свободного выбора.",
	Advice:   "Примите неизвестность с доверием и не форсируйте ответ.",
}

func castRunes(req DivinationRequest, now time.Time, sky SkyBackdrop, rng rngSource) (DivinationResult, error) {
	spreadID := req.Spread
	if spreadID == "" {
		spreadID = "norns"
	}
	var spreadOpt SpreadOption
	found := false
	for _, sp := range runeSpreads {
		if sp.ID == spreadID {
			spreadOpt = sp
			found = true
			break
		}
	}
	if !found {
		return DivinationResult{}, fmt.Errorf("неизвестный рунический расклад: %s", spreadID)
	}

	bag := make([]runeSpec, 0, len(ElderFuthark)+1)
	bag = append(bag, ElderFuthark...)
	if req.IncludeWyrd {
		bag = append(bag, wyrdRune)
	}
	for i := len(bag) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		bag[i], bag[j] = bag[j], bag[i]
	}

	positions := runePositions[spreadOpt.ID]
	items := make([]DivinationCard, 0, spreadOpt.Count)
	elemBal := map[string]int{}

	for i := 0; i < spreadOpt.Count; i++ {
		r := bag[i]
		rev := req.AllowReversed && r.CanReverse && rng.Intn(4) == 0
		meaning := r.Upright
		if rev && r.Reversed != "" {
			meaning = r.Reversed
		}
		if r.Element != "" {
			elemBal[r.Element]++
		}
		pos := positions[i]
		items = append(items, DivinationCard{
			Position:        i + 1,
			PositionName:    pos.Name,
			PositionMeaning: pos.Meaning,
			ID:              r.ID,
			Name:            r.Name,
			Symbol:          r.Symbol,
			Subtitle:        r.Aett,
			Element:         r.Element,
			Number:          r.Number,
			Reversed:        rev,
			CanReverse:      r.CanReverse,
			Keywords:        r.Keywords,
			Meaning:         meaning,
			Advice:          r.Advice,
		})
	}

	// Supportive 3-rune formula based on dominant element
	formula := "ᚠ Феху — ᛊ Соулу — ᛟ Одал (Привлечение ресурса, ясность и закрепление результата)"
	if elemBal["Вода"] > elemBal["Огонь"] && elemBal["Вода"] >= elemBal["Земля"] {
		formula = "ᚲ Кеназ — ᛚ Лагуз — ᛉ Альгиз (Ясность в потоке, интуиция и защита)"
	} else if elemBal["Воздух"] > elemBal["Огонь"] && elemBal["Воздух"] >= elemBal["Земля"] {
		formula = "ᚨ Ансуз — ᚷ Гебо — ᛞ Дагаз (Ясное слово, верное партнёрство и рассвет)"
	}

	var names []string
	for _, it := range items {
		lbl := it.Symbol + " " + it.Name
		if it.Reversed {
			lbl += " (перев.)"
		}
		names = append(names, lbl)
	}
	synthesis := fmt.Sprintf("Вытянуты руны (%d): %s. Поддерживающая руническая формула: %s.",
		len(items), strings.Join(names, ", "), formula)

	return DivinationResult{
		System:         "runes",
		SystemName:     "Скандинавские руны (Старший Футарк)",
		Spread:         spreadOpt.ID,
		SpreadName:     spreadOpt.Name,
		Mode:           req.Mode,
		Question:       req.Question,
		CreatedAt:      now,
		Sky:            sky,
		Items:          items,
		RuneFormula:    formula,
		ElementBalance: elemBal,
		Synthesis:      synthesis,
	}, nil
}
