# Планировщик задач

Веб-сервер на Go - аналог TODO-листа. Умеет добавлять, редактировать, удалять и отмечать задачи как выполненные. Поддерживает периодические задачи. Данные хранятся в SQLite.

## Выполненные задания со звёздочкой

-

## Запуск локально

```bash
go run .
```

Откройте http://localhost:7540/ в браузере.

## Запуск тестов


```bash
go test ./tests
```

Параметры в `tests/settings.go`:

```go
package tests

var Port = 7540
var DBFile = "../scheduler.db"
var FullNextDate = false  // правила m/w не реализованы
var Search = false        // поиск не реализован
var Token = ``            // оставить пустым, если TODO_PASSWORD не задан
```


## Docker

Сборка и запуск:

```bash
docker build -t todo-scheduler .
docker run --rm -p 7540:7540 todo-scheduler
```
