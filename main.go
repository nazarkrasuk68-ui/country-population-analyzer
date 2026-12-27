package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/population"
	"github.com/nazarkrasuk68-ui/country-population-analyzer/analyzer"
)

const (
	appName     = "country-population-analyzer"
	appVersion  = "1.0.0"
	variantInfo = "Варіант 9: Аналізатор населення країн"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "Помилка: не вказано підкоманду.")
		printGlobalHelp(stderr)
		return 2
	}

	switch args[0] {
	case "help", "-h", "--help":
		if len(args) > 1 {
			fmt.Fprintln(stderr, "Помилка: підкоманда help не приймає додаткових аргументів.")
			return 2
		}
		printGlobalHelp(stdout)
		return 0

	case "version", "-v", "--version":
		if len(args) > 1 {
			fmt.Fprintln(stderr, "Помилка: підкоманда version не приймає додаткових аргументів.")
			return 2
		}
		fmt.Fprintf(stdout, "%s v%s (%s)\n", appName, appVersion, variantInfo)
		return 0

	case "analyze":
		return runAnalyze(args[1:], stdout, stderr)

	default:
		fmt.Fprintf(stderr, "Помилка: невідома підкоманда %q.\n", args[0])
		printGlobalHelp(stderr)
		return 2
	}
}

func runAnalyze(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		count   int
		subject string
		seed    int64
	)

	fs.IntVar(&count, "count", 0, "Кількість значень для генерації (від 5 до 100, обов'язковий)")
	fs.StringVar(&subject, "subject", "", "Назва країни (непорожній рядок до 100 символів, обов'язковий)")
	fs.Int64Var(&seed, "seed", 0, "Початкове значення генератора для відтворюваності (необов'язковий)")

	fs.Usage = func() {
		fmt.Fprintf(stderr, "Використання: %s analyze --count <5..100> --subject <країна> [--seed <число>]\n\nПрапорці:\n", appName)
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "Помилка: зайві позиційні аргументи: %v\n", fs.Args())
		return 2
	}

	providedFlags := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		providedFlags[f.Name] = true
	})

	if !providedFlags["count"] {
		fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --count не вказано.")
		return 2
	}
	if !providedFlags["subject"] {
		fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --subject не вказано.")
		return 2
	}

	if count < analyzer.MinCount || count > analyzer.MaxCount {
		fmt.Fprintf(stderr, "Помилка: --count має бути від %d до %d (отримано %d).\n", analyzer.MinCount, analyzer.MaxCount, count)
		return 2
	}

	cleanSubject := strings.TrimSpace(subject)
	if cleanSubject == "" {
		fmt.Fprintln(stderr, "Помилка: --subject не може бути порожнім після очищення пробілів.")
		return 2
	}
	if len([]rune(cleanSubject)) > analyzer.MaxSubjectLength {
		fmt.Fprintf(stderr, "Помилка: --subject не може перевищувати %d символів.\n", analyzer.MaxSubjectLength)
		return 2
	}

	var (
		rawValues []int
		genErr    error
	)
	if providedFlags["seed"] {
		rawValues, genErr = population.GenerateWithSeed(count, cleanSubject, seed)
	} else {
		rawValues, genErr = population.Generate(count, cleanSubject)
	}

	if genErr != nil {
		fmt.Fprintf(stderr, "Помилка генератора даних: %v\n", genErr)
		return 1
	}

	series, err := analyzer.NewPopulationSeries(cleanSubject, rawValues)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка аналізу даних: %v\n", err)
		return 1
	}

	report := series.Analyze()
	printReport(stdout, report)
	return 0
}

func printReport(w io.Writer, r analyzer.AnalysisReport) {
	fmt.Fprintf(w, "Країна: %s\n", r.Country)
	fmt.Fprintf(w, "Отримані дані (тис. осіб): %v\n", r.Values)
	fmt.Fprintf(w, "Кількість значень: %d\n", r.Count)
	fmt.Fprintf(w, "Мінімум: %d\n", r.Min)
	fmt.Fprintf(w, "Максимум: %d\n", r.Max)
	fmt.Fprintf(w, "Сума: %d\n", r.Sum)
	fmt.Fprintf(w, "Середнє: %.2f\n\n", r.Avg)

	fmt.Fprintln(w, "Категорії:")
	for _, cat := range r.Categories {
		fmt.Fprintf(w, "  %s: %d\n", cat.Name, cat.Count)
	}

	fmt.Fprintf(w, "\nПовторювані значення (унікальних дублікатів: %d):\n", r.TotalDuplicates)
	if len(r.Duplicates) == 0 {
		fmt.Fprintln(w, "  Повторів не знайдено")
	} else {
		for _, dup := range r.Duplicates {
			fmt.Fprintf(w, "  %d — %d раз(и)\n", dup.Value, dup.Frequency)
		}
	}
}

func printGlobalHelp(w io.Writer) {
	fmt.Fprintf(w, "%s — консольний аналізатор даних (%s)\n\n", appName, variantInfo)
	fmt.Fprintln(w, "Використання:")
	fmt.Fprintf(w, "  %s <підкоманда> [аргументи]\n\n", appName)
	fmt.Fprintln(w, "Доступні підкоманди:")
	fmt.Fprintln(w, "  analyze   Згенерувати та проаналізувати дані про населення країни")
	fmt.Fprintln(w, "  help      Показати цю довідку")
	fmt.Fprintln(w, "  version   Показати версію програми")
}
