package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/population"
	"github.com/nazarkrasuk68-ui/country-population-analyzer/analyzer"
	"github.com/nazarkrasuk68-ui/country-population-analyzer/report"
	"github.com/nazarkrasuk68-ui/country-population-analyzer/storage"
)

const (
	appName          = "country-population-analyzer"
	appVersion       = "2.0.0"
	variantInfo      = "Варіант 9: Аналізатор населення країн"
	defaultInputPath = "dataset.json"
)

type Dependencies struct {
	Generate         func(count int, subject string) ([]int, error)
	GenerateWithSeed func(count int, subject string, seed int64) ([]int, error)
	Now              func() time.Time
}

func defaultDependencies() Dependencies {
	return Dependencies{
		Generate:         population.Generate,
		GenerateWithSeed: population.GenerateWithSeed,
		Now:              time.Now,
	}
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, defaultDependencies()))
}

func run(args []string, stdout, stderr io.Writer, deps Dependencies) int {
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
		return runAnalyze(args[1:], stdout, stderr, deps)

	default:
		fmt.Fprintf(stderr, "Помилка: невідома підкоманда %q.\n", args[0])
		printGlobalHelp(stderr)
		return 2
	}
}

func runAnalyze(args []string, stdout, stderr io.Writer, deps Dependencies) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		mode       string
		count      int
		subject    string
		seed       int64
		savePath   string
		inputPath  string
		reportPath string
	)

	fs.StringVar(&mode, "mode", "online", "Режим роботи: online (генерація даних) або offline (читання з JSON)")
	fs.IntVar(&count, "count", 0, "Кількість значень для генерації (5..100, обов'язковий в online, заборонений в offline)")
	fs.StringVar(&subject, "subject", "", "Назва країни (1..100 символів, обов'язковий в online, заборонений в offline)")
	fs.Int64Var(&seed, "seed", 0, "Початкове значення генератора (необов'язковий в online, заборонений в offline)")
	fs.StringVar(&savePath, "save", "", "Шлях нового JSON-файла для збереження набору (лише в online, перезапис заборонено)")
	fs.StringVar(&inputPath, "input", defaultInputPath, "Шлях вхідного JSON-файла (лише в offline, типово dataset.json)")
	fs.StringVar(&reportPath, "report", "", "Шлях нового HTML-звіту (необов'язковий, перезапис заборонено)")

	fs.Usage = func() {
		fmt.Fprintf(stderr, "Використання:\n")
		fmt.Fprintf(stderr, "  %s analyze [--mode online] --count <5..100> --subject <країна> [--seed <N>] [--save <path.json>] [--report <path.html>]\n", appName)
		fmt.Fprintf(stderr, "  %s analyze --mode offline [--input <dataset.json>] [--report <path.html>]\n\n", appName)
		fmt.Fprintln(stderr, "Важливо:")
		fmt.Fprintln(stderr, "  • Типовий режим без --mode: online.")
		fmt.Fprintln(stderr, "  • Типовий вхідний файл в offline без --input: dataset.json у поточному каталозі.")
		fmt.Fprintln(stderr, "  • Наявні вихідні файли (--save, --report) ніколи не перезаписуються.")
		fmt.Fprintln(stderr, "Прапорці:")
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

	provided := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		provided[f.Name] = true
	})

	if provided["save"] && strings.TrimSpace(savePath) == "" {
		fmt.Fprintln(stderr, "Помилка: прапорець --save не може мати порожній шлях.")
		return 2
	}
	if provided["input"] && strings.TrimSpace(inputPath) == "" {
		fmt.Fprintln(stderr, "Помилка: прапорець --input не може мати порожній шлях.")
		return 2
	}
	if provided["report"] && strings.TrimSpace(reportPath) == "" {
		fmt.Fprintln(stderr, "Помилка: прапорець --report не може мати порожній шлях.")
		return 2
	}

	switch mode {
	case "online":
		return runOnline(provided, count, subject, seed, savePath, reportPath, stdout, stderr, deps)
	case "offline":
		return runOffline(provided, inputPath, reportPath, stdout, stderr, deps)
	default:
		fmt.Fprintf(stderr, "Помилка: невідомий режим %q (допустимі: online, offline).\n", mode)
		return 2
	}
}

