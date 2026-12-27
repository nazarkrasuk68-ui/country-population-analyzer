package report

import (
	"bytes"
	"testing"
	"time"

	"github.com/nazarkrasuk68-ui/country-population-analyzer/analyzer"
)

func TestRenderHTML_EscapingAndEdgeCases(t *testing.T) {
	maliciousSubject := `<script>document.title='НЕБЕЗПЕЧНО'</script> & "Країна" з дуже довгою назвою для перевірки переносу рядків у макеті`
	series, err := analyzer.NewPopulationSeries(maliciousSubject, []int{100, 200, 300, 400, 500})
	if err != nil {
		t.Fatal(err)
	}
	analysis := series.Analyze()
	fetched := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	generated := time.Date(2026, 12, 27, 15, 30, 0, 0, time.UTC)

	vm := BuildViewModel(analysis, "generator", "offline", "тис. осіб", nil, fetched, generated)
	html, err := RenderHTML(vm)
	if err != nil {
		t.Fatalf("помилка рендерингу: %v", err)
	}

	if bytes.Contains(html, []byte(`<script>document.title='НЕБЕЗПЕЧНО'</script>`)) {
		t.Fatal("виявлено неекранований тег <script> у вихідному HTML")
	}
	if !bytes.Contains(html, []byte(`&lt;script&gt;document.title=&#39;НЕБЕЗПЕЧНО&#39;&lt;/script&gt;`)) {
		t.Fatal("очікуваний екранований текст не знайдено у HTML")
	}
	if !bytes.Contains(html, []byte("Повторів у наборі не виявлено")) {
		t.Fatal("відсутнє явне повідомлення про відсутність повторів")
	}
	if !bytes.Contains(html, []byte("Дуже велика країна")) {
		t.Fatal("відсутня категорія з нульовим лічильником")
	}
}

func TestRenderHTMLWithTemplate_BrokenTemplateReturnsError(t *testing.T) {
	series, _ := analyzer.NewPopulationSeries("Україна", []int{100, 200, 300, 400, 500})
	vm := BuildViewModel(series.Analyze(), "generator", "online", "тис. осіб", nil, time.Now(), time.Now())

	if _, err := RenderHTMLWithTemplate("{{", vm); err == nil {
		t.Fatal("очікувалась помилка синтаксису шаблону")
	}
	if _, err := RenderHTMLWithTemplate("{{.NonExistentField}}", vm); err == nil {
		t.Fatal("очікувалась помилка невідомого поля шаблону")
	}
}
