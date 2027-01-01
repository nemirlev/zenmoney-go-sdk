# Go SDK для Дзен-мани

[English](README.md) · [Примеры](examples/README.md) · [Справочник Go](https://pkg.go.dev/github.com/nemirlev/zenmoney-go-sdk/v4@v4.0.0/api) · [Документация API Дзен-мани](https://github.com/zenmoney/ZenPlugins/wiki/ZenMoney-API)

С помощью SDK можно загрузить счета и операции, получать изменения с момента
последней синхронизации, создавать операции и запрашивать подсказки для категорий.

**Переход с v3 на v4.** Замените суффикс `/v3` в импортах на `/v4`.
Для денежных сумм используйте `models.ParseAmount("19.90")` и проверяйте
ошибку. Поля типа `models.Field[T]` различают пропущенный ключ,
явный `null` и заданное значение, включая ноль. Примеры изменений есть
в [руководстве по миграции](docs/migrating-to-v4.md).

## Установка

Для SDK версии `v4.0.0` нужен Go 1.27 или новее. Для запросов к API понадобится
учётная запись Дзен-мани. В пустом каталоге выполните следующие команды.
Если в проекте уже есть `go.mod`, пропустите первую команду.

```sh
go mod init example.org/zenmoney-demo
go get github.com/nemirlev/zenmoney-go-sdk/v4@v4.0.0
```

## Токен доступа

Получите токен по [инструкции Дзен-мани](https://github.com/zenmoney/ZenPlugins/wiki/ZenMoney-API#авторизация).
В [руководстве по OAuth](docs/oauth.md) описано, как зарегистрировать
приложение, обработать перенаправление, обменять код на токен и обновить доступ.

В Bash введите значение `access_token` без префикса `Bearer`. Ввод скрыт.
Запускайте программу в том же терминале. Не записывайте токены и заголовки
авторизации в исходный код или логи.

```bash
read -rsp 'Токен Дзен-мани: ' ZENMONEY_TOKEN
echo
export ZENMONEY_TOKEN
```

## Полная синхронизация

Сохраните код в `main.go` и выполните `go run .`. Метод `FullSync` загружает
все доступные данные. Программа выводит только количество счетов и операций.

```go
package main

import (
	"context"
	"log"
	"os"
	"strings"

	"github.com/nemirlev/zenmoney-go-sdk/v4/api"
)

func main() {
	token := strings.TrimSpace(os.Getenv("ZENMONEY_TOKEN"))
	if token == "" {
		log.Fatal("Задайте токен доступа в переменной ZENMONEY_TOKEN")
	}

	client, err := api.NewClient(token)
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	resp, err := client.FullSync(ctx)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Счетов %d, операций %d", len(resp.Account), len(resp.Transaction))
}
```

После работы удалите переменную из окружения командой `unset ZENMONEY_TOKEN`.

## Инкрементальная синхронизация

Чтобы запросить изменения, передайте в `SyncSince` курсор из предыдущего
ответа. Метод `resp.Cursor()` переводит серверную метку `ServerTimestamp`
в `time.Time` в UTC. Если взять время с устройства, можно пропустить изменения.

Добавьте этот фрагмент в конец функции `main` перед закрывающей скобкой.

```go
diff, err := client.SyncSince(ctx, resp.Cursor())
if err != nil {
	log.Fatal(err)
}
log.Printf("Операций в ответе %d, удалений %d, новый курсор %d",
	len(diff.Transaction), len(diff.Deletion), diff.ServerTimestamp)
```

В приложении с локальной базой сначала примените обновления, затем удаления
из `Deletion`. Сохраните изменения и новый курсор в одной транзакции.
Если произошла ошибка, повторите запрос с последнего сохранённого курсора.
Даже если изменений нет, сервер может вернуть новый курсор.

В [примере синхронизации](examples/sync/main.go) показаны оба запроса.
Пакет [syncer](syncer/README.md) выбирает между `FullSync` и `SyncSince`
по сохранённому курсору. [Пример с SQLite](examples/sqlite/README.md)
показывает, как продолжить загрузку после перезапуска.

## Настройка клиента

Импортируйте пакет `"time"` и замените строку с `api.NewClient` в первом
примере. Оставьте проверку ошибки после создания клиента.

```go
client, err := api.NewClient(token,
	api.WithTimeout(45*time.Second),
	api.WithRetryPolicy(2, time.Second),
	api.WithWriteRetries(false),
	api.WithMaxResponseSize(128<<20),
)
```

- `WithTimeout` ограничивает время всей операции, включая паузы между попытками.
  По умолчанию это 30 секунд.
- `WithRetryPolicy` в этом примере разрешает две дополнительные попытки при
  транспортной ошибке с паузой в одну секунду. SDK не повторяет запросы
  при получении HTTP-ошибки.
- `WithWriteRetries(false)` отключает повторы при отправке изменений и удалений.
  При обрыве связи сервер мог успеть применить запись. Перед повторной отправкой
  [сверьте изменения с сервером](README.md#retrying-sync-writes).
- `WithMaxResponseSize` задаёт лимит размера успешного ответа в байтах.
  Здесь он увеличен с 64 до 128 МиБ.

В [примере настройки](examples/configuration/main.go) показано, как подключить
свой HTTP-клиент и настроить журналирование через `log/slog`.

## Обработка ошибок

Добавьте стандартный пакет `"errors"` и замените проверку ошибки после
`FullSync` на следующий фрагмент. `errors.As` найдёт `*api.Error`, даже если
другой код обернул ошибку.

```go
if err != nil {
	var apiErr *api.Error
	if !errors.As(err, &apiErr) {
		log.Fatal("Не удалось выполнить синхронизацию")
	}
	switch apiErr.Code {
	case api.ErrInvalidToken:
		log.Fatal("Проверьте токен и права доступа")
	case api.ErrRateLimit:
		if apiErr.RetryAfter != nil {
			log.Fatalf("Повторите запрос через %s", *apiErr.RetryAfter)
		}
		log.Fatal("Лимит запросов исчерпан, попробуйте позже")
	case api.ErrInvalidResponse:
		log.Fatal("Некорректный ответ сервера, сохраните прежний курсор")
	default:
		log.Fatalf("Ошибка SDK %s, HTTP-статус %d", apiErr.Code, apiErr.StatusCode)
	}
}
```

Клиент хранит переданный ему токен. После обновления токена создайте новый
клиент с теми же настройками. В [примере обработки `ErrInvalidToken`](docs/oauth.md#retry-a-read-once)
чтение повторяется только один раз. Поле `BodySnippet` может содержать
личные данные, поэтому не выводите его в журнал.

## Запуск примеров

Из корня репозитория выполните `go run ./examples/sync` с заданной переменной
`ZENMONEY_TOKEN`. Без токена можно [создать и изменить операцию локально](examples/README.md#local-transaction-example)
или [запустить демонстрацию с SQLite](examples/README.md#local-sqlite-example).