func runOnline(
	provided map[string]bool,
	count int,
	subject string,
	seed int64,
	savePath string,
	reportPath string,
	stdout, stderr io.Writer,
	deps Dependencies,
) int {
	if provided["input"] {
		fmt.Fprintln(stderr, "Помилка: прапорець --input заборонений у режимі online.")
		return 2
	}
	if !provided["count"] {
		fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --count не вказано.")
		return 2
	}
	if !provided["subject"] {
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

	if provided["save"] && provided["report"] && samePath(savePath, reportPath) {
		fmt.Fprintln(stderr, "Помилка: шляхи --save та --report не повинні збігатися.")
		return 2
	}

	var (
		rawValues []int
		genErr    error
		seedPtr   *int64
	)
	if provided["seed"] {
		s := seed
		seedPtr = &s
		rawValues, genErr = deps.GenerateWithSeed(count, cleanSubject, seed)
	} else {
		rawValues, genErr = deps.Generate(count, cleanSubject)
	}

	if genErr != nil {
		fmt.Fprintf(stderr, "Помилка генератора даних: %v\n", genErr)
		return 1
	}

	series, err := analyzer.NewPopulationSeries(cleanSubject, rawValues)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка валідації згенерованих даних: %v\n", err)
		return 1
	}

	fetchedAt := deps.Now().UTC()
	analysis := series.Analyze()

	var jsonBytes []byte
	if provided["save"] {
		jsonBytes, err = storage.MarshalDataset(series, fetchedAt, seedPtr)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка підготовки JSON: %v\n", err)
			return 1
		}
	}

	var htmlBytes []byte
	if provided["report"] {
		vm := report.BuildViewModel(
			analysis,
			storage.ExpectedOrigin,
			"online",
			storage.ExpectedUnit,
			seedPtr,
			fetchedAt,
			deps.Now(),
		)
		htmlBytes, err = report.RenderHTML(vm)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка підготовки HTML-звіту: %v\n", err)
			return 1
		}
	}

	if provided["save"] {
		if err := storage.WriteNewFile(savePath, jsonBytes); err != nil {
			fmt.Fprintf(stderr, "Помилка збереження JSON: %v\n", err)
			return 1
		}
	}

	if provided["report"] {
		if err := storage.WriteNewFile(reportPath, htmlBytes); err != nil {
			if provided["save"] {
				fmt.Fprintf(stderr, "Помилка збереження HTML-звіту: %v (увага: JSON-файл %q вже успішно створено)\n", err, savePath)
			} else {
				fmt.Fprintf(stderr, "Помилка збереження HTML-звіту: %v\n", err)
			}
			return 1
		}
	}

	printConsoleReport(stdout, analysis, storage.ExpectedOrigin, "online", fetchedAt)
	if provided["save"] {
		fmt.Fprintf(stdout, "\nJSON-набір збережено: %s\n", savePath)
	}
	if provided["report"] {
		fmt.Fprintf(stdout, "HTML-звіт створено: %s\n", reportPath)
	}
	return 0
}

func runOffline(
	provided map[string]bool,
	inputPath string,
	reportPath string,
	stdout, stderr io.Writer,
	deps Dependencies,
) int {
	for _, forbidden := range []string{"count", "subject", "seed", "save"} {
		if provided[forbidden] {
			fmt.Fprintf(stderr, "Помилка: прапорець --%s заборонений у режимі offline.\n", forbidden)
			return 2
		}
	}

	if provided["report"] && samePath(inputPath, reportPath) {
		fmt.Fprintln(stderr, "Помилка: шлях вихідного HTML-звіту --report не повинен збігатися з вхідним файлом --input.")
		return 2
	}

	ds, err := storage.LoadDatasetFromFile(inputPath)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка читання або валідації JSON: %v\n", err)
		return 1
	}

	analysis := ds.Series.Analyze()

	var htmlBytes []byte
	if provided["report"] {
		vm := report.BuildViewModel(
			analysis,
			ds.Origin,
			"offline",
			ds.Unit,
			ds.Seed,
			ds.FetchedAt,
			deps.Now(),
		)
		htmlBytes, err = report.RenderHTML(vm)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка підготовки HTML-звіту: %v\n", err)
			return 1
		}
	}

	if provided["report"] {
		if err := storage.WriteNewFile(reportPath, htmlBytes); err != nil {
			fmt.Fprintf(stderr, "Помилка збереження HTML-звіту: %v\n", err)
			return 1
		}
	}

	printConsoleReport(stdout, analysis, ds.Origin, "offline", ds.FetchedAt)
	if provided["report"] {
		fmt.Fprintf(stdout, "\nHTML-звіт створено: %s\n", reportPath)
	}
	return 0
}

func samePath(a, b string) bool {
	absA, errA := filepath.Abs(filepath.Clean(a))
	absB, errB := filepath.Abs(filepath.Clean(b))
	if errA == nil && errB == nil {
		return strings.EqualFold(absA, absB)
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

func printConsoleReport(w io.Writer, r analyzer.AnalysisReport, origin, runMode string, fetchedAt time.Time) {
	fmt.Fprintf(w, "Країна: %s\n", r.Country)
	fmt.Fprintf(w, "Походження набору: %s (режим запуску: %s, час отримання: %s)\n", origin, runMode, fetchedAt.Format(time.RFC3339))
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
	fmt.Fprintln(w, "  analyze   Отримати (online) або завантажити з JSON (offline) дані та сформувати звіт")
	fmt.Fprintln(w, "  help      Показати цю довідку")
	fmt.Fprintln(w, "  version   Показати версію програми")
}
