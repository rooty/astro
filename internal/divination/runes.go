package divination

import (
	"fmt"
	"html"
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

// SlavicRunes lists 18 Slavic Vendic runes.
var SlavicRunes = []runeSpec{
	{ID: "mir", Name: "Мир (Белобог)", Symbol: "Ψ", Aett: "Славянские руны", Element: "Воздух", Number: 1, CanReverse: true, Keywords: "свет, лад, защита рода", Upright: "Гармония, покровительство высших сил, мирное решение и защита семьи.", Reversed: "Внутренний разлад, нехватка покоя.", Advice: "Берегите лад внутри и вокруг себя."},
	{ID: "chernobog", Name: "Чернобог", Symbol: "ᛉ", Aett: "Славянские руны", Element: "Земля", Number: 2, CanReverse: false, Keywords: "слом старого, тень, обновление", Upright: "Разрушение отживших связей или иллюзий, расчищающее путь новому.", Advice: "Отпустите то, что больше не работает."},
	{ID: "alatyr", Name: "Алатырь", Symbol: "Ж", Aett: "Славянские руны", Element: "Земля", Number: 3, CanReverse: false, Keywords: "центр, камень-основа, баланс", Upright: "Точка равновесия и фундаментальный порядок вещей.", Advice: "Опирайтесь на центр и вечные ценности."},
	{ID: "raduga", Name: "Радуга", Symbol: "ᚱ", Aett: "Славянские руны", Element: "Огонь", Number: 4, CanReverse: false, Keywords: "дорога, радость, путь к цели", Upright: "Лёгкая дорога, удачная поездка, вдохновение в пути.", Advice: "Начинайте движение — дорога открыта."},
	{ID: "nuzhda", Name: "Нужда", Symbol: "ᚾ", Aett: "Славянские руны", Element: "Земля", Number: 5, CanReverse: false, Keywords: "предел, дисциплина, фокус", Upright: "Необходимость отсечь лишнее и сосредоточиться на самом важном.", Advice: "Примите разумные ограничения ради главного результата."},
	{ID: "krada", Name: "Крада", Symbol: "ᚲ", Aett: "Славянские руны", Element: "Огонь", Number: 6, CanReverse: false, Keywords: "огонь очищения, намерение", Upright: "Очищение помыслов и воплощение ясного намерения в реальность.", Advice: "Оставьте сомнения и действуйте искренне."},
	{ID: "treba", Name: "Треба", Symbol: "ᛏ", Aett: "Славянские руны", Element: "Огонь", Number: 7, CanReverse: false, Keywords: "жертва, твёрдость, победа", Upright: "Победа духа через осознанный вклад и верность делу.", Advice: "Будьте готовы вложить силы в то, что действительно важно."},
	{ID: "sila", Name: "Сила", Symbol: "ᛊ", Aett: "Славянские руны", Element: "Огонь", Number: 8, CanReverse: false, Keywords: "мощь, воля, триумф", Upright: "Победа, полнота энергии, здоровье и уверенный прорыв.", Advice: "Действуйте смело, ваша воля сейчас крепка."},
	{ID: "veter", Name: "Ветер", Symbol: "ᚹ", Aett: "Славянские руны", Element: "Воздух", Number: 9, CanReverse: true, Keywords: "дух, творчество, весть", Upright: "Свежий ветер перемен, вдохновение и важная новость.", Reversed: "Суета, распыление внимания.", Advice: "Ловите поток идей, но не теряйте ориентир."},
	{ID: "bereginya", Name: "Берегиня", Symbol: "ᛒ", Aett: "Славянские руны", Element: "Вода", Number: 10, CanReverse: false, Keywords: "материнство, забота, защита", Upright: "Плодородие, мягкая защита дома и бережный рост.", Advice: "Позаботьтесь о себе, близких и своём пространстве."},
	{ID: "ud", Name: "Уд", Symbol: "ᚢ", Aett: "Славянские руны", Element: "Огонь", Number: 11, CanReverse: false, Keywords: "страсть, созидание, импульс", Upright: "Мощный творческий и жизненный импульс, притяжение.", Advice: "Направьте страсть в созидательное русло."},
	{ID: "lelya", Name: "Леля", Symbol: "ᛚ", Aett: "Славянские руны", Element: "Вода", Number: 12, CanReverse: false, Keywords: "весна, любовь, поток", Upright: "Обновление чувств, нежность, интуитивная радость.", Advice: "Откройте сердце лёгкости и живому чувству."},
	{ID: "rok", Name: "Рок", Symbol: "ᛜ", Aett: "Славянские руны", Element: "Эфир", Number: 13, CanReverse: false, Keywords: "судьба, тайна, неизбежность", Upright: "Глубинный поворот судьбы, который нужно принять с доверием.", Advice: "Не спорьте с ходом времени — наблюдайте знаки."},
	{ID: "opora", Name: "Опора", Symbol: "ᛟ", Aett: "Славянские руны", Element: "Земля", Number: 14, CanReverse: false, Keywords: "род, фундамент, предки", Upright: "Надёжная поддержка семьи, традиций и накопленного опыта.", Advice: "Укрепляйте корни и опирайтесь на проверенных людей."},
	{ID: "dazhdbog", Name: "Даждьбог", Symbol: "ᛞ", Aett: "Славянские руны", Element: "Огонь", Number: 15, CanReverse: false, Keywords: "благо, дар, процветание", Upright: "Щедрый урожай, благополучие, успешное завершение сделки.", Advice: "Принимайте дары с благодарностью и делитесь теплом."},
	{ID: "perun", Name: "Перун", Symbol: "ᚦ", Aett: "Славянские руны", Element: "Огонь", Number: 16, CanReverse: false, Keywords: "молния, закон, защита", Upright: "Решительная защита правды, быстрый прорыв и наведение порядка.", Advice: "Отстаивайте честную позицию твёрдо и прямо."},
	{ID: "est", Name: "Есть", Symbol: "ᛖ", Aett: "Славянские руны", Element: "Вода", Number: 17, CanReverse: false, Keywords: "жизнь, рост, течение", Upright: "Естественное движение жизни, здоровье и плавное развитие.", Advice: "Продолжайте идти шаг за шагом — всё идёт своим чередом."},
	{ID: "istok", Name: "Исток", Symbol: "ᛁ", Aett: "Славянские руны", Element: "Вода", Number: 18, CanReverse: false, Keywords: "тишина, начало, кристаллизация", Upright: "Глубокая пауза перед новым циклом, накопление ясности.", Advice: "Сохраняйте тишину, чтобы услышать верный импульс."},
}

// OghamRunes lists 20 Celtic Ogham tree letters.
var OghamRunes = []runeSpec{
	{ID: "beith", Name: "Бейт (Берёза)", Symbol: "ᚁ", Aett: "Огам · 1 атт", Element: "Воздух", Number: 1, Keywords: "начало, очищение, обновление", Upright: "Чистый старт, освобождение от прошлого, свежая энергия.", Advice: "Начинайте с лёгким сердцем."},
	{ID: "luis", Name: "Луис (Рябина)", Symbol: "ᚂ", Aett: "Огам · 1 атт", Element: "Огонь", Number: 2, Keywords: "защита, проницательность", Upright: "Оберег от иллюзий и тонкое распознавание чужих намерений.", Advice: "Слушайте интуицию и берегите границы."},
	{ID: "fearn", Name: "Ферн (Ольха)", Symbol: "ᚃ", Aett: "Огам · 1 атт", Element: "Вода", Number: 3, Keywords: "стойкость, мост, смелость", Upright: "Надёжная опора на зыбкой почве, решимость в испытании.", Advice: "Смело переходите через порог."},
	{ID: "saille", Name: "Сайлле (Ива)", Symbol: "ᚄ", Aett: "Огам · 1 атт", Element: "Вода", Number: 4, Keywords: "гибкость, луна, чувства", Upright: "Глубокая интуиция, гибкое прохождение кризиса, сны.", Advice: "Не ломайтесь — гнитесь как ива."},
	{ID: "nion", Name: "Нион (Ясень)", Symbol: "ᚅ", Aett: "Огам · 1 атт", Element: "Воздух", Number: 5, Keywords: "связь миров, масштаб", Upright: "Широкое видение причинно-следственных связей.", Advice: "Смотрите на ситуацию сверху, целиком."},
	{ID: "huath", Name: "Уат (Боярышник)", Symbol: "ᚆ", Aett: "Огам · 2 атт", Element: "Земля", Number: 6, Keywords: "пауза, защита, терпение", Upright: "Пора притормозить, укрепить границы и не спешить.", Advice: "Подождите, пока туман рассеется."},
	{ID: "duir", Name: "Дуир (Дуб)", Symbol: "ᚇ", Aett: "Огам · 2 атт", Element: "Земля", Number: 7, Keywords: "сила, врата, авторитет", Upright: "Мощь, открытые двери, крепкое здоровье и зрелое лидерство.", Advice: "Опирайтесь на свою силу и входите в открытые врата."},
	{ID: "tinne", Name: "Тинне (Падуб)", Symbol: "ᚈ", Aett: "Огам · 2 атт", Element: "Огонь", Number: 8, Keywords: "воин, защита, баланс сил", Upright: "Готовность защищать важное и справедливый отпор.", Advice: "Действуйте смело, но без лишней агрессии."},
	{ID: "coll", Name: "Колл (Орешник)", Symbol: "ᚉ", Aett: "Огам · 2 атт", Element: "Воздух", Number: 9, Keywords: "мудрость, озарение, наука", Upright: "Внезапная идея, мастерство, плод долгого изучения.", Advice: "Записывайте инсайты и применяйте знания."},
	{ID: "quert", Name: "Кверт (Яблоня)", Symbol: "ᚊ", Aett: "Огам · 2 атт", Element: "Вода", Number: 10, Keywords: "красота, выбор, исцеление", Upright: "Гармония, эстетика, сердечный выбор и восстановление.", Advice: "Выберите то, что приносит радость душе."},
	{ID: "muin", Name: "Муин (Виноградная лоза)", Symbol: "ᚋ", Aett: "Огам · 3 атт", Element: "Земля", Number: 11, Keywords: "урожай, правда, экстаз", Upright: "Итоги созрели, правда выходит наружу, празднование.", Advice: "Будьте искренни и пожинайте плоды."},
	{ID: "gort", Name: "Горт (Плющ)", Symbol: "ᚌ", Aett: "Огам · 3 атт", Element: "Земля", Number: 12, Keywords: "спираль, упорство, рост", Upright: "Постепенный, но неуклонный подъём шаг за шагом.", Advice: "Не бросайте начатое на полпути."},
	{ID: "ngetal", Name: "Нгетал (Тростник)", Symbol: "ᚍ", Aett: "Огам · 3 атт", Element: "Вода", Number: 13, Keywords: "прямой путь, исцеление", Upright: "Восстановление порядка, прямой выстрел в цель.", Advice: "Уберите лишние петли и идите прямо."},
	{ID: "straif", Name: "Страйф (Тёрн)", Symbol: "ᚎ", Aett: "Огам · 3 атт", Element: "Огонь", Number: 14, Keywords: "испытание, судьба, закалка", Upright: "Необходимый кризис, закаляющий характер.", Advice: "Примите вызов с достоинством."},
	{ID: "ruis", Name: "Руис (Бузина)", Symbol: "ᚏ", Aett: "Огам · 3 атт", Element: "Вода", Number: 15, Keywords: "завершение, регенерация", Upright: "Конец старого цикла и быстрое возрождение.", Advice: "Отпустите прошлое — начинается новый виток."},
	{ID: "ailm", Name: "Айлм (Сосна / Пихта)", Symbol: "ᚐ", Aett: "Огам · 4 атт", Element: "Воздух", Number: 16, Keywords: "ясность, высота, перспектива", Upright: "Чистый взгляд вдаль, освобождение от мелких тревог.", Advice: "Смотрите на горизонт, а не под ноги."},
	{ID: "onn", Name: "Онн (Утёсник)", Symbol: "ᚑ", Aett: "Огам · 4 атт", Element: "Огонь", Number: 17, Keywords: "свет, сбор энергии", Upright: "Приток солнечной энергии и оптимизма даже в трудное время.", Advice: "Собирайте свет и делитесь им."},
	{ID: "ur", Name: "Ур (Вереск)", Symbol: "ᚒ", Aett: "Огам · 4 атт", Element: "Земля", Number: 18, Keywords: "страсть, сердце, тепло", Upright: "Исцеление эмоций, нежность и душевное тепло.", Advice: "Позвольте себе чувствовать глубоко."},
	{ID: "eadhadh", Name: "Эдад (Осина)", Symbol: "ᚓ", Aett: "Огам · 4 атт", Element: "Воздух", Number: 19, Keywords: "преодоление страха, речь", Upright: "Победа над тревогой, смелое слово и поддержка.", Advice: "Говорите правду, даже если голос дрожит."},
	{ID: "idad", Name: "Идад (Тис)", Symbol: "ᚔ", Aett: "Огам · 4 атт", Element: "Эфир", Number: 20, Keywords: "вечность, предок, мудрость", Upright: "Глубинная трансформация, связь с родом и долголетие идей.", Advice: "Доверяйте времени и вечным смыслам."},
}

func buildBindruneSVG(items []DivinationCard, formula string) string {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 260 220" class="astro-svg divination-svg">`)
	b.WriteString(`<rect class="svg-bg" width="100%" height="100%" fill="#0f172a" rx="14"/>`)
	b.WriteString(`<text class="svg-muted" x="130" y="22" fill="#94a3b8" font-size="10.5" text-anchor="middle">Рунический став (Вязаная руна)</text>`)
	// Outer protective ring and central axis
	b.WriteString(`<circle cx="130" cy="118" r="74" fill="none" stroke="#f59e0b" stroke-width="1.6" stroke-dasharray="4 4" opacity="0.7"/>`)
	b.WriteString(`<line x1="130" y1="42" x2="130" y2="194" stroke="#f59e0b" stroke-width="3.2" stroke-linecap="round"/>`)
	// Overlay up to 3 drawn runes along the central stave
	maxN := len(items)
	if maxN > 3 {
		maxN = 3
	}
	offsets := []float64{0, -18, 18}
	colors := []string{"#f8fafc", "#38bdf8", "#a855f7"}
	for i := 0; i < maxN; i++ {
		dy := offsets[i]
		b.WriteString(fmt.Sprintf(`<text x="130" y="%.0f" fill="%s" font-size="78" font-weight="700" text-anchor="middle" dominant-baseline="central" opacity="0.82">%s</text>`,
			118+dy, colors[i%len(colors)], html.EscapeString(items[i].Symbol)))
	}
	b.WriteString(fmt.Sprintf(`<text class="svg-muted" x="130" y="208" fill="#94a3b8" font-size="9" text-anchor="middle">%s</text>`, html.EscapeString(truncateRunes(formula, 38))))
	b.WriteString(`</svg>`)
	return b.String()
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

	var sourceDeck []runeSpec
	sysTitle := "Скандинавские руны (Старший Футарк)"
	switch strings.ToLower(strings.TrimSpace(req.RuneTradition)) {
	case "slavic":
		sourceDeck = SlavicRunes
		sysTitle = "Славянские руны (18 рун)"
	case "ogham":
		sourceDeck = OghamRunes
		sysTitle = "Кельтский Огам (20 деревьев)"
	default:
		sourceDeck = ElderFuthark
	}

	bag := make([]runeSpec, 0, len(sourceDeck)+1)
	bag = append(bag, sourceDeck...)
	if req.IncludeWyrd && (req.RuneTradition == "" || req.RuneTradition == "futhark") {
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
		SystemName:     sysTitle,
		Spread:         spreadOpt.ID,
		SpreadName:     spreadOpt.Name,
		Mode:           req.Mode,
		Question:       req.Question,
		CreatedAt:      now,
		Sky:            sky,
		Items:          items,
		RuneFormula:    formula,
		BindruneSVG:    buildBindruneSVG(items, formula),
		ElementBalance: elemBal,
		Synthesis:      synthesis,
	}, nil
}
