# YTB Video Loader (Go)

Простой CLI-проект на Go для скачивания видео по ссылке.

## Архитектура

- `cmd/main.go` — CLI слой: парсинг флагов и вывод результата.
- `internal/downloader/downloader.go` — orchestration загрузки (получение метаданных, выбор формата, сохранение файла).
- `internal/downloader/formats.go` — логика выбора качества (`best`, `worst`, `720p`, ...).
- `internal/downloader/progress.go` — отображение прогресса скачивания.
- `internal/downloader/utils.go` — служебные функции (расширение файла, sanitize имени, формат размера).

## Требования

- Go 1.25+

## Установка зависимостей

```bash
go mod tidy
```

## Запуск

```bash
go run ./cmd -url "<VIDEO_URL>"
```

или:

```bash
go run ./cmd "<VIDEO_URL>"
```

По умолчанию файлы сохраняются в папку `downloads`.

## Дополнительно

```bash
go run ./cmd -url "<VIDEO_URL>" -out "./my-videos"
```

Выбор качества:

```bash
go run ./cmd -url "<VIDEO_URL>" -quality 720p
```

Поддерживаются:
- `best` (по умолчанию)
- `worst`
- конкретная высота: `360p`, `720p`, `1080p` (можно и без `p`, например `720`)

## Важно

Используйте только в рамках правил и законодательства вашей страны.
