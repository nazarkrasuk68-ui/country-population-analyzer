# country-population-analyzer (Варіант 9: Аналізатор населення країн)

Консольна утиліта мовою Go для статистичного аналізу чисельності населення країн (у тисячах осіб) із підтримкою режимів `online` та `offline`, збереженням первинних наборів у JSON та генерацією самодостатніх HTML-звітів.

## Режими роботи

- **`online`** (типовий, якщо `--mode` не вказано): отримує дані із зовнішнього генератора (`population.Generate` або `population.GenerateWithSeed`), виконує аналіз, за потреби зберігає первинний набір у JSON (`--save`) та формує HTML-звіт (`--report`).
- **`offline`** (потрібне явне вказання `--mode offline`): читає збережений JSON-файл (`--input`, типово `dataset.json` у поточному робочому каталозі), перевіряє контракт і предметні інваріанти, виконує повторний аналіз без виклику генератора та за потреби формує HTML-звіт (`--report`).

## Формат JSON-файла (`schemaVersion: 1`)

```json
{
  "schemaVersion": 1,
  "variant": "variant-9-population",
  "subject": "Україна",
  "unit": "тис. осіб",
  "origin": "generator",
  "fetchedAt": "2026-12-27T16:00:00Z",
  "seed": 42,
  "count": 5,
  "values": [41000, 3800, 41000, 72000, 15000]
}
```

### Правила валідації JSON та захисту файлів
- Максимальний фактичний обсяг читання: **1 MiB** (`1 048 576` байтів).
- Дозволено лише один JSON-об'єкт у файлі без невідомих полів (`DisallowUnknownFields`).
- Поле `seed` є опційним (`*int64`), що дозволяє відрізняти відсутній `seed` від `--seed 0`.
- Повторно виконуються всі предметні перевірки: непорожня назва країни до 100 символів, кількість значень `5..100`, значення `>= 1`.
- Вихідні файли (`--save`, `--report`) створюються лише як нові (`os.O_EXCL`); наявні файли ніколи не перезаписуються.

## Приклади запуску

```powershell
# Довідка та версія
go run . help
go run . version

# Online-аналіз із збереженням JSON-набору
go run . analyze --mode online --count 20 --subject "Україна" --seed 42 --save dataset.json

# Offline-аналіз із типового dataset.json у поточному каталозі
go run . analyze --mode offline

# Offline-аналіз із формуванням HTML-звіту
go run . analyze --mode offline --input dataset.json --report report-offline.html
```

## Тестування

```powershell
gofmt -l .
go vet ./...
go test -v ./...
```
