package divination

import (
	"fmt"
	"strings"
	"time"

	"astro-service/internal/astro"
)

type tarotCardSpec struct {
	ID         string
	Name       string
	Symbol     string
	Subtitle   string
	Element    string
	AstroLink  string
	Number     int
	Keywords   string
	Upright    string
	Reversed   string
	Advice     string
}

type spreadPos struct {
	Name    string
	Meaning string
}

var tarotSpreads = []SpreadOption{
	{ID: "single", System: "tarot", Name: "Карта дня / Да–Нет (1 карта)", Count: 1, Description: "Быстрый фокус внимания и главный совет на сегодняшний день или конкретный вопрос."},
	{ID: "triplet_time", System: "tarot", Name: "Триплет: Прошлое — Настоящее — Будущее (3 карты)", Count: 3, Description: "Классическая линия времени: истоки, текущая точка и вероятное развитие событий."},
	{ID: "triplet_advice", System: "tarot", Name: "Триплет: Ситуация — Совет — Итог (3 карты)", Count: 3, Description: "Практический разбор: суть вопроса, оптимальное действие и результат при этом действии."},
	{ID: "triplet_love", System: "tarot", Name: "Триплет на человека: Мысли — Чувства — Действия (3 карты)", Count: 3, Description: "Показывает внутренний настрой, эмоции и реальные шаги загаданного человека."},
	{ID: "two_paths", System: "tarot", Name: "Выбор из двух путей (5 карт)", Count: 5, Description: "Сравнение Варианта А и Варианта Б при принятии решения (работа, переезд, отношения)."},
	{ID: "station_for_two", System: "tarot", Name: "Вокзал для двоих (7 карт)", Count: 7, Description: "Классический парный расклад: мысли, чувства и намерения обоих партнёров + общий вектор союза."},
	{ID: "chakras_7", System: "tarot", Name: "Чакровый расклад (7 карт)", Count: 7, Description: "Энергетический баланс по 7 центрам: от базовой безопасности и денег до миссии и интуиции."},
	{ID: "celtic_cross", System: "tarot", Name: "Кельтский крест (10 карт)", Count: 10, Description: "Глубокий многомерный расклад: суть, блок, корни, окружение, страхи и итоговый вектор."},
	{ID: "wheel_of_year", System: "tarot", Name: "Колесо года (12 карт)", Count: 12, Description: "Большой годовой прогноз на 12 сфер / месяцев: ресурсы, дом, карьера, любовь, кризисы и итог."},
}

