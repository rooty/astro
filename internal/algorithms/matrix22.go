package algorithms

import (
	"fmt"
	"math"
	"time"

	"astro-service/internal/astro"
	"astro-service/internal/domain"
)

// Reduce22 reduces a non-negative integer to the [1..22] Arcana range by summing decimal digits while > 22.
func Reduce22(n int) int {
	if n < 0 {
		n = -n
	}
	if n == 0 {
		return 22
	}
	for n > 22 {
		sum := 0
		for x := n; x > 0; x /= 10 {
			sum += x % 10
		}
		n = sum
	}
	return n
}

func sumDigits(n int) int {
	if n < 0 {
		n = -n
	}
	sum := 0
	for x := n; x > 0; x /= 10 {
		sum += x % 10
	}
	return sum
}

func parseCalendarDate(t time.Time, localStr string) time.Time {
	if localStr != "" {
		if parsed, err := time.Parse("2006-01-02", localStr); err == nil {
			return parsed
		}
	}
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
}

// ComputeDestinyMatrix calculates the full 22-Arcana Matrix of Destiny for a birth date and event date.
func ComputeDestinyMatrix(birthTime time.Time, localBirth string, eventTime time.Time) *domain.DestinyMatrixInfo {
	bd := parseCalendarDate(birthTime, localBirth)
	ev := parseCalendarDate(eventTime, "")

	a := Reduce22(bd.Day())
	b := Reduce22(int(bd.Month()))
	c := Reduce22(sumDigits(bd.Year()))
	d := Reduce22(a + b + c)
	center := Reduce22(a + b + c + d)

	e := Reduce22(a + b)
	f := Reduce22(b + c)
	g := Reduce22(c + d)
	h := Reduce22(d + a)

	mat := &domain.DestinyMatrixInfo{
		A:      a,
		B:      b,
		C:      c,
		D:      d,
		Center: center,
		E:      e,
		F:      f,
		G:      g,
		H:      h,
	}
	populateMatrixDerived(mat, bd, ev)
	return mat
}

// ComputeDestinyMatrixCompat calculates the combined Compatibility Matrix of Destiny for two birth dates.
func ComputeDestinyMatrixCompat(birth1 time.Time, local1 string, birth2 time.Time, local2 string, eventTime time.Time) *domain.DestinyMatrixInfo {
	bd1 := parseCalendarDate(birth1, local1)
	bd2 := parseCalendarDate(birth2, local2)
	ev := parseCalendarDate(eventTime, "")

	m1 := ComputeDestinyMatrix(bd1, "", ev)
	m2 := ComputeDestinyMatrix(bd2, "", ev)

	mat := &domain.DestinyMatrixInfo{
		IsCompatibility: true,
		PartnerLabel:    bd2.Format("2006-01-02"),
		A:               Reduce22(m1.A + m2.A),
		B:               Reduce22(m1.B + m2.B),
		C:               Reduce22(m1.C + m2.C),
		D:               Reduce22(m1.D + m2.D),
		Center:          Reduce22(m1.Center + m2.Center),
		E:               Reduce22(m1.E + m2.E),
		F:               Reduce22(m1.F + m2.F),
		G:               Reduce22(m1.G + m2.G),
		H:               Reduce22(m1.H + m2.H),
	}
	populateMatrixDerived(mat, bd1, ev)

	loveA := astro.LookupArcana(mat.LoveN)
	moneyA := astro.LookupArcana(mat.MoneyO)
	parentA := astro.LookupArcana(mat.A1)
	mat.CompatContexts = []domain.MatrixCompatibilityContext{
		{
			Title:   "Пара и любовь",
			Triplet: fmt.Sprintf("%d — %d — %d (Центр %d)", mat.D2, mat.LoveN, mat.BalanceM, mat.Center),
			Summary: fmt.Sprintf("Ведущая энергия союза (%d %s): %s", mat.LoveN, loveA.Name, loveA.Love),
		},
		{
			Title:   "Бизнес и финансы",
			Triplet: fmt.Sprintf("%d — %d — %d (Соц. %d)", mat.C2, mat.MoneyO, mat.BalanceM, mat.Purpose2),
			Summary: fmt.Sprintf("Денежный фокус пары (%d %s): %s", mat.MoneyO, moneyA.Name, moneyA.Money),
		},
		{
			Title:   "Родитель — ребёнок",
			Triplet: fmt.Sprintf("%d — %d — %d (Талант %d)", mat.A, mat.A1, mat.A2, mat.B),
			Summary: fmt.Sprintf("Урок детско-родительской связи (%d %s): %s", mat.A1, parentA.Name, parentA.WorkOut),
		},
	}
	return mat
}

