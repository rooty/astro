package algorithms

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"astro-service/internal/astro"
	"astro-service/internal/domain"
)

type stemSpec struct {
	Char     string
	Name     string
	Element  string
	Polarity string
}

type branchSpec struct {
	Char    string
	Name    string
	Animal  string
	Element string
}

var heavenlyStems = [10]stemSpec{
	{Char: "甲", Name: "Цзя", Element: "Дерево", Polarity: "Ян"},
	{Char: "乙", Name: "И", Element: "Дерево", Polarity: "Инь"},
	{Char: "丙", Name: "Бин", Element: "Огонь", Polarity: "Ян"},
	{Char: "丁", Name: "Дин", Element: "Огонь", Polarity: "Инь"},
	{Char: "戊", Name: "У", Element: "Земля", Polarity: "Ян"},
	{Char: "己", Name: "Цзи", Element: "Земля", Polarity: "Инь"},
	{Char: "庚", Name: "Гэн", Element: "Металл", Polarity: "Ян"},
	{Char: "辛", Name: "Синь", Element: "Металл", Polarity: "Инь"},
	{Char: "壬", Name: "Жэнь", Element: "Вода", Polarity: "Ян"},
	{Char: "癸", Name: "Гуй", Element: "Вода", Polarity: "Инь"},
}

var earthlyBranches = [12]branchSpec{
	{Char: "子", Name: "Цзы", Animal: "Крыса", Element: "Вода"},
	{Char: "丑", Name: "Чоу", Animal: "Бык", Element: "Земля"},
	{Char: "寅", Name: "Инь", Animal: "Тигр", Element: "Дерево"},
	{Char: "卯", Name: "Мао", Animal: "Кролик", Element: "Дерево"},
	{Char: "辰", Name: "Чэнь", Animal: "Дракон", Element: "Земля"},
	{Char: "巳", Name: "Сы", Animal: "Змея", Element: "Огонь"},
	{Char: "午", Name: "У", Animal: "Лошадь", Element: "Огонь"},
	{Char: "未", Name: "Вэй", Animal: "Коза", Element: "Земля"},
	{Char: "申", Name: "Шэнь", Animal: "Обезьяна", Element: "Металл"},
	{Char: "酉", Name: "Ю", Animal: "Петух", Element: "Металл"},
	{Char: "戌", Name: "Сюй", Animal: "Собака", Element: "Земля"},
	{Char: "亥", Name: "Хай", Animal: "Свинья", Element: "Вода"},
}

// ComputeBaZi calculates the Chinese Four Pillars of Destiny (BaZi) and Wu Xing 5-Element balance.
func ComputeBaZi(birthTime time.Time, localDate string, timeUnknown bool) *domain.BaZiInfo {
	bd := parseCalendarDate(birthTime, localDate)
	jd := astro.JulianDay(birthTime.UTC())
	sunLon := astro.ComputeTropicalLongitudes(jd)["sun"]

	// Solar Year starts at Li Chun (315° tropical Sun longitude)
	solarYear := bd.Year()
	if (bd.Month() == time.January || bd.Month() == time.February) && sunLon >= 270.0 && sunLon < 315.0 {
		solarYear--
	}
	yStem := ((solarYear-4)%10 + 10) % 10
	yBranch := ((solarYear-4)%12 + 12) % 12

	// Solar Month index 0..11 starting from Tiger (寅, index 2) at 315°
	monthIdx := int(astro.NormalizeDeg(sunLon-315.0)/30.0) % 12
	mBranch := (2 + monthIdx) % 12
	mStem := ((yStem%5)*2 + 2 + monthIdx) % 10

	// Exact Day Pillar from Julian Day Number (verified: 2000-01-01 = JDN 2451545 -> 戊午)
	jdn := int(math.Floor(astro.JulianDay(time.Date(bd.Year(), bd.Month(), bd.Day(), 12, 0, 0, 0, time.UTC)) + 0.5))
	dStem := ((jdn+9)%10 + 10) % 10
	dBranch := ((jdn+1)%12 + 12) % 12

	makePillar := func(label string, sIdx, bIdx int) domain.BaZiPillar {
		st := heavenlyStems[sIdx]
		br := earthlyBranches[bIdx]
		return domain.BaZiPillar{
			Label:         label,
			Stem:          fmt.Sprintf("%s %s", st.Char, st.Name),
			StemElement:   st.Element,
			StemPolarity:  st.Polarity,
			Branch:        fmt.Sprintf("%s %s", br.Char, br.Name),
			BranchAnimal:  br.Animal,
			BranchElement: br.Element,
		}
	}

	pillars := []domain.BaZiPillar{
		makePillar("Год", yStem, yBranch),
		makePillar("Месяц", mStem, mBranch),
		makePillar("День (Личность)", dStem, dBranch),
	}

	if !timeUnknown {
		// Use local hour if birthTime has time; note UTC hour fallback if localDate is same
		hr := birthTime.Hour()
		hBranch := ((hr + 1) / 2) % 12
		hStem := ((dStem%5)*2 + hBranch) % 10
		pillars = append(pillars, makePillar("Час", hStem, hBranch))
	}

	wuxing := map[string]int{
		"Дерево": 0,
		"Огонь":  0,
		"Земля":  0,
		"Металл": 0,
		"Вода":   0,
	}
	for _, p := range pillars {
		wuxing[p.StemElement]++
		wuxing[p.BranchElement]++
	}

	// 8 Ten-Year Luck Cycles (Da Yun) advancing from Month Pillar
	forward := (yStem % 2) == 0 // Yang year forward, Yin year backward (simplified general rule)
	luck := make([]domain.BaZiLuckCycle, 0, 8)
	for i := 1; i <= 8; i++ {
		delta := i
		if !forward {
			delta = -i
		}
		ls := ((mStem+delta)%10 + 10) % 10
		lb := ((mBranch+delta)%12 + 12) % 12
		st := heavenlyStems[ls]
		br := earthlyBranches[lb]
		luck = append(luck, domain.BaZiLuckCycle{
			AgeRange: fmt.Sprintf("%d–%d лет", (i-1)*10+5, i*10+4),
			Pillar:   fmt.Sprintf("%s%s (%s / %s)", st.Char, br.Char, st.Name, br.Animal),
			Element:  st.Element + " + " + br.Element,
		})
	}

	dm := heavenlyStems[dStem]
	var missing []string
	for _, el := range []string{"Дерево", "Огонь", "Земля", "Металл", "Вода"} {
		if wuxing[el] == 0 {
			missing = append(missing, el)
		}
	}
	sort.Strings(missing)
	summary := fmt.Sprintf("Господин Дня — %s %s (%s %s).", dm.Char, dm.Name, dm.Element, dm.Polarity)
	if len(missing) > 0 {
		summary += " Отсутствующие элементы У-Син: " + strings.Join(missing, ", ") + "."
	} else {
		summary += " Все 5 стихий У-Син присутствуют в карте."
	}

	return &domain.BaZiInfo{
		DayMaster:        fmt.Sprintf("%s %s (%s %s)", dm.Char, dm.Name, dm.Element, dm.Polarity),
		DayMasterElement: dm.Element,
		Pillars:          pillars,
		WuXing:           wuxing,
		LuckCycles:       luck,
		Summary:          summary,
	}
}
