package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nazarkrasuk68-ui/country-population-analyzer/analyzer"
)

func TestMarshalAndLoadDataset_PreservesOrderDuplicatesAndSeedZero(t *testing.T) {
	series, err := analyzer.NewPopulationSeries("Україна", []int{41000, 3800, 41000, 72000, 15000})
	if err != nil {
		t.Fatal(err)
	}
	fetched := time.Date(2026, 12, 27, 14, 0, 0, 0, time.FixedZone("EET", 2*3600))
	var zeroSeed int64 = 0

	raw, err := MarshalDataset(series, fetched, &zeroSeed)
	if err != nil {
		t.Fatalf("помилка серіалізації: %v", err)
	}

	loaded, err := LoadDataset(strings.NewReader(string(raw)))
	if err != nil {
		t.Fatalf("помилка десеріалізації: %v", err)
	}

	if loaded.Seed == nil || *loaded.Seed != 0 {
		t.Fatalf("очікувався seed=0, отримано: %v", loaded.Seed)
	}
	if loaded.Origin != ExpectedOrigin {
		t.Fatalf("очікувалось походження %q, отримано %q", ExpectedOrigin, loaded.Origin)
	}
	if !loaded.FetchedAt.Equal(fetched) {
		t.Fatalf("час не зберігся: %v != %v", loaded.FetchedAt, fetched)
	}

	gotVals := loaded.Series.Values()
	wantVals := []analyzer.Population{41000, 3800, 41000, 72000, 15000}
	for i := range wantVals {
		if gotVals[i] != wantVals[i] {
			t.Fatalf("порядок/значення на індексі %d змінено: %d != %d", i, gotVals[i], wantVals[i])
		}
	}
}

func TestMarshalWithoutSeed_DistinguishesNilFromZero(t *testing.T) {
	series, _ := analyzer.NewPopulationSeries("Польща", []int{100, 200, 300, 400, 500})
	raw, err := MarshalDataset(series, time.Now().UTC(), nil)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadDataset(strings.NewReader(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Seed != nil {
		t.Fatalf("очікувався nil seed, отримано %d", *loaded.Seed)
	}
}

func TestLoadDataset_InvalidCases(t *testing.T) {
	baseValid := `{
		"schemaVersion": 1,
		"variant": "variant-9-population",
		"subject": "Україна",
		"unit": "тис. осіб",
		"origin": "generator",
		"fetchedAt": "2026-12-27T12:00:00Z",
		"values": [100, 200, 300, 400, 500]
	}`

	cases := map[string]string{
		"empty":          "",
		"broken_json":    "{bad",
		"second_doc":     baseValid + ` {"extra": 1}`,
		"trailing_text":  baseValid + ` зайвий текст`,
		"unknown_field":  strings.Replace(baseValid, `"subject":`, `"unknown": 123, "subject":`, 1),
		"wrong_schema":   strings.Replace(baseValid, `"schemaVersion": 1`, `"schemaVersion": 99`, 1),
		"wrong_variant":  strings.Replace(baseValid, `"variant-9-population"`, `"variant-1-other"`, 1),
		"bad_time":       strings.Replace(baseValid, `"2026-12-27T12:00:00Z"`, `"27.12.2026"`, 1),
		"empty_subject":  strings.Replace(baseValid, `"Україна"`, `"   "`, 1),
		"too_few_4":      strings.Replace(baseValid, `[100, 200, 300, 400, 500]`, `[100, 200, 300, 400]`, 1),
		"negative_val":   strings.Replace(baseValid, `[100, 200, 300, 400, 500]`, `[100, -5, 300, 400, 500]`, 1),
		"wrong_type":     strings.Replace(baseValid, `[100, 200, 300, 400, 500]`, `["100", 200, 300, 400, 500]`, 1),
		"count_mismatch": strings.Replace(baseValid, `"values":`, `"count": 6, "values":`, 1),
		"exceeds_1mib":   strings.Repeat(" ", MaxInputBytes+1),
	}

	for name, payload := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := LoadDataset(strings.NewReader(payload)); err == nil {
				t.Fatalf("кейс %q мав завершитися помилкою, але пройшов валідацію", name)
			}
		})
	}
}

func TestWriteNewFile_ProtectsExistingAndMissingParent(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, "existing.json")
	if err := WriteNewFile(existing, []byte("початковий вміст")); err != nil {
		t.Fatal(err)
	}

	if err := WriteNewFile(existing, []byte("новий вміст")); err == nil {
		t.Fatal("очікувалась відмова при перезаписі наявного файла")
	}

	got, err := os.ReadFile(existing)
	if err != nil || string(got) != "початковий вміст" {
		t.Fatalf("наявний файл було змінено: %q", string(got))
	}

	missingParent := filepath.Join(dir, "no_such_dir", "out.json")
	if err := WriteNewFile(missingParent, []byte("дані")); err == nil {
		t.Fatal("очікувалась помилка при відсутньому батьківському каталозі")
	}
}