var tarotPositions = map[string][]spreadPos{
	"single": {
		{Name: "Карта дня / Ответ", Meaning: "Главный символ вопроса, энергия дня и ключевой совет."},
	},
	"triplet_time": {
		{Name: "Прошлое", Meaning: "Предпосылки и события, которые привели к текущей ситуации."},
		{Name: "Настоящее", Meaning: "Точка здесь и сейчас: главная энергия момента."},
		{Name: "Будущее", Meaning: "Наиболее вероятное развитие при сохранении текущего курса."},
	},
	"triplet_advice": {
		{Name: "Ситуация", Meaning: "Суть происходящего и скрытая динамика вопроса."},
		{Name: "Совет (Действие)", Meaning: "Лучшая стратегия поведения и конкретный шаг."},
		{Name: "Итог", Meaning: "Результат, к которому приведёт следование совету."},
	},
	"triplet_love": {
		{Name: "Мысли", Meaning: "Рациональный взгляд и планы загаданного человека."},
		{Name: "Чувства", Meaning: "Эмоциональный отклик, симпатии и переживания."},
		{Name: "Действия", Meaning: "Реальные шаги и проявления в ближайшем будущем."},
	},
	"two_paths": {
		{Name: "Суть выбора", Meaning: "Ключевой критерий, от которого зависит решение."},
		{Name: "Вариант А — процесс", Meaning: "Как будет развиваться первый путь."},
		{Name: "Вариант А — итог", Meaning: "Результат выбора первого пути."},
		{Name: "Вариант Б — процесс", Meaning: "Как будет развиваться второй путь."},
		{Name: "Вариант Б — итог", Meaning: "Результат выбора второго пути."},
	},
	"station_for_two": {
		{Name: "Партнёр 1: Мысли", Meaning: "Что первый человек думает о союзе."},
		{Name: "Партнёр 1: Чувства", Meaning: "Эмоциональное отношение первого партнёра."},
		{Name: "Партнёр 1: Действия", Meaning: "Как первый партнёр проявляется внешне."},
		{Name: "Партнёр 2: Мысли", Meaning: "Что второй человек думает о союзе."},
		{Name: "Партнёр 2: Чувства", Meaning: "Эмоциональное отношение второго партнёра."},
		{Name: "Партнёр 2: Действия", Meaning: "Как второй партнёр проявляется внешне."},
		{Name: "Вектор отношений", Meaning: "Общая перспектива и главный урок пары."},
	},
	"celtic_cross": {
		{Name: "1. Суть ситуации", Meaning: "Сердцевина вопроса в настоящий момент."},
		{Name: "2. Пересечение (Вызов)", Meaning: "Что помогает или мешает прямо сейчас."},
		{Name: "3. Основа (Корни)", Meaning: "Глубинный фундамент и бессознательная мотивация."},
		{Name: "4. Уходящее прошлое", Meaning: "То, что недавно завершилось или теряет влияние."},
		{Name: "5. Сознательная цель", Meaning: "К чему вы стремитесь и на что надеетесь."},
		{Name: "6. Ближайшее будущее", Meaning: "Ближайшие события и перемены."},
		{Name: "7. Ваша позиция", Meaning: "Ваше внутреннее состояние и роль в ситуации."},
		{Name: "8. Внешнее окружение", Meaning: "Влияние людей, обстоятельств и среды."},
		{Name: "9. Надежды и опасения", Meaning: "Внутренние ожидания и скрытые тревоги."},
		{Name: "10. Итог", Meaning: "Кульминация и итоговый вектор развития."},
	},
	"chakras_7": {
		{Name: "1. Муладхара (База и тело)", Meaning: "Здоровье, безопасность, физическая опора и базовые финансы."},
		{Name: "2. Свадхистана (Удовольствие)", Meaning: "Чувственность, творческий поток, эмоции и радость жизни."},
		{Name: "3. Манипура (Воля и карьера)", Meaning: "Самореализация, границы, статус, деньги через действие."},
		{Name: "4. Анахата (Сердце)", Meaning: "Любовь, принятие, доверие и искренние связи."},
		{Name: "5. Вишудха (Слово и проявление)", Meaning: "Коммуникация, голос, творческое самовыражение и честность."},
		{Name: "6. Аджна (Интуиция и разум)", Meaning: "Ясность мышления, предвидение и понимание скрытых связей."},
		{Name: "7. Сахасрара (Смысл и путь)", Meaning: "Высшая цель, духовный ориентир и главный урок периода."},
	},
	"wheel_of_year": {
		{Name: "1. Личность и старт", Meaning: "Личная энергия и главный настрой года / 1-й месяц."},
		{Name: "2. Финансы и ресурсы", Meaning: "Деньги, доходы и материальная база / 2-й месяц."},
		{Name: "3. Общение и обучение", Meaning: "Поездки, контакты, документы и новые навыки / 3-й месяц."},
		{Name: "4. Дом и семья", Meaning: "Жильё, родные, внутренний тыл / 4-й месяц."},
		{Name: "5. Любовь и творчество", Meaning: "Романтика, дети, вдохновение и хобби / 5-й месяц."},
		{Name: "6. Работа и здоровье", Meaning: "Режим, рутина, самочувствие и служение / 6-й месяц."},
		{Name: "7. Партнёрство и брак", Meaning: "Союзы, контракты и открытые отношения / 7-й месяц."},
		{Name: "8. Трансформация и риски", Meaning: "Крупные вложения, кризисы и обновление / 8-й месяц."},
		{Name: "9. Горизонты и смыслы", Meaning: "Дальние поездки, высшее обучение и мировоззрение / 9-й месяц."},
		{Name: "10. Карьера и статус", Meaning: "Достижения, цели, признание и амбиции / 10-й месяц."},
		{Name: "11. Друзья и планы", Meaning: "Сообщества, единомышленники и мечты / 11-й месяц."},
		{Name: "12. Итог и тайное", Meaning: "Завершение цикла, уединение и скрытые итоги / 12-й месяц."},
	},
}

