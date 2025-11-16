# PR Reviewer Service

Микросервис для автоматического назначения ревьюеров на Pull Request'ы из команды автора.

## Основные возможности

- **Автоназначение ревьюеров** - до 2 активных участников из команды автора
- **Переназначение ревьюеров** - замена на случайного активного коллегу из команды заменяемого
- **Управление командами и пользователями** - CRUD операции для команд и пользователей
- **Ограничения после мержа** - запрет изменений состава ревьюеров после MERGED статуса
- **Проверка активности** - только активные пользователи назначаются на ревью

Ниже перечень curl‑запросов, которыми можно прогнать весь happy-path сценарий: создание команд и пользователей, автоназначение ревьюеров, ручные операции, проверка статусов и ограничений.

## Local API verification

  ```bash
  # Health
  curl -s http://localhost:8080/health

  # Teams
  curl -s -X POST http://localhost:8080/teams -H 'Content-Type: application/json' -d '{"external_id":"team-core","description":"Core backend"}'
  curl -s -X POST http://localhost:8080/teams -H 'Content-Type: application/json' -d '{"external_id":"team-qa","description":"QA team"}'
  curl -s -X POST http://localhost:8080/teams -H 'Content-Type: application/json' -d '{"external_id":"team-dev","description":"Dev"}'
  curl -s http://localhost:8080/teams?limit=10\&offset=0
  curl -s http://localhost:8080/teams/team-core
  curl -s -X PUT http://localhost:8080/teams/team-core -H 'Content-Type: application/json' -d '{"description":"Core backend v2"}'
  curl -s http://localhost:8080/teams/team-core/users
  curl -s http://localhost:8080/teams/team-core/users/active

  # Users
  curl -s -X POST http://localhost:8080/users -H 'Content-Type: application/json' -d '{"external_id":"u-alice","username":"Alice","team_id":1}'
  curl -s -X POST http://localhost:8080/users -H 'Content-Type: application/json' -d '{"external_id":"u-bob","username":"Bob","team_id":1}'
  curl -s -X POST http://localhost:8080/users -H 'Content-Type: application/json' -d '{"external_id":"u-carol","username":"Carol","team_id":1}'
  curl -s -X POST http://localhost:8080/users -H 'Content-Type: application/json' -d '{"external_id":"u-david","username":"David","team_id":2}'
  curl -s http://localhost:8080/users?limit=10\&offset=0
  curl -s http://localhost:8080/users/u-bob
  curl -s -X PATCH http://localhost:8080/users/u-bob/active -H 'Content-Type: application/json' -d '{"is_active":{"Bool":false,"Valid":true}}'
  curl -s -X PATCH http://localhost:8080/users/u-bob/active -H 'Content-Type: application/json' -d '{"is_active":{"Bool":true,"Valid":true}}'

  # Pull requests (auto-assign reviewers, максимум два активных коллеги автора)
  curl -s -X POST http://localhost:8080/pull-requests -H 'Content-Type: application/json' -d '{"external_id":"pr-001","title":"Feature X","author_id":1}'
  curl -s http://localhost:8080/pull-requests?limit=10\&offset=0
  curl -s http://localhost:8080/pull-requests/pr-001
  curl -s http://localhost:8080/pull-requests/pr-001/reviewers

  # Reviewer reassignment (нужен дополнительный коллега; если никого нет, вернётся NO_REVIEWER_AVAILABLE)
  curl -s -X POST http://localhost:8080/users -H 'Content-Type: application/json' -d '{"external_id":"u-erin","username":"Erin","team_id":1}'
  curl -s -X PATCH http://localhost:8080/pull-requests/pr-001/reviewers/u-bob
  curl -s http://localhost:8080/pull-requests/pr-001/reviewers

  # Manual reviewer assignment & removal (ограничение в 2 ревьюера, автор никогда не добавляется автоматически)
  curl -s -X POST http://localhost:8080/pull-requests/pr-001/reviewers -H 'Content-Type: application/json' -d '{"reviewer_id":2}'
  curl -s http://localhost:8080/pull-requests/pr-001/reviewers
  curl -s -X DELETE http://localhost:8080/pull-requests/pr-001/reviewers/u-bob

  # Назначенные PRs для user
  curl -s http://localhost:8080/users/u-erin/assigned-pull-requests?limit=10\&offset=0

  # Обновления статуса & MERGED restrictions
  curl -s -X PATCH http://localhost:8080/pull-requests/pr-001/status -H 'Content-Type: application/json' -d '{"status":"MERGED"}'
  # Последующая попытка слияния (return PR_ALREADY_MERGED)
  curl -s -X PATCH http://localhost:8080/pull-requests/pr-001/status -H 'Content-Type: application/json' -d '{"status":"MERGED"}'
  # Изменение reviewer в merged PR (PR_ALREADY_MERGED)
  curl -s -X POST http://localhost:8080/pull-requests/pr-001/reviewers -H 'Content-Type: application/json' -d '{"reviewer_id":2}'

  # Edge cases
  # - Автор в одиночной команде: ревьюеры не назначаются (null список)
  # - Команда из двух человек: назначается только доступный коллега
  # - Попытка добавить третий ревьюер -> REVIEWER_LIMIT_REACHED

## Running locally

```bash
# Build & run everything (postgres + приложение + автоматический прогон go test ./...)
docker compose up --build

# Только тесты (если база уже запущена через docker compose up -d postgres/app)
docker compose run --rm tests
# или
make test
```

Сервис `tests` в `docker-compose.yml` монтирует исходники и запускает `go test ./...` при каждом `docker compose up`. Благодаря `depends_on` база PostgreSQL поднимается автоматически, так что никаких ручных шагов с зависимостями не требуется.
