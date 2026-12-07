package divination

import (
	"fmt"
	"time"
)

var playingSpreads = []SpreadOption{
	{ID: "play_1", System: "playing", Name: "Карта дня (1 из 36)", Count: 1, Description: "Быстрый ответ обычной 36-карточной колоды."},
	{ID: "play_3", System: "playing", Name: "Триплет: На сердце — На пороге — Чем дело кончится (3 карты)", Count: 3, Description: "Классический русский расклад на событие или человека."},
	{ID: "play_9", System: "playing", Name: "Большой квадрат 3×3 (9 карт)", Count: 9, Description: "Развёрнутый расклад на ближайший период жизни."},
}

func castPlayingCards(req DivinationRequest, now time.Time, sky SkyBackdrop, rng rngSource) (DivinationResult, error) {
	spreadID := req.Spread
	if spreadID == "" {
		spreadID = "play_3"
	}
	var spreadOpt SpreadOption
	found := false
	for _, sp := range playingSpreads {
		if sp.ID == spreadID {
			spreadOpt = sp
			found = true
			break
		}
	}
	if !found {
		return DivinationResult{}, fmt.Errorf("неизвестный расклад игральных карт: %s", spreadID)
	}

	suits := []struct {
		id, name, sym, elem, meaning string
	}{
		{"hearts", "Черви", "♥️", "Вода", "чувств, любви, семьи и душевного тепла"},
		{"diamonds", "Бубны", "♦️", "Земля", "денег, новостей, дел и практической выгоды"},
		{"clubs", "Трефы", "♣️", "Огонь", "работы, встреч, статуса и активных дел"},
		{"spades", "Пики", "♠️", "Воздух", "испытаний, дорог, официальных решений и границ"},
	}
	ranks := []struct {
		num              int
		name, key, text  string
	}{
		{6, "Шестёрка", "дорога", "Дорога, движение или скорая встреча"},
		{7, "Семёрка", "разговор", "Важный разговор, обмен новостями и обсуждение"},
		{8, "Восьмёрка", "свидание", "Встреча, переговоры и взаимодействие"},
		{9, "Девятка", "сильное чувство", "Сильный эмоциональный отклик или привязанность"},
		{10, "Десятка", "интерес и план", "Крупный интерес, планы и заметный результат"},
		{11, "Валет", "хлопоты", "Хлопоты, поручения и движение дел"},
		{12, "Дама", "женщина / мягкость", "Значимая женская фигура или тонкая дипломатия"},
		{13, "Король", "мужчина / власть", "Значимая мужская фигура или авторитетное решение"},
		{14, "Туз", "главный узел", "Центральное событие, дом или важная веха"},
	}

	type pCard struct {
		id, name, sym, elem, key, meaning, advice string
		num                                       int
	}
	deck := make([]pCard, 0, 36)
	for _, s := range suits {
		for _, r := range ranks {
			deck = append(deck, pCard{
				id:      fmt.Sprintf("%s_%d", s.id, r.num),
				name:    fmt.Sprintf("%s %s", r.name, s.name),
				sym:     s.sym,
				elem:    s.elem,
				key:     r.key,
				num:     r.num,
				meaning: fmt.Sprintf("%s в сфере %s.", r.text, s.meaning),
				advice:  fmt.Sprintf("Уделите внимание теме %s.", s.meaning),
			})
		}
	}
	for i := len(deck) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		deck[i], deck[j] = deck[j], deck[i]
	}

	items := make([]DivinationCard, 0, spreadOpt.Count)
	for i := 0; i < spreadOpt.Count; i++ {
		c := deck[i]
		pName := fmt.Sprintf("Позиция %d", i+1)
		if spreadOpt.Count == 3 {
			pName = []string{"1. На сердце", "2. На пороге", "3. Чем дело кончится"}[i]
		}
		items = append(items, DivinationCard{
			Position:        i + 1,
			PositionName:    pName,
			PositionMeaning: "Позиция 36-карточного расклада",
			ID:              c.id,
			Name:            c.name,
			Symbol:          c.sym,
			Element:         c.elem,
			Number:          c.num,
			Keywords:        c.key,
			Meaning:         c.meaning,
			Advice:          c.advice,
		})
	}

	return DivinationResult{
		System:     "playing",
		SystemName: "Игральные карты (36 карт)",
		Spread:     spreadOpt.ID,
		SpreadName: spreadOpt.Name,
		Mode:       req.Mode,
		Question:   req.Question,
		CreatedAt:  now,
		Sky:        sky,
		Items:      items,
		Synthesis:  fmt.Sprintf("Итоговая карта расклада — %s %s: %s", items[len(items)-1].Symbol, items[len(items)-1].Name, items[len(items)-1].Meaning),
	}, nil
}
