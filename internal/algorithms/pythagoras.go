package algorithms

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	"astro-service/internal/domain"
)

var pythagorasCellMeta = [9]struct {
	Title   string
	Meaning string
}{
	{Title: "Характер и воля", Meaning: "Лидерство, инициатива, сила эго и целеустремлённость."},
	{Title: "Энергия и харизма", Meaning: "Запас жизненных сил, эмоциональная отдача и притяжение людей."},
	{Title: "Интерес и способности", Meaning: "Любознательность, тяга к знаниям, технике, науке и деталям."},
	{Title: "Здоровье и тело", Meaning: "Физическая выносливость, иммунитет и контакт с материей."},
	{Title: "Логика и интуиция", Meaning: "Аналитика, планирование, чутьё и умение выстраивать связи."},
	{Title: "Труд и мастерство", Meaning: "Способность к созидательному труду, ремеслу и доведению дел до результата."},
	{Title: "Удача и везение", Meaning: "Поток счастливых совпадений, поддержка свыше и интуитивный навигатор."},
	{Title: "Долг и ответственность", Meaning: "Верность слову, доброта, забота о семье и чувство справедливости."},
	{Title: "Память и ум", Meaning: "Скорость усвоения информации, стратегическое мышление и предвидение."},
}

// ComputePythagoras calculates the Pythagoras Psychomatrix (3x3), Fate/Will curve, and Name Numerology.
func ComputePythagoras(birthTime time.Time, localDate, personName string) *domain.PythagorasInfo {
	bd := parseCalendarDate(birthTime, localDate)
	dateStr := bd.Format("02012006") // DDMMYYYY

	w1 := 0
	for _, r := range dateStr {
		w1 += int(r - '0')
	}
	w2 := sumDigits(w1)

	firstNonZero := 1
	dayStr := bd.Format("02")
	for _, r := range dayStr {
		if r != '0' {
			firstNonZero = int(r - '0')
			break
		}
	}
	w3 := w1 - 2*firstNonZero
	if w3 < 0 {
		w3 = -w3
	}
	w4 := sumDigits(w3)

	allDigitsStr := fmt.Sprintf("%s%d%d%d%d", dateStr, w1, w2, w3, w4)
	counts := [10]int{}
	for _, r := range allDigitsStr {
		if r >= '1' && r <= '9' {
			counts[int(r-'0')]++
		}
	}

	cells := make([]domain.PythagorasCell, 0, 9)
	for d := 1; d <= 9; d++ {
		val := "—"
		if counts[d] > 0 {
			val = strings.Repeat(fmt.Sprintf("%d", d), counts[d])
		}
		meta := pythagorasCellMeta[d-1]
		cells = append(cells, domain.PythagorasCell{
			Digit:   d,
			Value:   val,
			Title:   meta.Title,
			Meaning: meta.Meaning,
		})
	}

	lifePath := w1
	for lifePath > 9 && lifePath != 11 && lifePath != 22 {
		lifePath = sumDigits(lifePath)
	}

	lines := []domain.PythagorasLine{
		{Name: "Целеустремлённость (1–4–7)", Count: counts[1] + counts[4] + counts[7], Meaning: "Умение ставить цели и доводить задуманное до конца."},
		{Name: "Семья (2–5–8)", Count: counts[2] + counts[5] + counts[8], Meaning: "Готовность к близким отношениям и семейной опоре."},
		{Name: "Стабильность (3–6–9)", Count: counts[3] + counts[6] + counts[9], Meaning: "Приверженность привычкам, системе и устойчивости."},
		{Name: "Самооценка (1–2–3)", Count: counts[1] + counts[2] + counts[3], Meaning: "Проявление личности и уверенность в себе."},
		{Name: "Быт и финансы (4–5–6)", Count: counts[4] + counts[5] + counts[6], Meaning: "Способность обеспечивать семью и материальную базу."},
		{Name: "Талант (7–8–9)", Count: counts[7] + counts[8] + counts[9], Meaning: "Творческий и интеллектуальный потенциал."},
		{Name: "Духовность (1–5–9)", Count: counts[1] + counts[5] + counts[9], Meaning: "Поиск смысла, ценностей и внутреннего стержня."},
		{Name: "Темперамент (3–5–7)", Count: counts[3] + counts[5] + counts[7], Meaning: "Энергетика чувств и эмоциональный отклик."},
	}

	// 7-point Fate & Will curves (ages 0, 12, 24, 36, 48, 60, 72)
	fateNum := bd.Day() * int(bd.Month()) * bd.Year()
	fateDigits := toCurveDigits(fateNum, 7)

	noZeroInt := func(n int) int {
		s := strings.ReplaceAll(fmt.Sprintf("%d", n), "0", "1")
		res := 0
		for _, r := range s {
			res = res*10 + int(r-'0')
		}
		return res
	}
	willNum := noZeroInt(bd.Day()) * noZeroInt(int(bd.Month())) * noZeroInt(bd.Year())
	willDigits := toCurveDigits(willNum, 7)

	info := &domain.PythagorasInfo{
		WorkingNumbers: [4]int{w1, w2, w3, w4},
		LifePath:       lifePath,
		Cells:          cells,
		Lines:          lines,
		FateCurve:      fateDigits,
		WillCurve:      willDigits,
	}

	if strings.TrimSpace(personName) != "" {
		num := computeNameNumber(personName)
		if num > 0 {
			info.NameNumber = num
			info.NameSummary = fmt.Sprintf("Число имени «%s» = %d (%s).", strings.TrimSpace(personName), num, pythagorasCellMeta[num-1].Title)
		}
	}

	return info
}

func toCurveDigits(val int, targetLen int) []int {
	s := fmt.Sprintf("%d", val)
	out := make([]int, 0, targetLen)
	for _, r := range s {
		out = append(out, int(r-'0'))
	}
	for len(out) < targetLen {
		out = append(out, out[len(out)%len(s)])
	}
	if len(out) > targetLen {
		out = out[:targetLen]
	}
	return out
}

func computeNameNumber(name string) int {
	ruMap := map[rune]int{
		'А': 1, 'И': 1, 'С': 1, 'Ъ': 1,
		'Б': 2, 'Й': 2, 'Т': 2, 'Ы': 2,
		'В': 3, 'К': 3, 'У': 3, 'Ь': 3,
		'Г': 4, 'Л': 4, 'Ф': 4, 'Э': 4,
		'Д': 5, 'М': 5, 'Х': 5, 'Ю': 5,
		'Е': 6, 'Ё': 6, 'Н': 6, 'Ц': 6, 'Я': 6,
		'Ж': 7, 'О': 7, 'Ч': 7,
		'З': 8, 'П': 8, 'Ш': 8,
		'Р': 9, 'Щ': 9,
	}
	sum := 0
	for _, r := range strings.ToUpper(name) {
		if v, ok := ruMap[r]; ok {
			sum += v
		} else if r >= 'A' && r <= 'Z' {
			sum += (int(r-'A') % 9) + 1
		} else if unicode.IsDigit(r) {
			sum += int(r - '0')
		}
	}
	if sum == 0 {
		return 0
	}
	for sum > 9 {
		sum = sumDigits(sum)
	}
	return sum
}
