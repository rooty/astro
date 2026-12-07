package divination

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	mathrand "math/rand"
	"strings"
	"time"

	"astro-service/internal/astro"
)

type rngSource interface {
	Intn(n int) int
}

type cryptoRNG struct{}

func (cryptoRNG) Intn(n int) int {
	if n <= 1 {
		return 0
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return int(time.Now().UnixNano() % int64(n))
	}
	v := binary.BigEndian.Uint64(b[:])
	return int(v % uint64(n))
}

func newRNG(req DivinationRequest, now time.Time) rngSource {
	if req.Mode == "daily" {
		seedStr := fmt.Sprintf("%s|%s|%s|%s|%s",
			now.UTC().Format("2006-01-02"),
			strings.TrimSpace(req.ProfileID),
			req.System,
			req.Spread,
			strings.TrimSpace(req.Question),
		)
		sum := sha256.Sum256([]byte(seedStr))
		seed := int64(binary.BigEndian.Uint64(sum[:8]))
		return mathrand.New(mathrand.NewSource(seed))
	}
	return cryptoRNG{}
}

// AllSpreads returns all available spreads across Tarot, Runes, I-Ching, and AstroDice.
func AllSpreads() []SpreadOption {
	out := make([]SpreadOption, 0, len(tarotSpreads)+len(runeSpreads)+len(lenormandSpreads)+len(macSpreads)+len(playingSpreads)+3)
	out = append(out, tarotSpreads...)
	out = append(out, runeSpreads...)
	out = append(out, lenormandSpreads...)
	out = append(out, macSpreads...)
	out = append(out, playingSpreads...)
	out = append(out,
		SpreadOption{ID: "shield", System: "geomancy", Name: "Геомантический щит (4 Матери → Свидетели → Судья)", Count: 7, Description: "Древний арабско-европейский оракул: 4 Матери, 2 Свидетеля и Судья."},
		SpreadOption{ID: "coins_6", System: "iching", Name: "Бросок 3 монет (6 линий)", Count: 6, Description: "Классическая гексаграмма И-Цзин с учётом старых (меняющихся) и скрытой ядерной линий."},
		SpreadOption{ID: "three_dice", System: "astrodice", Name: "Бросок 3 костей (Планета + Знак + Дом)", Count: 3, Description: "Быстрый астрологический ответ: Что действует (Планета), Как проявляется (Знак) и Где реализуется (Дом)."},
	)
	return out
}

// SpreadsForSystem returns the spreads belonging to a given system ("tarot", "runes", "iching", "astrodice").
func SpreadsForSystem(system string) []SpreadOption {
	var out []SpreadOption
	for _, s := range AllSpreads() {
		if s.System == system {
			out = append(out, s)
		}
	}
	return out
}

// Cast performs a divination reading for the requested system and spread.
func Cast(req DivinationRequest) (DivinationResult, error) {
	now := req.At.UTC()
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if req.System == "" {
		req.System = "tarot"
	}
	if req.Mode == "" {
		req.Mode = "live"
	}
	rng := newRNG(req, now)
	sky := ComputeSkyBackdrop(now)

	var res DivinationResult
	var err error
	switch strings.ToLower(strings.TrimSpace(req.System)) {
	case "tarot":
		res, err = castTarot(req, now, sky, rng)
	case "runes":
		res, err = castRunes(req, now, sky, rng)
	case "iching":
		res, err = castIChing(req, now, sky, rng)
	case "astrodice":
		res, err = castAstroDice(req, now, sky, rng)
	case "lenormand":
		res, err = castLenormand(req, now, sky, rng)
	case "mac":
		res, err = castMAC(req, now, sky, rng)
	case "geomancy":
		res, err = castGeomancy(req, now, sky, rng)
	case "playing":
		res, err = castPlayingCards(req, now, sky, rng)
	default:
		return DivinationResult{}, fmt.Errorf("неизвестная система гадания: %s", req.System)
	}
	if err != nil {
		return DivinationResult{}, err
	}
	if req.Significator != "" {
		res.Significator = req.Significator
	}
	return res, nil
}

// ComputeSkyBackdrop computes real-time Moon phase, lunar day, Moon sign, and retrograde planets at time t.
func ComputeSkyBackdrop(t time.Time) SkyBackdrop {
	jd := astro.JulianDay(t.UTC())
	lons := astro.ComputeTropicalLongitudes(jd)
	before := astro.ComputeTropicalLongitudes(jd - 0.25)
	after := astro.ComputeTropicalLongitudes(jd + 0.25)

	sunLon := lons["sun"]
	moonLon := lons["moon"]
	phaseAngle := astro.NormalizeDeg(moonLon - sunLon)
	lunarDay := int(math.Floor(phaseAngle/12.0)) + 1
	if lunarDay < 1 {
		lunarDay = 1
	} else if lunarDay > 30 {
		lunarDay = 30
	}

	var phaseName string
	switch {
	case phaseAngle < 22.5 || phaseAngle >= 337.5:
		phaseName = "Новолуние"
	case phaseAngle < 67.5:
		phaseName = "Растущий серп"
	case phaseAngle < 112.5:
		phaseName = "Первая четверть"
	case phaseAngle < 157.5:
		phaseName = "Растущая Луна"
	case phaseAngle < 202.5:
		phaseName = "Полнолуние"
	case phaseAngle < 247.5:
		phaseName = "Убывающая Луна"
	case phaseAngle < 292.5:
		phaseName = "Последняя четверть"
	default:
		phaseName = "Старая Луна"
	}

	moonSignIdx := int(moonLon/30.0) % 12
	moonSign := astro.Signs[moonSignIdx].Symbol + " " + astro.Signs[moonSignIdx].Name

	var retro []string
	for _, b := range astro.Bodies {
		if b.ID == "sun" || b.ID == "moon" {
			continue
		}
		diff := after[b.ID] - before[b.ID]
		for diff > 180 {
			diff -= 360
		}
		for diff < -180 {
			diff += 360
		}
		if diff < 0 {
			retro = append(retro, b.Name+" ℞")
		}
	}

	note := fmt.Sprintf("Луна в знаке %s (%s, %d-й лунный день)", moonSign, phaseName, lunarDay)
	if len(retro) > 0 {
		note += " · Ретро: " + strings.Join(retro, ", ")
	} else {
		note += " · Все планеты директны"
	}

	return SkyBackdrop{
		Timestamp:    t.UTC().Format("2006-01-02 15:04 UTC"),
		MoonPhase:    phaseName,
		LunarDay:     lunarDay,
		MoonSign:     moonSign,
		RetroPlanets: retro,
		Note:         note,
	}
}
