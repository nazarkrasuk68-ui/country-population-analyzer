package storage

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/nazarkrasuk68-ui/country-population-analyzer/analyzer"
)

const (
	MaxInputBytes        = 1 << 20 // 1 MiB (1 048 576 байтів)
	CurrentSchemaVersion = 1
	ExpectedVariantID    = "variant-9-population"
	ExpectedOrigin       = "generator"
	ExpectedUnit         = "тис. осіб"
)

// DatasetFile описує контракт збереження первинного набору даних у JSON.
type DatasetFile struct {
	SchemaVersion int    `json:"schemaVersion"`
	Variant       string `json:"variant"`
	Subject       string `json:"subject"`
	Unit          string `json:"unit"`
	Origin        string `json:"origin"`
	FetchedAt     string `json:"fetchedAt"`
	Seed          *int64 `json:"seed,omitempty"`
	Count         *int   `json:"count,omitempty"`
	Values        []int  `json:"values"`
}

// ValidatedDataset містить перевірені метадані та доменний набір.
type ValidatedDataset struct {
	Series    analyzer.PopulationSeries
	Origin    string
	FetchedAt time.Time
	Seed      *int64
	Unit      string
}

// MarshalDataset готує серіалізований JSON у пам'яті з відступами.
func MarshalDataset(series analyzer.PopulationSeries, fetchedAt time.Time, seed *int64) ([]byte, error) {
	rawValues := series.Values()
	intValues := make([]int, len(rawValues))
	for i, v := range rawValues {
		intValues[i] = int(v)
	}
	count := len(intValues)

	var seedCopy *int64
	if seed != nil {
		s := *seed
		seedCopy = &s
	}

	doc := DatasetFile{
		SchemaVersion: CurrentSchemaVersion,
		Variant:       ExpectedVariantID,
		Subject:       series.Country(),
		Unit:          ExpectedUnit,
		Origin:        ExpectedOrigin,
		FetchedAt:     fetchedAt.Format(time.RFC3339),
		Seed:          seedCopy,
		Count:         &count,
		Values:        intValues,
	}

	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("серіалізація JSON: %w", err)
	}
	data = append(data, '\n')
	return data, nil
}

// LoadDataset читає потік (до 1 MiB), перевіряє JSON-контракт та предметні інваріанти.
func LoadDataset(r io.Reader) (ValidatedDataset, error) {
	raw, err := io.ReadAll(io.LimitReader(r, MaxInputBytes+1))
	if err != nil {
		return ValidatedDataset{}, fmt.Errorf("читання даних: %w", err)
	}
	if len(raw) > MaxInputBytes {
		return ValidatedDataset{}, fmt.Errorf("розмір вхідних даних перевищує обмеження %d байтів (1 MiB)", MaxInputBytes)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return ValidatedDataset{}, errors.New("вхідний JSON-файл порожній")
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()

	var doc DatasetFile
	if err := dec.Decode(&doc); err != nil {
		return ValidatedDataset{}, fmt.Errorf("помилка декодування JSON: %w", err)
	}

	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return ValidatedDataset{}, errors.New("після JSON-об'єкта дозволено лише пробільні символи, виявлено зайві дані")
	}

	if doc.SchemaVersion != CurrentSchemaVersion {
		return ValidatedDataset{}, fmt.Errorf("непідтримувана версія схеми: %d (очікується %d)", doc.SchemaVersion, CurrentSchemaVersion)
	}
	if doc.Variant != ExpectedVariantID {
		return ValidatedDataset{}, fmt.Errorf("невідповідний ідентифікатор варіанта: %q (очікується %q)", doc.Variant, ExpectedVariantID)
	}
	if doc.Origin != ExpectedOrigin {
		return ValidatedDataset{}, fmt.Errorf("некоректне походження набору: %q (очікується %q)", doc.Origin, ExpectedOrigin)
	}
	if doc.Unit != ExpectedUnit {
		return ValidatedDataset{}, fmt.Errorf("некоректні одиниці вимірювання: %q (очікується %q)", doc.Unit, ExpectedUnit)
	}
	if doc.FetchedAt == "" {
		return ValidatedDataset{}, errors.New("відсутній обов'язковий час отримання набору fetchedAt")
	}
	fetchedAt, err := time.Parse(time.RFC3339, doc.FetchedAt)
	if err != nil {
		return ValidatedDataset{}, fmt.Errorf("некоректний формат часу fetchedAt (очікується RFC 3339 із часовим поясом): %w", err)
	}
	if doc.Values == nil {
		return ValidatedDataset{}, errors.New("відсутній обов'язковий масив values")
	}
	if doc.Count != nil && *doc.Count != len(doc.Values) {
		return ValidatedDataset{}, fmt.Errorf("невідповідність дубльованого поля count (%d) фактичній кількості значень (%d)", *doc.Count, len(doc.Values))
	}

	series, err := analyzer.NewPopulationSeries(doc.Subject, doc.Values)
	if err != nil {
		return ValidatedDataset{}, fmt.Errorf("помилка предметної валідації даних із JSON: %w", err)
	}

	var seedCopy *int64
	if doc.Seed != nil {
		s := *doc.Seed
		seedCopy = &s
	}

	return ValidatedDataset{
		Series:    series,
		Origin:    doc.Origin,
		FetchedAt: fetchedAt,
		Seed:      seedCopy,
		Unit:      doc.Unit,
	}, nil
}

// LoadDatasetFromFile відкриває файл за вказаним шляхом і виконує його валідацію.
func LoadDatasetFromFile(path string) (ValidatedDataset, error) {
	info, err := os.Stat(path)
	if err != nil {
		return ValidatedDataset{}, fmt.Errorf("доступ до вхідного файла %q: %w", path, err)
	}
	if info.IsDir() {
		return ValidatedDataset{}, fmt.Errorf("шлях %q вказує на каталог, а не на файл", path)
	}

	f, err := os.Open(path)
	if err != nil {
		return ValidatedDataset{}, fmt.Errorf("відкриття файла %q: %w", path, err)
	}

	ds, loadErr := LoadDataset(f)
	closeErr := f.Close()
	if loadErr != nil {
		return ValidatedDataset{}, loadErr
	}
	if closeErr != nil {
		return ValidatedDataset{}, fmt.Errorf("закриття файла %q: %w", path, closeErr)
	}
	return ds, nil
}

// WriteNewFile створює новий файл із забороною перезапису (os.O_EXCL).
// Якщо запис або закриття завершується помилкою, створений неповний файл видаляється.
func WriteNewFile(path string, content []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("створення нового файла %q: %w", path, err)
	}

	n, writeErr := f.Write(content)
	if writeErr == nil && n != len(content) {
		writeErr = io.ErrShortWrite
	}

	if err := errors.Join(writeErr, f.Close()); err != nil {
		cleanupErr := os.Remove(path)
		if cleanupErr != nil {
			return fmt.Errorf("запис файла %q (%v) та невдале прибирання неповного файла: %w", path, err, cleanupErr)
		}
		return fmt.Errorf("запис файла %q (неповний файл прибрано): %w", path, err)
	}

	return nil
}