var majorTarotDeck = []tarotCardSpec{
	{ID: "maj_0", Name: "0. Шут", Symbol: "🃏", Subtitle: "Старший Аркан 0", Element: "Воздух", AstroLink: "Уран", Number: 0, Keywords: "начало, свобода, доверие, спонтанность", Upright: "Открывается чистый лист, время смелого шага и доверия новому опыту без старых страхов.", Reversed: "Необдуманный риск, инфантильность или страх сдвинуться с места из-за неуверенности.", Advice: "Сделайте шаг в новое с открытым взглядом, но сохраняйте базовую осознанность."},
	{ID: "maj_1", Name: "I. Маг", Symbol: "🪄", Subtitle: "Старший Аркан I", Element: "Воздух", AstroLink: "Меркурий", Number: 1, Keywords: "воля, мастерство, инициатива, ресурсы", Upright: "Все инструменты уже у вас в руках — пора переходить от замысла к активной реализации.", Reversed: "Манипуляции, распыление сил или сомнение в собственном профессионализме.", Advice: "Сфокусируйте волю на одной цели и действуйте сами."},
	{ID: "maj_2", Name: "II. Верховная Жрица", Symbol: "🌙", Subtitle: "Старший Аркан II", Element: "Вода", AstroLink: "Луна", Number: 2, Keywords: "интуиция, тайна, знание, пауза", Upright: "Ответ скрыт глубже поверхности: наблюдайте, слушайте интуицию и не торопитесь раскрывать карты.", Reversed: "Игнорирование очевидных сигналов, сплетни, скрытые мотивы или поверхностность.", Advice: "Возьмите паузу и доверьтесь внутреннему чутью — факты скоро проявятся."},
	{ID: "maj_3", Name: "III. Императрица", Symbol: "👑", Subtitle: "Старший Аркан III", Element: "Земля", AstroLink: "Венера", Number: 3, Keywords: "изобилие, рост, забота, творчество", Upright: "Период плодородия, уюта, финансового роста и гармоничного созидания.", Reversed: "Творческий застой, гиперопека, выгорание из-за нехватки заботы о себе.", Advice: "Напитайте проект и себя ресурсом, создавайте красоту и комфорт."},
	{ID: "maj_4", Name: "IV. Император", Symbol: "🏛️", Subtitle: "Старший Аркан IV", Element: "Огонь", AstroLink: "Овен", Number: 4, Keywords: "структура, власть, порядок, защита", Upright: "Ситуация требует твёрдости, чёткого плана, дисциплины и зрелой ответственности.", Reversed: "Жёсткий контроль, упрямство, давление или нехватка системности и опоры.", Advice: "Выстройте понятные правила и опирайтесь на проверенную структуру."},
	{ID: "maj_5", Name: "V. Иерофант", Symbol: "📜", Subtitle: "Старший Аркан V", Element: "Земля", AstroLink: "Телец", Number: 5, Keywords: "традиция, обучение, наставник, закон", Upright: "Время учиться, консультироваться с опытным наставником и уважать проверенные правила.", Reversed: "Устаревшие догмы, нарушение договорённостей или необходимость нестандартного пути.", Advice: "Опирайтесь на знания, этику и проверенную методологию."},
	{ID: "maj_6", Name: "VI. Влюблённые", Symbol: "💞", Subtitle: "Старший Аркан VI", Element: "Воздух", AstroLink: "Близнецы", Number: 6, Keywords: "выбор, союз, согласие, сердце", Upright: "Гармоничное партнёрство и важный выбор, который нужно сделать сердцем, а не из расчёта.", Reversed: "Колебания, дисгармония в паре, разрыв между долгом и желанием.", Advice: "Выберите то, с чем вы готовы быть искренне и надолго."},
	{ID: "maj_7", Name: "VII. Колесница", Symbol: "🛞", Subtitle: "Старший Аркан VII", Element: "Вода", AstroLink: "Рак", Number: 7, Keywords: "прорыв, движение, победа, курс", Upright: "Быстрый прогресс, поездка или уверенная победа благодаря собранности и контролю курса.", Reversed: "Потеря управления, спешка, метания в разные стороны и пробуксовка.", Advice: "Держите поводья крепко и двигайтесь к конкретной цели."},
	{ID: "maj_8", Name: "VIII. Сила", Symbol: "🦁", Subtitle: "Старший Аркан VIII", Element: "Огонь", AstroLink: "Лев", Number: 8, Keywords: "стойкость, мягкая мощь, мужество", Upright: "Победа достигается не давлением, а внутренним спокойствием, терпением и уверенной мягкостью.", Reversed: "Упадок сил, вспышки раздражения, сомнения в себе и потеря выдержки.", Advice: "Действуйте мягко, но непоколебимо — в вас достаточно ресурса."},
	{ID: "maj_9", Name: "IX. Отшельник", Symbol: "🏮", Subtitle: "Старший Аркан IX", Element: "Земля", AstroLink: "Дева", Number: 9, Keywords: "мудрость, поиск, уединение, суть", Upright: "Полезно отойти от суеты, проанализировать опыт и найти собственный честный ответ.", Reversed: "Изоляция, отказ от помощи, застревание в самокопании и страх контакта.", Advice: "Побудьте в тишине и отделите главное от лишнего шума."},
	{ID: "maj_10", Name: "X. Колесо Фортуны", Symbol: "☸️", Subtitle: "Старший Аркан X", Element: "Огонь", AstroLink: "Юпитер", Number: 10, Keywords: "поворот судьбы, цикл, удача, перемены", Upright: "Удачный поворот обстоятельств, начало нового цикла и счастливое совпадение.", Reversed: "Сопротивление переменам, временная задержка или повторение старого сценария.", Advice: "Ловите волну перемен и не держитесь за вчерашний день."},
	{ID: "maj_11", Name: "XI. Справедливость", Symbol: "⚖️", Subtitle: "Старший Аркан XI", Element: "Воздух", AstroLink: "Весы", Number: 11, Keywords: "баланс, закон, честность, итог", Upright: "Объективное решение, подписание документов и справедливая отдача за прошлые действия.", Reversed: "Предвзятость, перекос баланса «брать–давать», уход от ответственности.", Advice: "Будьте предельно честны с собой и проверяйте юридические/фактические детали."},
	{ID: "maj_12", Name: "XII. Повешенный", Symbol: "🙃", Subtitle: "Старший Аркан XII", Element: "Вода", AstroLink: "Нептун", Number: 12, Keywords: "пауза, новый взгляд, переосмысление", Upright: "Ситуация временно подвешена, чтобы вы увидели её под совершенно новым углом.", Reversed: "Напрасная жертвенность, застревание в позиции ожидания без выводов.", Advice: "Не продавливайте стену — измените угол зрения."},
	{ID: "maj_13", Name: "XIII. Смерть", Symbol: "🦋", Subtitle: "Старший Аркан XIII", Element: "Вода", AstroLink: "Скорпион", Number: 13, Keywords: "трансформация, завершение, обновление", Upright: "Естественное завершение отжившего этапа, расчищающее место для новой жизни.", Reversed: "Болезненное цепляние за прошлое и затягивание неизбежного обновления.", Advice: "Отпустите то, что уже выполнило свою задачу."},
	{ID: "maj_14", Name: "XIV. Умеренность", Symbol: "🏺", Subtitle: "Старший Аркан XIV", Element: "Огонь", AstroLink: "Стрелец", Number: 14, Keywords: "гармония, мера, исцеление, синтез", Upright: "Спокойное созревание результата, примирение крайностей и восстановление сил.", Reversed: "Крайности, нетерпение, разбалансировка режима и эмоций.", Advice: "Соблюдайте меру и дайте процессу созреть в естественном темпе."},
	{ID: "maj_15", Name: "XV. Дьявол", Symbol: "⛓️", Subtitle: "Старший Аркан XV", Element: "Земля", AstroLink: "Козерог", Number: 15, Keywords: "соблазн, зависимость, страсть, власть", Upright: "Сильное притяжение, амбиции или скрытые привязанности, проверяющие вашу свободу.", Reversed: "Освобождение от токсичных уз, прозрение и выход из-под чужого влияния.", Advice: "Увидьте, где вы сами отдаёте свою силу ради иллюзорной выгоды."},
	{ID: "maj_16", Name: "XVI. Башня", Symbol: "⚡", Subtitle: "Старший Аркан XVI", Element: "Огонь", AstroLink: "Марс", Number: 16, Keywords: "озарение, крушение иллюзий, прорыв", Upright: "Внезапная правда или резкая перемена разрушает хрупкие конструкции, освобождая от лжи.", Reversed: "Попытка удержать рушащееся или смягчённый кризис, отложенный на время.", Advice: "Не спасайте то, что построено на песке — стройте заново на правде."},
	{ID: "maj_17", Name: "XVII. Звезда", Symbol: "⭐", Subtitle: "Старший Аркан XVII", Element: "Воздух", AstroLink: "Водолей", Number: 17, Keywords: "надежда, призвание, вдохновение, свет", Upright: "Ясный ориентир, обновление веры, вдохновение и поддержка свыше на долгой дистанции.", Reversed: "Уныние, разочарование, потеря веры в свою мечту или завышенные ожидания.", Advice: "Верьте в свой курс и делитесь светом с миром."},
	{ID: "maj_18", Name: "XVIII. Луна", Symbol: "🌕", Subtitle: "Старший Аркан XVIII", Element: "Вода", AstroLink: "Рыбы", Number: 18, Keywords: "подсознание, сумерки, интуиция, сны", Upright: "Много неясности, скрытых переживаний и тонких знаков — истина проявится не сразу.", Reversed: "Рассеивание тумана, выход обмана наружу и преодоление тревог.", Advice: "Не принимайте окончательных решений в тумане — перепроверяйте факты."},
	{ID: "maj_19", Name: "XIX. Солнце", Symbol: "☀️", Subtitle: "Старший Аркан XIX", Element: "Огонь", AstroLink: "Солнце", Number: 19, Keywords: "успех, ясность, радость, триумф", Upright: "Полная ясность, тёплое признание, успех дела, жизненная энергия и радость.", Reversed: "Временная тень на успехе, выгорание, завышенное эго или задержка признания.", Advice: "Действуйте смело и открыто — свет на вашей стороне."},
	{ID: "maj_20", Name: "XX. Суд", Symbol: "📯", Subtitle: "Старший Аркан XX", Element: "Огонь", AstroLink: "Плутон", Number: 20, Keywords: "пробуждение, призвание, подведение итогов", Upright: "Переход на новый уровень, важное решение, прощение прошлого и отклик на призвание.", Reversed: "Сомнения, самокритика и страх ответить на новый вызов судьбы.", Advice: "Подведите черту под прошлым и смело откликнитесь на перемены."},
	{ID: "maj_21", Name: "XXI. Мир", Symbol: "🌍", Subtitle: "Старший Аркан XXI", Element: "Земля", AstroLink: "Сатурн", Number: 21, Keywords: "завершение, целостность, масштаб, триумф", Upright: "Успешное завершение большого цикла, гармония, признание и выход за прежние границы.", Reversed: "Незавершённый шаг, задержка финала, нехватка ощущения целостности.", Advice: "Доведите начатое до красивой точки и откройтесь миру."},
}