func populateMatrixDerived(mat *domain.DestinyMatrixInfo, bd, ev time.Time) {
	// Inner rays
	mat.A2 = Reduce22(mat.A + mat.Center)
	mat.A1 = Reduce22(mat.A + mat.A2)
	mat.A3 = Reduce22(mat.A2 + mat.Center)

	mat.B2 = Reduce22(mat.B + mat.Center)
	mat.B1 = Reduce22(mat.B + mat.B2)
	mat.B3 = Reduce22(mat.B2 + mat.Center)

	mat.C2 = Reduce22(mat.C + mat.Center)
	mat.C1 = Reduce22(mat.C + mat.C2)

	mat.D2 = Reduce22(mat.D + mat.Center)
	mat.D1 = Reduce22(mat.D + mat.D2)

	mat.E2 = Reduce22(mat.E + mat.Center)
	mat.E1 = Reduce22(mat.E + mat.E2)
	mat.F2 = Reduce22(mat.F + mat.Center)
	mat.F1 = Reduce22(mat.F + mat.F2)
	mat.G2 = Reduce22(mat.G + mat.Center)
	mat.G1 = Reduce22(mat.G + mat.G2)
	mat.H2 = Reduce22(mat.H + mat.Center)
	mat.H1 = Reduce22(mat.H + mat.H2)

	// Love & Money diagonal
	mat.BalanceM = Reduce22(mat.D2 + mat.C2)
	mat.LoveN = Reduce22(mat.D2 + mat.BalanceM)
	mat.MoneyO = Reduce22(mat.BalanceM + mat.C2)

	// Ancestral codes & 4 Purposes
	mat.AncestralPower = Reduce22(mat.E + mat.F + mat.G + mat.H)
	mat.InnerPowerCode = fmt.Sprintf("%d — %d — %d", mat.Center, mat.AncestralPower, Reduce22(mat.Center+mat.AncestralPower))
	mat.Sky = Reduce22(mat.B + mat.D)
	mat.Earth = Reduce22(mat.A + mat.C)
	mat.Purpose1 = Reduce22(mat.Sky + mat.Earth)
	mat.MaleLine = Reduce22(mat.E + mat.G)
	mat.FemaleLine = Reduce22(mat.F + mat.H)
	mat.Purpose2 = Reduce22(mat.MaleLine + mat.FemaleLine)
	mat.Purpose3 = Reduce22(mat.Purpose1 + mat.Purpose2)
	mat.Purpose4 = Reduce22(mat.Purpose2 + mat.Purpose3)

	// 7-Chakra Health Card
	chakras := []domain.MatrixChakraRow{
		{Number: 7, Name: "Сахасрара", Theme: "Миссия, связь с высшим", Organs: "Волосы, мозг, верхняя часть черепа", Color: "#9333ea", Physics: mat.A, Energy: mat.B},
		{Number: 6, Name: "Аджна", Theme: "Судьба, интуиция, видение", Organs: "Глаза, нервная система, нижняя часть черепа", Color: "#2563eb", Physics: mat.A1, Energy: mat.B1},
		{Number: 5, Name: "Вишудха", Theme: "Самовыражение, голос, творчество", Organs: "Горло, щитовидная железа, плечи, руки", Color: "#06b6d4", Physics: mat.A2, Energy: mat.B2},
		{Number: 4, Name: "Анахата", Theme: "Отношения, любовь, принятие", Organs: "Сердце, лёгкие, бронхи, грудная клетка", Color: "#16a34a", Physics: mat.A3, Energy: mat.B3},
		{Number: 3, Name: "Манипура", Theme: "Статус, воля, управление, деньги", Organs: "ЖКТ, печень, середина позвоночника", Color: "#eab308", Physics: mat.Center, Energy: mat.Center},
		{Number: 2, Name: "Свадхистана", Theme: "Радость, удовольствие, чувственность", Organs: "Почки, надпочечники, репродуктивная система", Color: "#f97316", Physics: mat.C2, Energy: mat.D2},
		{Number: 1, Name: "Муладхара", Theme: "Тело, опора, выживание, материя", Organs: "Ноги, крестец, опорно-двигательный аппарат", Color: "#dc2626", Physics: mat.C, Energy: mat.D},
	}
	var sumPhys, sumEn, sumEm int
	for i := range chakras {
		chakras[i].Emotions = Reduce22(chakras[i].Physics + chakras[i].Energy)
		sumPhys += chakras[i].Physics
		sumEn += chakras[i].Energy
		sumEm += chakras[i].Emotions
	}
	mat.Chakras = chakras
	mat.TotalPhysics = Reduce22(sumPhys)
	mat.TotalEnergy = Reduce22(sumEn)
	mat.TotalEmotions = Reduce22(sumEm)

	// 64-node 80-year octagon perimeter
	mat.YearNodes = buildMatrixYearNodes(mat)

	// Event age & Period Triad (E1, E2=+40y, E3=E1+E2)
	ageFloat := ev.Sub(bd).Hours() / (24.0 * 365.2425)
	if ageFloat < 0 {
		ageFloat = 0
	}
	mat.EventAge = int(math.Floor(ageFloat))
	activeIdx := int(math.Round((math.Mod(ageFloat, 80.0)/80.0)*64.0)) % 64
	if activeIdx < 0 {
		activeIdx = 0
	}
	mat.ActiveNodeIndex = activeIdx
	mat.PeriodE1 = mat.YearNodes[activeIdx].Arcana
	mat.PeriodE2 = mat.YearNodes[(activeIdx+32)%64].Arcana
	mat.PeriodE3 = Reduce22(mat.PeriodE1 + mat.PeriodE2)

	// Calendar energies on event date
	mat.CalendarYearArc = Reduce22(sumDigits(ev.Year()))
	mat.PersonalYearArc = Reduce22(mat.A + mat.B + mat.CalendarYearArc)
	mat.PersonalMonthArc = Reduce22(mat.PersonalYearArc + int(ev.Month()))
	mat.PersonalDayArc = Reduce22(mat.PersonalMonthArc + Reduce22(ev.Day()))

	// Solar birthday window (30 days before .. 12 days after birthday)
	bdayThisYear := time.Date(ev.Year(), bd.Month(), bd.Day(), 0, 0, 0, 0, time.UTC)
	daysFromBday := int(math.Round(ev.Sub(bdayThisYear).Hours() / 24.0))
	if daysFromBday < -180 {
		bdayNext := time.Date(ev.Year()+1, bd.Month(), bd.Day(), 0, 0, 0, 0, time.UTC)
		daysFromBday = int(math.Round(ev.Sub(bdayNext).Hours() / 24.0))
	} else if daysFromBday > 180 {
		bdayPrev := time.Date(ev.Year()-1, bd.Month(), bd.Day(), 0, 0, 0, 0, time.UTC)
		daysFromBday = int(math.Round(ev.Sub(bdayPrev).Hours() / 24.0))
	}
	if daysFromBday < 0 && daysFromBday >= -30 {
		mat.SolarWindowNotice = fmt.Sprintf("Предсолярный месяц (%d дн. до ДР): время подведения итогов года, завершения старых дел и бережного отношения к силам.", -daysFromBday)
	} else if daysFromBday >= 0 && daysFromBday <= 12 {
		dayNum := daysFromBday + 1
		if dayNum > 12 {
			dayNum = 12
		}
		mat.SolarWindowNotice = fmt.Sprintf("Солярная закладка года (%d-й день из 12 после ДР): закладывает %d-й месяц/сферу личного года — важны осознанные шаги и личный вклад.", dayNum, dayNum)
	}

	// Channel triggers
	coreSet := map[int]bool{mat.A: true, mat.B: true, mat.C: true, mat.D: true, mat.Center: true, mat.C2: true, mat.D2: true}
	if coreSet[18] {
		mat.Triggers = append(mat.Triggers, "В ядре матрицы есть 18-я энергия (Луна): повышенная чувствительность к новолуниям, полнолуниям и коридорам затмений; сильная материализация мыслей.")
	}
	if mat.Center == 16 || mat.Center == 18 || mat.Center == 20 || mat.Center == 22 {
		mat.Triggers = append(mat.Triggers, fmt.Sprintf("Особая энергия в центре комфорта (%d): требует осознанной духовной/творческой реализации и внутренней свободы.", mat.Center))
	}
	if coreSet[10] && coreSet[11] {
		mat.Triggers = append(mat.Triggers, "Сочетание 10 и 11 энергий: важно чередовать высокую нагрузку (11) с лёгкостью, потоком и отдыхом (10), не выгорая.")
	}
}

