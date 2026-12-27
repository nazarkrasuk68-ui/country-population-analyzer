package analyzer

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestNewPopulationSeriesAndAnalyze(t *testing.T) {
	tests := []struct {
		name       string
		country    string
		input      []int
		wantErr    bool
		wantReport AnalysisReport
	}{
		{
			name:    "Коректний набір з ЛР2 та одним повтором",
			country: "  Ukraine  ",
			input:   []int{76000, 18000, 3500, 42000, 42000},
			wantErr: false,
			wantReport: AnalysisReport{
				Country: "Ukraine",
				Values:  []Population{76000, 18000, 3500, 42000, 42000},
				Count:   5,
				Sum:     181500,
				Min:     3500,
				Max:     76000,
				Avg:     36300.00,
				Categories: []CategoryStat{
					{Name: "Мала країна", Count: 1},
					{Name: "Середня країна", Count: 1},
					{Name: "Велика країна", Count: 2},
					{Name: "Дуже велика країна", Count: 1},
				},
				Duplicates: []DuplicateStat{
					{Value: 42000, Frequency: 2},
				},
				TotalDuplicates: 1,
			},
		},
		{
			name:    "Межові значення категорій без повторів",
			country: "Poland",
			input:   []int{5000, 5001, 25000, 25001, 60000, 60001},
			wantErr: false,
			wantReport: AnalysisReport{
				Country: "Poland",
				Values:  []Population{5000, 5001, 25000, 25001, 60000, 60001},
				Count:   6,
				Sum:     180003,
				Min:     5000,
				Max:     60001,
				Avg:     30000.50,
				Categories: []CategoryStat{
					{Name: "Мала країна", Count: 1},
					{Name: "Середня країна", Count: 2},
					{Name: "Велика країна", Count: 2},
					{Name: "Дуже велика країна", Count: 1},
				},
				Duplicates:      nil,
				TotalDuplicates: 0,
			},
		},
		{
			name:    "Кілька повторів зі збереженням порядку появи",
			country: "Germany",
			input:   []int{10000, 30000, 10000, 5000, 30000, 30000},
			wantErr: false,
			wantReport: AnalysisReport{
				Country: "Germany",
				Values:  []Population{10000, 30000, 10000, 5000, 30000, 30000},
				Count:   6,
				Sum:     115000,
				Min:     5000,
				Max:     30000,
				Avg:     115000.0 / 6.0,
				Categories: []CategoryStat{
					{Name: "Мала країна", Count: 1},
					{Name: "Середня країна", Count: 2},
					{Name: "Велика країна", Count: 3},
					{Name: "Дуже велика країна", Count: 0},
				},
				Duplicates: []DuplicateStat{
					{Value: 10000, Frequency: 2},
					{Value: 30000, Frequency: 3},
				},
				TotalDuplicates: 2,
			},
		},
		{
			name:    "Помилка: недостатньо елементів (< 5)",
			country: "Ukraine",
			input:   []int{1000, 2000, 3000, 4000},
			wantErr: true,
		},
		{
			name:    "Помилка: порожній зріз",
			country: "Ukraine",
			input:   []int{},
			wantErr: true,
		},
		{
			name:    "Помилка: значення поза діапазоном (<= 0)",
			country: "Ukraine",
			input:   []int{5000, 10000, 0, 20000, 30000},
			wantErr: true,
		},
		{
			name:    "Помилка: порожня назва країни",
			country: "   ",
			input:   []int{5000, 10000, 15000, 20000, 30000},
			wantErr: true,
		},
		{
			name:    "Помилка: назва країни довша за 100 символів",
			country: strings.Repeat("А", 101),
			input:   []int{5000, 10000, 15000, 20000, 30000},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			series, err := NewPopulationSeries(tc.country, tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("очікувалася помилка, але отримано nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("неочікувана помилка: %v", err)
			}

			got := series.Analyze()

			if got.Country != tc.wantReport.Country {
				t.Errorf("Country: очікувалося %q, отримано %q", tc.wantReport.Country, got.Country)
			}
			if !reflect.DeepEqual(got.Values, tc.wantReport.Values) {
				t.Errorf("Values: очікувалося %v, отримано %v", tc.wantReport.Values, got.Values)
			}
			if got.Count != tc.wantReport.Count || got.Sum != tc.wantReport.Sum || got.Min != tc.wantReport.Min || got.Max != tc.wantReport.Max {
				t.Errorf("Stats: очікувалося (Count=%d, Sum=%d, Min=%d, Max=%d), отримано (Count=%d, Sum=%d, Min=%d, Max=%d)",
					tc.wantReport.Count, tc.wantReport.Sum, tc.wantReport.Min, tc.wantReport.Max,
					got.Count, got.Sum, got.Min, got.Max)
			}
			if math.Abs(got.Avg-tc.wantReport.Avg) > 1e-6 {
				t.Errorf("Avg: очікувалося %.6f, отримано %.6f", tc.wantReport.Avg, got.Avg)
			}
			if !reflect.DeepEqual(got.Categories, tc.wantReport.Categories) {
				t.Errorf("Categories: очікувалося %+v, отримано %+v", tc.wantReport.Categories, got.Categories)
			}
			if !reflect.DeepEqual(got.Duplicates, tc.wantReport.Duplicates) {
				t.Errorf("Duplicates: очікувалося %+v, отримано %+v", tc.wantReport.Duplicates, got.Duplicates)
			}
			if got.TotalDuplicates != tc.wantReport.TotalDuplicates {
				t.Errorf("TotalDuplicates: очікувалося %d, отримано %d", tc.wantReport.TotalDuplicates, got.TotalDuplicates)
			}
		})
	}
}