type suitMeta struct {
	ID       string
	NameGen  string
	Symbol   string
	Element  string
	Sphere   string
	Reversed string
}

var minorSuits = []suitMeta{
	{ID: "wands", NameGen: "Жезлов", Symbol: "🔥", Element: "Огонь", Sphere: "инициативы, дела, амбиций и творческого импульса", Reversed: "перегорания, спешки или нехватки энтузиазма"},
	{ID: "cups", NameGen: "Кубков", Symbol: "💧", Element: "Вода", Sphere: "чувств, доверия, отношений и душевного отклика", Reversed: "эмоциональной закрытости, иллюзий или обиды"},
	{ID: "swords", NameGen: "Мечей", Symbol: "⚔️", Element: "Воздух", Sphere: "ясного ума, решений, слов и границ", Reversed: "тревожных мыслей, резких слов или путаницы"},
	{ID: "pentacles", NameGen: "Пентаклей", Symbol: "🪙", Element: "Земля", Sphere: "финансов, тела, практического результата и стабильности", Reversed: "задержки ресурсов, непрактичности или усталости"},
}

type rankMeta struct {
	Num      int
	Name     string
	Keywords string
	Upright  string
	Reversed string
	Advice   string
}

var minorRanks = []rankMeta{
	{Num: 1, Name: "Туз", Keywords: "шанс, семя, потенциал", Upright: "Яркий новый шанс и чистый импульс в сфере", Reversed: "Упущенная возможность или фальстарт в сфере", Advice: "Смело берите подаренный шанс в работу."},
	{Num: 2, Name: "Двойка", Keywords: "выбор, равновесие, диалог", Upright: "Согласование двух позиций и планирование шага в сфере", Reversed: "Колебания и застревание перед выбором в сфере", Advice: "Взвесьте оба варианта и примите решение."},
	{Num: 3, Name: "Тройка", Keywords: "первые плоды, сотрудничество, рост", Upright: "Расширение горизонтов, поддержка команды и первые плоды в сфере", Reversed: "Задержка роста или несогласованность в сфере", Advice: "Объединяйте усилия и смотрите шире."},
	{Num: 4, Name: "Четвёрка", Keywords: "устойчивость, передышка, опора", Upright: "Стабилизация, закрепление результата и спокойная база в сфере", Reversed: "Застой, боязнь перемен или шаткость в сфере", Advice: "Закрепите достигнутое, но не превращайте покой в болото."},
	{Num: 5, Name: "Пятёрка", Keywords: "вызов, трение, проверка", Upright: "Конкуренция, столкновение интересов или кризисный урок в сфере", Reversed: "Выход из конфликта и пересмотр потерь в сфере", Advice: "Не уходите в оборону — используйте вызов для роста."},
	{Num: 6, Name: "Шестёрка", Keywords: "победа, обмен, гармония", Upright: "Успешный сдвиг, признание, помощь и выравнивание в сфере", Reversed: "Зависимость от оценки или задержка успеха в сфере", Advice: "Примите поддержку и двигайтесь дальше с благодарностью."},
	{Num: 7, Name: "Семёрка", Keywords: "стойкость, поиск, оценка", Upright: "Защита своих границ, проверка на выдержку и вдумчивость в сфере", Reversed: "Сомнения, распыление или уступка под давлением в сфере", Advice: "Не сдавайте позиции и проверьте стратегию."},
	{Num: 8, Name: "Восьмёрка", Keywords: "скорость, мастерство, движение", Upright: "Ускорение событий, оттачивание навыка и поток задач в сфере", Reversed: "Затор, рутина, ощущение тупика в сфере", Advice: "Действуйте ритмично и последовательно."},
	{Num: 9, Name: "Девятка", Keywords: "зрелость, полнота, порог финала", Upright: "Почти достигнутый результат, самодостаточность и опыт в сфере", Reversed: "Усталость перед финишем или излишняя настороженность в сфере", Advice: "Остался последний шаг — берегите силы."},
	{Num: 10, Name: "Десятка", Keywords: "кульминация, полнота цикла", Upright: "Полное завершение и предельная концентрация темы в сфере", Reversed: "Перегрузка, тяжесть обязательств или конец затянутого этапа в сфере", Advice: "Подведите итоги и перераспределите нагрузку."},
	{Num: 11, Name: "Паж", Keywords: "вестник, обучение, интерес", Upright: "Свежая новость, любопытство и первые шаги ученика в сфере", Reversed: "Незрелый подход, пустые обещания или каприз в сфере", Advice: "Учитесь новому с живым интересом."},
	{Num: 12, Name: "Рыцарь", Keywords: "динамика, прорыв, устремлённость", Upright: "Активное движение, решительный порыв и перемены в сфере", Reversed: "Суета, крайности или потеря темпа в сфере", Advice: "Действуйте смело, но не теряйте курс."},
	{Num: 13, Name: "Королева", Keywords: "глубина, зрелость, притяжение", Upright: "Тонкое владение ситуацией, забота и внутренняя уверенность в сфере", Reversed: "Ревность, закрытость или перекос эмоций в сфере", Advice: "Опирайтесь на внутреннюю мудрость и чуткость."},
	{Num: 14, Name: "Король", Keywords: "мастерство, авторитет, управление", Upright: "Зрелое управление, ответственность и высокий статус в сфере", Reversed: "Жёсткость, злоупотребление влиянием или нерешительность в сфере", Advice: "Берите управление ситуацией в свои руки."},
}

