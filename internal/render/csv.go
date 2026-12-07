package render

import (
	"bytes"
	"encoding/csv"
	"fmt"

	"astro-service/internal/domain"
)

// RenderPositionsCSV exports planet positions as a CSV string.
func RenderPositionsCSV(res domain.ChartResult) (string, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"Body", "Symbol", "Sign", "DegreeInSign", "Decan", "Longitude", "Declination", "OutOfBounds", "Stationary", "Element", "Modality", "House", "Dignity", "AfetikaScore", "Nakshatra", "Pada"}); err != nil {
		return "", err
	}
	for _, p := range res.Positions {
		row := []string{
			p.Name,
			p.Symbol,
			p.SignName,
			fmt.Sprintf("%.2f", p.DegreeInSign),
			fmt.Sprintf("%d", p.Decan),
			fmt.Sprintf("%.2f", p.Longitude),
			fmt.Sprintf("%.2f", p.Declination),
			fmt.Sprintf("%t", p.OutOfBounds),
			fmt.Sprintf("%t", p.Stationary),
			string(p.Element),
			string(p.Modality),
			fmt.Sprintf("%d", p.House),
			p.Dignity,
			fmt.Sprintf("%d", p.AfetikaScore),
			p.Nakshatra,
			fmt.Sprintf("%d", p.Pada),
		}
		if err := w.Write(row); err != nil {
			return "", err
		}
	}
	w.Flush()
	return buf.String(), w.Error()
}

// RenderAspectsCSV exports computed aspects as a CSV string.
func RenderAspectsCSV(res domain.ChartResult) (string, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"BodyA", "Aspect", "Group", "BodyB", "Angle", "Orb", "ExactnessPct", "Harmonic"}); err != nil {
		return "", err
	}
	for _, a := range res.Aspects {
		row := []string{
			a.BodyA,
			a.Name,
			a.Group,
			a.BodyB,
			fmt.Sprintf("%.0f", a.Angle),
			fmt.Sprintf("%.2f", a.Orb),
			fmt.Sprintf("%.1f", a.Exactness),
			fmt.Sprintf("%t", a.Harmonic),
		}
		if err := w.Write(row); err != nil {
			return "", err
		}
	}
	w.Flush()
	return buf.String(), w.Error()
}
