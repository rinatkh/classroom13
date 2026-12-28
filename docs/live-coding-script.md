# Занятие 13. От Task API к личным задачам

Работайте в classroom13. В соседнем окне откройте classroom12 для сравнения. Запускать два сервера на одном порту не нужно.

| Слайды | Что показать | Как проверить |
|---|---|---|
| 2–5 | В обоих проектах сравните internal/task/model.go, internal/httpapi/handler/usecase.go и internal/usecase/repository.go. Различайте ID задачи и OwnerID. | Найдите новый аргумент userID. |
| 7–8 | Три открытых и пять защищённых маршрутов в internal/httpapi/router.go | `go test -v ./internal/httpapi -run AllTaskRoutes` |
| 9–15 | User, UserResponse, Register и bcrypt. Пробелы в пароле значимы. | `go test -v ./internal/usecase/authcase ./internal/auth` |
| 16–24 | Login, Issue и Verify. Тестовые часы меняют момент проверки. | `go test -v ./internal/usecase/authcase ./internal/auth` |
| 25–35 | RequireUser, authctx и TaskHandler.Create. При отказе next не вызывается. | `go test -v ./internal/httpapi/middleware` |
| 36–43 | Сравнение владельца в Get, вызов Get перед записью, фильтр в List и CountActive | `go test -race -v ./internal/usecase ./internal/repository/...` |
| 44–46 | В cmd/api/main.go один JWTManager передаётся в два конструктора. | Запустите сервер в первом терминале. |
| 47–50 | Откройте verifier_mock_test.go в middleware, hasher_mock_test.go в authcase и repository_mock_test.go в usecase. | Во втором терминале выполните `make test-mocks`. |
| 51–52 | В scripts/curl-demo.sh пройдите от 401 до удаления. Борис получает 403 для чужой задачи и пустой список своих. | Во втором терминале выполните `make curl-demo`. |
| 53–56 | Остановите сервер через Ctrl+C. Перейдите в homework_go_13. | `make check-start` и `make todo` |

Для слайдов 51–52 можно открыть [сценарий в Insomnia](insomnia/README.md). В запросах 04.01–04.03 оставьте на экране один URL и сравните ответы без токена, с токеном Alice и с токеном Bob.

## Первый терминал на слайде 45

```bash
export JWT_SECRET="$(openssl rand -hex 32)"
LOG_LEVEL=DEBUG make run
```

Для каждого нового запуска создавайте свежий ключ. Пользователи и задачи исчезают после остановки, номера снова начинаются с единицы. В журналах смотрите операцию и статус. Значения паролей и токенов не выводите.

## Второй терминал

```bash
make test-mocks
make curl-demo
```

У Алисы повторное завершение даёт 409. Явное done=false возвращает задачу в работу. Удаление даёт 204, чтение удалённой задачи даёт 404. Для полной проверки отдельно выполните `make ci`.