// BuildTarotDeck returns the complete 78-card Rider-Waite Tarot deck.
func BuildTarotDeck() []tarotCardSpec {
	deck := make([]tarotCardSpec, 0, 78)
	deck = append(deck, majorTarotDeck...)
	for _, s := range minorSuits {
		for _, r := range minorRanks {
			name := fmt.Sprintf("%s %s", r.Name, s.NameGen)
			deck = append(deck, tarotCardSpec{
				ID:        fmt.Sprintf("%s_%d", s.ID, r.Num),
				Name:      name,
				Symbol:    s.Symbol,
				Subtitle:  fmt.Sprintf("Младший Аркан · %s", s.Element),
				Element:   s.Element,
				Number:    r.Num,
				Keywords:  r.Keywords,
				Upright:   fmt.Sprintf("%s %s.", r.Upright, s.Sphere),
				Reversed:  fmt.Sprintf("%s %s.", r.Reversed, s.Reversed),
				Advice:    r.Advice,
			})
		}
	}
	return deck
}

func reduce22(n int) int {
	if n <= 0 {
		return 22
	}
	for n > 22 {
		s := 0
		for x := n; x > 0; x /= 10 {
			s += x % 10
		}
		n = s
	}
	return n
}

func castTarot(req DivinationRequest, now time.Time, sky SkyBackdrop, rng rngSource) (DivinationResult, error) {
	spreadID := req.Spread
	if spreadID == "" {
		spreadID = "triplet_time"
	}
	var spreadOpt SpreadOption
	found := false
	for _, sp := range tarotSpreads {
		if sp.ID == spreadID {
			spreadOpt = sp
			found = true
			break
		}
	}
	if !found {
		return DivinationResult{}, fmt.Errorf("неизвестный расклад Таро: %s", spreadID)
	}

	deck := BuildTarotDeck()
	// Fisher-Yates shuffle
	for i := len(deck) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		deck[i], deck[j] = deck[j], deck[i]
	}

	// Support manual card selection from physical deck by ID or Name
	chosen := make([]tarotCardSpec, 0, spreadOpt.Count)
	used := map[string]bool{}
	for _, raw := range req.ManualCards {
		key := strings.TrimSpace(raw)
		if key == "" {
			continue
		}
		for _, c := range deck {
			if !used[c.ID] && (strings.EqualFold(c.ID, key) || strings.EqualFold(c.Name, key)) {
				chosen = append(chosen, c)
				used[c.ID] = true
				break
			}
		}
		if len(chosen) >= spreadOpt.Count {
			break
		}
	}
	for _, c := range deck {
		if len(chosen) >= spreadOpt.Count {
			break
		}
		if !used[c.ID] {
			chosen = append(chosen, c)
			used[c.ID] = true
		}
	}

	// Pick bottom card from remaining deck
	var bottomCard *DivinationCard
	for i := len(deck) - 1; i >= 0; i-- {
		c := deck[i]
		if !used[c.ID] {
			bottomCard = &DivinationCard{
				Position:     0,
				PositionName: "Дно колоды (скрытый фон)",
				ID:           c.ID,
				Name:         c.Name,
				Symbol:       c.Symbol,
				Subtitle:     c.Subtitle,
				Element:      c.Element,
				AstroLink:    c.AstroLink,
				Number:       c.Number,
				CanReverse:   true,
				Keywords:     c.Keywords,
				Meaning:      c.Upright,
				Advice:       c.Advice,
			}
			break
		}
	}

	positions := tarotPositions[spreadOpt.ID]
	items := make([]DivinationCard, 0, spreadOpt.Count)
	elemBal := map[string]int{}
	sumNum := 0
	majorCount := 0
	suitCount := map[string]int{}
	rankCount := map[string]int{}

	for i := 0; i < spreadOpt.Count; i++ {
		c := chosen[i]
		rev := req.AllowReversed && rng.Intn(4) == 0 // ~25% reversed when enabled
		meaning := c.Upright
		if rev {
			meaning = c.Reversed
		}
		if c.Element != "" {
			elemBal[c.Element]++
		}
		sumNum += c.Number
		if strings.HasPrefix(c.ID, "maj_") {
			majorCount++
		} else {
			parts := strings.SplitN(c.ID, "_", 2)
			if len(parts) == 2 {
				suitCount[parts[0]]++
				rankCount[parts[1]]++
			}
		}

		pos := positions[i]
		items = append(items, DivinationCard{
			Position:        i + 1,
			PositionName:    pos.Name,
			PositionMeaning: pos.Meaning,
			ID:              c.ID,
			Name:            c.Name,
			Symbol:          c.Symbol,
			Subtitle:        c.Subtitle,
			Element:         c.Element,
			AstroLink:       c.AstroLink,
			Number:          c.Number,
			Reversed:        rev,
			CanReverse:      true,
			Keywords:        c.Keywords,
			Meaning:         meaning,
			Advice:          c.Advice,
		})
	}

	var patterns []string
	if majorCount >= 2 && majorCount*2 >= len(items) {
		patterns = append(patterns, fmt.Sprintf("Преобладают Старшие Арканы (%d из %d): ситуация имеет судьбоносный и кармический характер.", majorCount, len(items)))
	}
	suitNames := map[string]string{"wands": "Жезлы (Огонь/воля)", "cups": "Кубки (Вода/чувства)", "swords": "Мечи (Воздух/мысли)", "pentacles": "Пентакли (Земля/материя)"}
	for sKey, sCnt := range suitCount {
		if sCnt >= 2 && sCnt*2 >= len(items) {
			patterns = append(patterns, fmt.Sprintf("Доминирует масть %s (%d карт) — главный фокус именно в этой сфере.", suitNames[sKey], sCnt))
		}
	}
	for rank, rCnt := range rankCount {
		if rCnt >= 2 {
			patterns = append(patterns, fmt.Sprintf("Повтор ранга «%s» (%d карты): тема этого ранга ключевая и повторяется на разных уровнях.", rank, rCnt))
		}
	}

	qNum := reduce22(sumNum)
	qArc := astro.LookupArcana(qNum)
	quint := fmt.Sprintf("%d Аркан — «%s»: %s", qArc.Number, qArc.Name, qArc.WorkOut)

	var names []string
	for _, it := range items {
		label := it.Name
		if it.Reversed {
			label += " (перев.)"
		}
		names = append(names, label)
	}
	synthesis := fmt.Sprintf("Выпало карт: %d (%s). Квинтэссенция расклада — %d Аркан «%s» (%s).",
		len(items), strings.Join(names, ", "), qArc.Number, qArc.Name, qArc.Keywords)
	if len(patterns) > 0 {
		synthesis += " " + strings.Join(patterns, " ")
	}

	return DivinationResult{
		System:         "tarot",
		SystemName:     "Карты Таро (система Уэйта, 78 карт)",
		Spread:         spreadOpt.ID,
		SpreadName:     spreadOpt.Name,
		Mode:           req.Mode,
		Question:       req.Question,
		CreatedAt:      now,
		Sky:            sky,
		Items:          items,
		BottomCard:     bottomCard,
		Patterns:       patterns,
		Quintessence:   quint,
		ElementBalance: elemBal,
		Synthesis:      synthesis,
	}, nil
}
