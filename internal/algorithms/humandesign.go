package algorithms

import (
	"fmt"
	"math"
	"time"

	"astro-service/internal/astro"
	"astro-service/internal/domain"
)

// raveMandalaGates lists the 64 I-Ching gates in zodiacal order starting at 302.0° Tropical (2°00' Aquarius, Gate 41 Line 1).
var raveMandalaGates = [64]int{
	41, 19, 13, 49, 30, 55, 37, 63,
	22, 36, 25, 17, 21, 51, 42, 3,
	27, 24, 2, 23, 8, 20, 16, 35,
	45, 12, 15, 52, 39, 53, 62, 56,
	31, 33, 7, 4, 29, 59, 40, 64,
	47, 6, 46, 18, 48, 57, 32, 50,
	28, 44, 1, 43, 14, 34, 9, 5,
	26, 11, 10, 58, 38, 54, 61, 60,
}

// GateAndLine returns the Human Design I-Ching gate (1..64) and line (1..6) for a tropical ecliptic longitude.
func GateAndLine(tropicalLon float64) (gate int, line int) {
	offset := astro.NormalizeDeg(tropicalLon - 302.0)
	gateIdx := int(offset/5.625) % 64
	line = int(math.Mod(offset, 5.625)/0.9375) + 1
	if line < 1 {
		line = 1
	} else if line > 6 {
		line = 6
	}
	return raveMandalaGates[gateIdx], line
}

// ComputeHumanDesign computes Personality (birth) and Design (-88° solar arc) 64-gate activations.
func ComputeHumanDesign(birthTime time.Time) *domain.HumanDesignInfo {
	designTime := astro.FindSolarArcTime(birthTime.UTC(), 88.0)

	gatesAt := func(t time.Time) []domain.HumanDesignGate {
		jd := astro.JulianDay(t.UTC())
		lons := astro.ComputeTropicalLongitudes(jd)
		northNode := astro.MeanNorthNode(jd)
		southNode := astro.NormalizeDeg(northNode + 180.0)
		earth := astro.NormalizeDeg(lons["sun"] + 180.0)

		items := []struct {
			body   string
			symbol string
			lon    float64
		}{
			{body: "Солнце", symbol: "☉", lon: lons["sun"]},
			{body: "Земля", symbol: "⊕", lon: earth},
			{body: "Сев. Узел", symbol: "☊", lon: northNode},
			{body: "Юж. Узел", symbol: "☋", lon: southNode},
			{body: "Луна", symbol: "☽", lon: lons["moon"]},
			{body: "Меркурий", symbol: "☿", lon: lons["mercury"]},
			{body: "Венера", symbol: "♀", lon: lons["venus"]},
			{body: "Марс", symbol: "♂", lon: lons["mars"]},
			{body: "Юпитер", symbol: "♃", lon: lons["jupiter"]},
			{body: "Сатурн", symbol: "♄", lon: lons["saturn"]},
			{body: "Уран", symbol: "♅", lon: lons["uranus"]},
			{body: "Нептун", symbol: "♆", lon: lons["neptune"]},
			{body: "Плутон", symbol: "♇", lon: lons["pluto"]},
		}

		out := make([]domain.HumanDesignGate, 0, len(items))
		for _, it := range items {
			g, l := GateAndLine(it.lon)
			out = append(out, domain.HumanDesignGate{
				Body:      it.body,
				Symbol:    it.symbol,
				Gate:      g,
				Line:      l,
				Longitude: math.Round(it.lon*100) / 100,
			})
		}
		return out
	}

	pGates := gatesAt(birthTime)
	dGates := gatesAt(designTime)

	return &domain.HumanDesignInfo{
		DesignTime:  designTime,
		Profile:     fmt.Sprintf("%d/%d", pGates[0].Line, dGates[0].Line),
		Cross:       fmt.Sprintf("%d/%d | %d/%d", pGates[0].Gate, pGates[1].Gate, dGates[0].Gate, dGates[1].Gate),
		Personality: pGates,
		Design:      dGates,
	}
}
