package divination

import (
	"fmt"
	"time"
)

type macCard struct {
	ID       string
	Name     string
	Symbol   string
	Keywords string
	Question string
	Advice   string
}

var macSpreads = []SpreadOption{
	{ID: "mac_1", System: "mac", Name: "Метафора дня (1 карта-образ)", Count: 1, Description: "Психологический образ и коучинговый вопрос для саморефлексии."},
	{ID: "mac_3", System: "mac", Name: "МАК-триплет: Блок — Ресурс — Шаг (3 карты)", Count: 3, Description: "Что удерживает сейчас, где скрыта опора и какой следующий шаг."},
}

var macDeck = []macCard{
	{ID: "mac_1", Name: "Открытая дверь", Symbol: "🚪", Keywords: "порог, выбор, смелость", Question: "Какую дверь вы уже видите перед собой, но пока не решаетесь открыть?", Advice: "Сделайте маленький пробный шаг за порог."},
	{ID: "mac_2", Name: "Тихая гавань", Symbol: "⛵", Keywords: "покой, опора, отдых", Question: "Что сейчас даёт вам настоящее ощущение безопасности?", Advice: "Позвольте себе восстановить силы без чувства вины."},
	{ID: "mac_3", Name: "Маяк в тумане", Symbol: "🗼", Keywords: "ориентир, ясность, смысл", Question: "Какая главная ценность остаётся неизменной, даже когда планы меняются?", Advice: "Сверьтесь со своим внутренним маяком."},
	{ID: "mac_4", Name: "Корни дерева", Symbol: "🌳", Keywords: "опыт, род, фундамент", Question: "На какой уже имеющийся опыт вы можете опереться прямо сейчас?", Advice: "Признайте свою накопленную силу."},
	{ID: "mac_5", Name: "Зеркало воды", Symbol: "🌊", Keywords: "отражение, чувства, принятие", Question: "Что в других людях сейчас больше всего отражает ваше собственное состояние?", Advice: "Отнеситесь к своим эмоциям с бережным интересом."},
	{ID: "mac_6", Name: "Мост над рекой", Symbol: "🌉", Keywords: "переход, связь, доверие", Question: "Между какими двумя этапами жизни вы сейчас находитесь?", Advice: "Не сжигайте мосты — переходите спокойно."},
	{ID: "mac_7", Name: "Компас", Symbol: "🧭", Keywords: "направление, интуиция, курс", Question: "Если бы не страх ошибки, какое направление вы бы выбрали сегодня?", Advice: "Выровняйте курс по живому интересу."},
	{ID: "mac_8", Name: "Свеча в окне", Symbol: "🕯️", Keywords: "тепло, надежда, дом", Question: "Кому или чему сейчас нужно ваше искреннее тепло — и не забыли ли вы себя?", Advice: "Сохраняйте внутренний огонёк."},
	{ID: "mac_9", Name: "Горная тропа", Symbol: "⛰️", Keywords: "подъём, терпение, обзор", Question: "Стоит ли сейчас ускоряться или лучше посмотреть на маршрут сверху?", Advice: "Идите в устойчивом темпе."},
	{ID: "mac_10", Name: "Чистый лист", Symbol: "📄", Keywords: "новизна, свобода, замысел", Question: "От какого старого сценария вы готовы отказаться, чтобы начать заново?", Advice: "Запишите 3 честных желания на ближайший месяц."},
	{ID: "mac_11", Name: "Сад", Symbol: "🌻", Keywords: "уход, рост, время", Question: "Что в вашей жизни сейчас нуждается в регулярном терпеливом уходе?", Advice: "Не вытягивайте росток за листья — дайте ему время."},
	{ID: "mac_12", Name: "Ключ в кармане", Symbol: "🔑", Keywords: "решение, ресурс, простота", Question: "Какое простое решение лежит на поверхности, но кажется слишком очевидным?", Advice: "Попробуйте самый простой путь."},
}

func castMAC(req DivinationRequest, now time.Time, sky SkyBackdrop, rng rngSource) (DivinationResult, error) {
	spreadID := req.Spread
	if spreadID == "" {
		spreadID = "mac_3"
	}
	var spreadOpt SpreadOption
	found := false
	for _, sp := range macSpreads {
		if sp.ID == spreadID {
			spreadOpt = sp
			found = true
			break
		}
	}
	if !found {
		return DivinationResult{}, fmt.Errorf("неизвестный расклад МАК: %s", spreadID)
	}

	deck := make([]macCard, len(macDeck))
	copy(deck, macDeck)
	for i := len(deck) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		deck[i], deck[j] = deck[j], deck[i]
	}

	posNames := []string{"1. Текущий образ / вызов", "2. Скрытый ресурс", "3. Следующий шаг"}
	items := make([]DivinationCard, 0, spreadOpt.Count)
	for i := 0; i < spreadOpt.Count; i++ {
		c := deck[i]
		pName := "Образ дня"
		if spreadOpt.Count == 3 {
			pName = posNames[i]
		}
		items = append(items, DivinationCard{
			Position:        i + 1,
			PositionName:    pName,
			PositionMeaning: "Метафорический образ для саморефлексии",
			ID:              c.ID,
			Name:            c.Name,
			Symbol:          c.Symbol,
			Number:          i + 1,
			Keywords:        c.Keywords,
			Meaning:         "Вопрос к себе: " + c.Question,
			Advice:          c.Advice,
		})
	}

	return DivinationResult{
		System:     "mac",
		SystemName: "МАК (Метафорические ассоциативные карты)",
		Spread:     spreadOpt.ID,
		SpreadName: spreadOpt.Name,
		Mode:       req.Mode,
		Question:   req.Question,
		CreatedAt:  now,
		Sky:        sky,
		Items:      items,
		Synthesis:  fmt.Sprintf("Метафора расклада фокусируется на образе «%s»: %s", items[len(items)-1].Name, items[len(items)-1].Advice),
	}, nil
}