func buildMatrixYearNodes(mat *domain.DestinyMatrixInfo) []domain.MatrixYearNode {
	corners := [8]int{mat.A, mat.E, mat.B, mat.F, mat.C, mat.G, mat.D, mat.H}
	nodes := make([]domain.MatrixYearNode, 0, 64)
	for s := 0; s < 8; s++ {
		left := corners[s]
		right := corners[(s+1)%8]
		mid4 := Reduce22(left + right)
		mid2 := Reduce22(left + mid4)
		mid6 := Reduce22(mid4 + right)
		mid1 := Reduce22(left + mid2)
		mid3 := Reduce22(mid2 + mid4)
		mid5 := Reduce22(mid4 + mid6)
		mid7 := Reduce22(mid6 + right)

		seq := [8]int{left, mid1, mid2, mid3, mid4, mid5, mid6, mid7}
		for k, arc := range seq {
			idx := s*8 + k
			ageStart := float64(idx) * 1.25
			label := fmt.Sprintf("%.0f", ageStart)
			if k != 0 && k != 4 {
				label = fmt.Sprintf("%.1f", ageStart)
			}
			nodes = append(nodes, domain.MatrixYearNode{
				Index:    idx,
				AgeStart: ageStart,
				Label:    label,
				Arcana:   arc,
			})
		}
	}
	return nodes
}
