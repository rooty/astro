package divination

import (
	"fmt"
	"time"
)

type geomancyFigure struct {
	Code    int    // 4-bit mask (bit3=Fire/top .. bit0=Earth/bottom; 1=1 dot odd, 0=2 dots even)
	Name    string
	Symbol  string
	Element string
	Meaning string
	Advice  string
}

var geomancyTable = [16]geomancyFigure{
	{0, "Populus (Народ)", "∷", "Вода", "Массовость, коллектив, отражение среды и отсутствие резких перемен.", "Опирайтесь на мнение группы."},
	{1, "Via (Путь)", "⋮", "Вода", "Движение, дорога, быстрые перемены и открытие пути.", "Смело отправляйтесь в путь или меняйте формат."},
	{2, "Albus (Белый)", "⁖", "Воздух", "Ясность, мудрость, покой и честный диалог.", "Решайте вопрос спокойно и разумно."},
	{3, "Conjunctio (Соединение)", "⁘", "Воздух", "Встреча, объединение сторон, возврат утерянного или договор.", "Ищите точку согласия."},
	{4, "Puella (Дева)", "⁖", "Воздух", "Гармония, красота, симпатия и мягкое притяжение.", "Действуйте дипломатично и с доброжелательностью."},
	{5, "Amissio (Утрата)", "⁙", "Огонь", "Отток ресурса или завершение трат; не время для крупных покупок.", "Сократите лишние расходы и отпустите ненужное."},
	{6, "Rubeus (Красный)", "⁖", "Огонь", "Страсть, накал, риск поспешности и необходимость самоконтроля.", "Не принимайте решений сгоряча."},
	{7, "Fortuna Minor (Малая Удача)", "⁖", "Огонь", "Быстрая внешняя поддержка и удача на короткой дистанции.", "Используйте шанс сразу, не откладывая."},
	{8, "Puer (Юноша)", "⁖", "Огонь", "Решительный прорыв, инициатива, спорт и прямая атака.", "Начинайте действовать смело, но избегайте конфликта."},
	{9, "Acquisitio (Приобретение)", "⁙", "Воздух", "Прибыль, рост, получение желаемого и успех в делах.", "Смело принимайте плоды труда."},
	{10, "Carcer (Темница)", "⁘", "Земля", "Ограничение, пауза, дисциплина и уединение.", "Используйте паузу для сосредоточенной работы."},
	{11, "Tristitia (Печаль)", "⁖", "Земля", "Трезвость, углубление, работа с фундаментом и проверка на прочность.", "Не торопитесь — укрепляйте основу."},
	{12, "Laetitia (Радость)", "⁖", "Огонь", "Подъём, хорошие новости, оптимизм и успех.", "Делитесь радостью и двигайтесь вперёд."},
	{13, "Cauda Draconis (Хвост Дракона)", "⁖", "Огонь", "Завершение этапа и выход из старой истории.", "Закройте прошлые долги и переверните страницу."},
	{14, "Caput Draconis (Голова Дракона)", "⁖", "Земля", "Удачный вход в новый цикл, рост и перспектива.", "Смело открывайте новый этап."},
	{15, "Fortuna Major (Великая Удача)", "⁖", "Земля", "Мощный успех, внутренняя сила и прочная победа.", "Действуйте масштабно — удача на вашей стороне."},
}

func geomancyByCode(code int) geomancyFigure {
	for _, f := range geomancyTable {
		if f.Code == code&15 {
			return f
		}
	}
	return geomancyTable[0]
}

func castGeomancy(req DivinationRequest, now time.Time, sky SkyBackdrop, rng rngSource) (DivinationResult, error) {
	// 4 Mothers (each 4 lines of 1 or 2 dots)
	var mothers [4]int
	for i := 0; i < 4; i++ {
		mothers[i] = rng.Intn(16)
	}
	// 4 Daughters: row-wise transposition of Mothers' 4 bits
	var daughters [4]int
	for d := 0; d < 4; d++ {
		bit := 3 - d
		val := 0
		for m := 0; m < 4; m++ {
			if (mothers[m] & (1 << bit)) != 0 {
				val |= 1 << (3 - m)
			}
		}
		daughters[d] = val
	}
	// 4 Nieces: pairwise XOR^1 (in geomancy: sum mod 2 == 0 -> even(0), odd -> 1; parity of two bits is a^b^1? Wait: 1+1=2(even 0), 2+2=4(even 0), 1+2=3(odd 1) -> that's simple XOR!)
	var nieces [4]int
	nieces[0] = mothers[0] ^ mothers[1]
	nieces[1] = mothers[2] ^ mothers[3]
	nieces[2] = daughters[0] ^ daughters[1]
	nieces[3] = daughters[2] ^ daughters[3]

	// 2 Witnesses & Judge
	rw := nieces[0] ^ nieces[1]
	lw := nieces[2] ^ nieces[3]
	judge := rw ^ lw

	codes := []int{mothers[0], mothers[1], mothers[2], mothers[3], rw, lw, judge}
	names := []string{
		"1. Мать I (Начало)", "2. Мать II (Ресурс)", "3. Мать III (Среда)", "4. Мать IV (Итог базы)",
		"5. Правый Свидетель (Прошлое)", "6. Левый Свидетель (Будущее)", "7. Судья (Главный вердикт)",
	}
	items := make([]DivinationCard, 0, len(codes))
	for i, code := range codes {
		fig := geomancyByCode(code)
		items = append(items, DivinationCard{
			Position:        i + 1,
			PositionName:    names[i],
			PositionMeaning: "Фигура геомантического Щита",
			ID:              fmt.Sprintf("geo_%d", code),
			Name:            fig.Name,
			Symbol:          fig.Symbol,
			Element:         fig.Element,
			Number:          code,
			Keywords:        fig.Element,
			Meaning:         fig.Meaning,
			Advice:          fig.Advice,
		})
	}
	jFig := geomancyByCode(judge)

	return DivinationResult{
		System:     "geomancy",
		SystemName: "Геомантия (16 фигур, расклад «Щит»)",
		Spread:     "shield",
		SpreadName: "Геомантический Щит (Матери → Свидетели → Судья)",
		Mode:       req.Mode,
		Question:   req.Question,
		CreatedAt:  now,
		Sky:        sky,
		Items:      items,
		Synthesis:  fmt.Sprintf("Судья Щита — %s (%s): %s Совет: %s", jFig.Name, jFig.Element, jFig.Meaning, jFig.Advice),
	}, nil
}
