package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCLI_OnlineSaveThenOfflineReport_NoGeneratorCallsInOffline(t *testing.T) {
	dir := t.TempDir()
	jsonPath := filepath.Join(dir, "saved.json")
	htmlPath := filepath.Join(dir, "report.html")

	genCalls := 0
	fixedNow := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	deps := Dependencies{
		Generate: func(count int, subject string) ([]int, error) {
			genCalls++
			return []int{41000, 3800, 41000, 72000, 15000}, nil
		},
		GenerateWithSeed: func(count int, subject string, seed int64) ([]int, error) {
			genCalls++
			return []int{41000, 3800, 41000, 72000, 15000}, nil
		},
		Now: func() time.Time { return fixedNow },
	}

	var out1, err1 bytes.Buffer
	code := run([]string{"analyze", "--count", "5", "--subject", "Україна", "--seed", "0", "--save", jsonPath}, &out1, &err1, deps)
	if code != 0 {
		t.Fatalf("online завершився з кодом %d: %s", code, err1.String())
	}
	if genCalls != 1 {
		t.Fatalf("очікувався 1 виклик генератора, отримано %d", genCalls)
	}

	deps.Now = func() time.Time { return fixedNow.Add(2 * time.Hour) }

	var out2, err2 bytes.Buffer
	code = run([]string{"analyze", "--mode", "offline", "--input", jsonPath, "--report", htmlPath}, &out2, &err2, deps)
	if code != 0 {
		t.Fatalf("offline завершився з кодом %d: %s", code, err2.String())
	}
	if genCalls != 1 {
		t.Fatalf("у режимі offline генератор не повинен викликатися (лічильник = %d)", genCalls)
	}

	htmlBytes, err := os.ReadFile(htmlPath)
	if err != nil {
		t.Fatal(err)
	}
	htmlStr := string(htmlBytes)
	if !strings.Contains(htmlStr, "2026-12-27T12:00:00Z") || !strings.Contains(htmlStr, "2026-12-27T14:00:00Z") {
		t.Fatal("у HTML мають бути обидва часи: отримання набору та створення звіту")
	}
}

func TestCLI_OfflineDefaultDatasetInWorkingDir(t *testing.T) {
	dir := t.TempDir()
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	deps := Dependencies{
		Generate: func(count int, subject string) ([]int, error) {
			return []int{10, 20, 30, 40, 50}, nil
		},
		GenerateWithSeed: func(count int, subject string, seed int64) ([]int, error) {
			return []int{10, 20, 30, 40, 50}, nil
		},
		Now: time.Now,
	}

	var out, errBuf bytes.Buffer
	if code := run([]string{"analyze", "--count", "5", "--subject", "Чехія", "--save", "dataset.json"}, &out, &errBuf, deps); code != 0 {
		t.Fatalf("помилка збереження dataset.json: %s", errBuf.String())
	}

	out.Reset()
	errBuf.Reset()
	if code := run([]string{"analyze", "--mode", "offline"}, &out, &errBuf, deps); code != 0 {
		t.Fatalf("помилка читання типового dataset.json: %s", errBuf.String())
	}
	if !strings.Contains(out.String(), "Країна: Чехія") {
		t.Fatalf("неочікуваний вивід: %s", out.String())
	}
}

func TestCLI_SaveSucceedsButReportFails_ReportsCreatedJSON(t *testing.T) {
	dir := t.TempDir()
	jsonPath := filepath.Join(dir, "ok.json")
	badReportPath := filepath.Join(dir, "missing_dir", "fail.html")

	deps := Dependencies{
		Generate: func(count int, subject string) ([]int, error) {
			return []int{100, 200, 300, 400, 500}, nil
		},
		GenerateWithSeed: func(count int, subject string, seed int64) ([]int, error) {
			return []int{100, 200, 300, 400, 500}, nil
		},
		Now: time.Now,
	}

	var out, errBuf bytes.Buffer
	code := run([]string{"analyze", "--count", "5", "--subject", "Латвія", "--save", jsonPath, "--report", badReportPath}, &out, &errBuf, deps)
	if code != 1 {
		t.Fatalf("очікувався код 1, отримано %d", code)
	}
		if !strings.Contains(errBuf.String(), "ok.json") || !strings.Contains(errBuf.String(), "вже успішно створено") {
		t.Fatalf("stderr має повідомляти про вже створений JSON-файл %q, отримано: %s", jsonPath, errBuf.String())
	}

	}
	if _, err := os.Stat(jsonPath); err != nil {
		t.Fatalf("JSON-файл мав бути збережений: %v", err)
	}
}

func TestCLI_ForbiddenFlagsAndErrors(t *testing.T) {
	deps := defaultDependencies()
	cases := [][]string{
		{"analyze", "--mode", "offline", "--seed", "0"},
		{"analyze", "--mode", "offline", "--count", "5"},
		{"analyze", "--mode", "offline", "--subject", "Україна"},
		{"analyze", "--mode", "offline", "--save", "out.json"},
		{"analyze", "--mode", "online", "--count", "5", "--subject", "Україна", "--input", "dataset.json"},
		{"analyze", "--mode", "unknown", "--count", "5", "--subject", "Україна"},
		{"analyze", "--count", "5", "--subject", "Україна", "--save", "same.out", "--report", "same.out"},
		{"analyze", "--mode", "offline", "--input", ""},
	}

	for _, args := range cases {
		var out, errBuf bytes.Buffer
		if code := run(args, &out, &errBuf, deps); code != 2 {
			t.Errorf("аргументи %v мали повернути код 2, отримано %d (%s)", args, code, errBuf.String())
		}
	}
}
