package report

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"strconv"
	"time"

	"github.com/nazarkrasuk68-ui/country-population-analyzer/analyzer"
)

//go:embed report.tmpl.html
var defaultTemplateSource string

type ValueRow struct {
	Position int
	Value    int
}

type CategoryRow struct {
	Name      string
	RangeHint string
	Count     int
}

type DuplicateRow struct {
	Value     int
	Frequency int
}

type HTMLViewModel struct {
	ReportTitle     string
	VariantName     string
	Subject         string
	Origin          string
	RunMode         string
	Unit            string
	SeedLabel       string
	FetchedAt       string
	GeneratedAt     string
	Count           int
	Sum             int
	Min             int
	Max             int
	AvgFormatted    string
	Categories      []CategoryRow
	HasDuplicates   bool
	TotalDuplicates int
	Duplicates      []DuplicateRow
	Items           []ValueRow
}

func BuildViewModel(
	analysis analyzer.AnalysisReport,
	origin string,
	runMode string,
	unit string,
	seed *int64,
	fetchedAt time.Time,
	generatedAt time.Time,
) HTMLViewModel {
	seedLabel := "не задано (випадковий)"
	if seed != nil {
		seedLabel = strconv.FormatInt(*seed, 10)
	}

	items := make([]ValueRow, len(analysis.Values))
	for i, v := range analysis.Values {
		items[i] = ValueRow{
			Position: i + 1,
			Value:    int(v),
		}
	}

	rangeHints := map[string]string{
		"Мала країна":        "1 – 5 000",
		"Середня країна":     "5 001 – 25 000",
		"Велика країна":      "25 001 – 60 000",
		"Дуже велика країна": "> 60 000",
	}

	categories := make([]CategoryRow, len(analysis.Categories))
	for i, c := range analysis.Categories {
		categories[i] = CategoryRow{
			Name:      c.Name,
			RangeHint: rangeHints[c.Name],
			Count:     c.Count,
		}
	}

	duplicates := make([]DuplicateRow, len(analysis.Duplicates))
	for i, d := range analysis.Duplicates {
		duplicates[i] = DuplicateRow{
			Value:     int(d.Value),
			Frequency: d.Frequency,
		}
	}

	return HTMLViewModel{
		ReportTitle:     "Звіт аналізу чисельності населення",
		VariantName:     "Варіант 9 • Аналізатор населення країн",
		Subject:         analysis.Country,
		Origin:          origin,
		RunMode:         runMode,
		Unit:            unit,
		SeedLabel:       seedLabel,
		FetchedAt:       fetchedAt.Format(time.RFC3339),
		GeneratedAt:     generatedAt.UTC().Format(time.RFC3339),
		Count:           analysis.Count,
		Sum:             int(analysis.Sum),
		Min:             int(analysis.Min),
		Max:             int(analysis.Max),
		AvgFormatted:    fmt.Sprintf("%.2f", analysis.Avg),
		Categories:      categories,
		HasDuplicates:   len(duplicates) > 0,
		TotalDuplicates: analysis.TotalDuplicates,
		Duplicates:      duplicates,
		Items:           items,
	}
}

func RenderHTML(vm HTMLViewModel) ([]byte, error) {
	return RenderHTMLWithTemplate(defaultTemplateSource, vm)
}

func RenderHTMLWithTemplate(tmplSource string, vm HTMLViewModel) ([]byte, error) {
	tmpl, err := template.New("report").Option("missingkey=error").Parse(tmplSource)
	if err != nil {
		return nil, fmt.Errorf("помилка розбору HTML-шаблону: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, vm); err != nil {
		return nil, fmt.Errorf("помилка виконання HTML-шаблону: %w", err)
	}

	return buf.Bytes(), nil
}
