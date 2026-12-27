package analyzer

import (
	"errors"
	"fmt"
	"strings"
)

const (
	MinCount         = 5
	MaxCount         = 100
	MaxSubjectLength = 100
	MinPopulation    = 1
)

// Population представляє чисельність населення у тисячах осіб.
type Population int

// CategoryStat описує кількість вибірок у певній категорії чисельності.
type CategoryStat struct {
	Name  string
	Count int
}

// DuplicateStat описує повторюване значення населення та частоту його появи.
type DuplicateStat struct {
	Value     Population
	Frequency int
}

// AnalysisReport зберігає повний результат аналізу вибірки.
type AnalysisReport struct {
	Country         string
	Values          []Population
	Count           int
	Sum             Population
	Min             Population
	Max             Population
	Avg             float64
	Categories      []CategoryStat
	Duplicates      []DuplicateStat
	TotalDuplicates int
}

// PopulationSeries інкапсулює валідований набір даних про населення країни.
type PopulationSeries struct {
	country string
	values  []Population
}

// NewPopulationSeries створює валідований набір даних, перевіряючи всі інваріанти.
func NewPopulationSeries(country string, rawValues []int) (PopulationSeries, error) {
	cleanCountry := strings.TrimSpace(country)
	if cleanCountry == "" {
		return PopulationSeries{}, errors.New("назва країни не може бути порожньою")
	}
	if len([]rune(cleanCountry)) > MaxSubjectLength {
		return PopulationSeries{}, fmt.Errorf("назва країни перевищує %d символів", MaxSubjectLength)
	}
	if len(rawValues) < MinCount || len(rawValues) > MaxCount {
		return PopulationSeries{}, fmt.Errorf("кількість значень має бути від %d до %d, отримано %d", MinCount, MaxCount, len(rawValues))
	}

	values := make([]Population, len(rawValues))
	for i, v := range rawValues {
		if v < MinPopulation {
			return PopulationSeries{}, fmt.Errorf("некоректне значення населення на позиції %d: %d (має бути >= %d)", i, v, MinPopulation)
		}
		values[i] = Population(v)
	}

	return PopulationSeries{
		country: cleanCountry,
		values:  values,
	}, nil
}

// Country повертає очищену назву країни.
func (ps PopulationSeries) Country() string {
	return ps.country
}

// Values повертає копію зрізу значень для захисту внутрішнього стану.
func (ps PopulationSeries) Values() []Population {
	out := make([]Population, len(ps.values))
	copy(out, ps.values)
	return out
}

// Analyze виконує статистичний аналіз, категоризацію та пошук повторів.
func (ps PopulationSeries) Analyze() AnalysisReport {
	minVal, maxVal, sum, avg := ps.calculateStats()
	categories := ps.categorize()
	duplicates, totalDups := ps.findDuplicates()

	return AnalysisReport{
		Country:         ps.country,
		Values:          ps.Values(),
		Count:           len(ps.values),
		Sum:             sum,
		Min:             minVal,
		Max:             maxVal,
		Avg:             avg,
		Categories:      categories,
		Duplicates:      duplicates,
		TotalDuplicates: totalDups,
	}
}

func (ps PopulationSeries) calculateStats() (minVal, maxVal, sum Population, avg float64) {
	minVal = ps.values[0]
	maxVal = ps.values[0]

	for _, v := range ps.values {
		sum += v
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}
	}

	avg = float64(sum) / float64(len(ps.values))
	return minVal, maxVal, sum, avg
}

func (ps PopulationSeries) categorize() []CategoryStat {
	var small, medium, large, veryLarge int

	for _, v := range ps.values {
		switch {
		case v <= 5000:
			small++
		case v <= 25000:
			medium++
		case v <= 60000:
			large++
		default:
			veryLarge++
		}
	}

	return []CategoryStat{
		{Name: "Мала країна", Count: small},
		{Name: "Середня країна", Count: medium},
		{Name: "Велика країна", Count: large},
		{Name: "Дуже велика країна", Count: veryLarge},
	}
}

func (ps PopulationSeries) findDuplicates() ([]DuplicateStat, int) {
	freq := make(map[Population]int, len(ps.values))
	var order []Population

	for _, v := range ps.values {
		if freq[v] == 0 {
			order = append(order, v)
		}
		freq[v]++
	}

	var duplicates []DuplicateStat
	for _, v := range order {
		if freq[v] > 1 {
			duplicates = append(duplicates, DuplicateStat{
				Value:     v,
				Frequency: freq[v],
			})
		}
	}

	return duplicates, len(duplicates)
}
