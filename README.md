# Микросервис рекомендаций фильмов

Дипломный проект: микросервис рекомендаций фильмов на основе item-based collaborative filtering с REST API на Go, ML-модулем на Python, PostgreSQL, Redis и Docker Compose.

## Краткое Описание

Проект предназначен для формирования персонализированных рекомендаций фильмов по истории пользовательских взаимодействий: просмотрам, оценкам и добавлениям в избранное. Go API принимает HTTP-запросы, работает с PostgreSQL и Redis, а Python Recommendation Engine рассчитывает похожесть фильмов и сохраняет готовые рекомендации в базу данных.

Основной алгоритм рекомендаций - item-based collaborative filtering. Для каждого фильма строится вектор пользовательских оценок, затем рассчитывается cosine similarity между фильмами. На основе похожести фильмов система подбирает пользователю фильмы, с которыми он еще не взаимодействовал.

## Архитектура

```text
Client / Postman / Frontend
          |
          v
  recommendation-api (Go + Gin)
      |          |          |
      |          |          +--> redis-cache
      |          |
      +----------+----------> postgres-db
                             ^
                             |
                 recommendation-ml (Python + FastAPI)
```

Состав компонентов:

- `recommendation-api` - Go REST API, обрабатывает клиентские запросы, читает рекомендации из Redis/PostgreSQL, вызывает ML-сервис для пересчета модели.
- `recommendation-ml` - Python FastAPI service, запускает pipeline обучения и сохраняет результаты в PostgreSQL.
- `postgres-db` - основное хранилище пользователей, фильмов, взаимодействий, рекомендаций и похожих фильмов.
- `redis-cache` - кэш для ускорения повторных запросов рекомендаций и похожих фильмов.

## Структура Папок

```text
movie-recommendation-service/
  api/
    cmd/server/main.go
    internal/
      cache/
      config/
      handler/
      logger/
      model/
      repository/
      service/
    Dockerfile
    go.mod
    go.sum
  db/
    init.sql
  docs/
    ВКР_Шобырев.docx
  ml/
    data_loader.py
    preprocessing.py
    similarity.py
    recommender.py
    trainer.py
    evaluator.py
    main.py
    requirements.txt
    Dockerfile
    tests/
  .env.example
  docker-compose.yml
  PROJECT_SPEC.md
  README.md
```

## Требования

Для запуска через Docker:

- Docker;
- Docker Compose;
- свободные порты `5432`, `6379`, `8080`.

Для локальной разработки без Docker:

- Go 1.23+;
- Python 3.11+;
- PostgreSQL 16;
- Redis;
- зависимости из `api/go.mod` и `ml/requirements.txt`.

## Переменные Окружения

Пример находится в `.env.example`.

```env
DB_HOST=postgres-db
DB_PORT=5432
DB_NAME=recommendation_db
DB_USER=admin
DB_PASSWORD=admin
REDIS_HOST=redis-cache
REDIS_PORT=6379
API_PORT=8080
ML_SERVICE_URL=http://recommendation-ml:8000
```

Назначение переменных:

- `DB_HOST` - хост PostgreSQL.
- `DB_PORT` - порт PostgreSQL.
- `DB_NAME` - имя базы данных.
- `DB_USER` - пользователь PostgreSQL.
- `DB_PASSWORD` - пароль PostgreSQL.
- `REDIS_HOST` - хост Redis.
- `REDIS_PORT` - порт Redis.
- `API_PORT` - внешний порт Go API.
- `ML_SERVICE_URL` - внутренний URL Python ML-сервиса для Go API.

## Запуск

Из корня проекта:

```bash
docker compose up --build
```

PostgreSQL при первом создании volume выполнит файл:

```text
db/init.sql
```

Он создаст таблицы и загрузит тестовые данные: пользователей, фильмы и пользовательские взаимодействия.

Если нужно полностью пересоздать базу данных и заново выполнить `db/init.sql`:

```bash
docker compose down -v
docker compose up --build
```

## Проверка

Проверка Go API:

```bash
curl http://localhost:8080/health
```

Ожидаемый ответ:

```json
{
  "status": "ok"
}
```

Проверка Python ML-сервиса внутри Docker network выполняется через Go endpoint `POST /model/train`. Сам ML-сервис слушает порт `8000` внутри Docker-сети.

## Примеры Запросов

### Получение Рекомендаций

```bash
curl "http://localhost:8080/recommendations/1?limit=10"
```

Пример ответа:

```json
{
  "user_id": 1,
  "source": "postgres",
  "items": [
    {
      "movie_id": 22,
      "title": "Magic Academy",
      "score": 3.635205,
      "rank_position": 1
    }
  ]
}
```

Поле `source` показывает источник данных:

- `redis` - результат взят из Redis;
- `postgres` - результат взят из PostgreSQL;
- `fallback` - персональных рекомендаций нет, вернулась подборка популярных фильмов.

### Получение Похожих Фильмов

```bash
curl "http://localhost:8080/movies/similar/1?limit=10"
```

Пример ответа:

```json
{
  "movie_id": 1,
  "source": "postgres",
  "items": [
    {
      "movie_id": 5,
      "title": "Alien Signal",
      "score": 0.96
    }
  ]
}
```

### История Пользователя

```bash
curl "http://localhost:8080/users/1/history"
```

Пример ответа:

```json
{
  "user_id": 1,
  "items": [
    {
      "id": 16,
      "user_id": 1,
      "movie_id": 11,
      "interaction_type": "view",
      "score": 1,
      "created_at": "2026-03-12T18:00:00Z"
    }
  ]
}
```

### Запуск Обучения Модели

```bash
curl -X POST http://localhost:8080/model/train
```

Пример ответа:

```json
{
  "status": "ok",
  "message": "model trained",
  "users_processed": 5,
  "recommendations_saved": 45,
  "similar_movies_saved": 495
}
```

### Генерация Рекомендаций Для Пользователя

```bash
curl -X POST http://localhost:8080/recommendations/generate \
  -H "Content-Type: application/json" \
  -d "{\"user_id\":1,\"limit\":10}"
```

Пример ответа:

```json
{
  "status": "ok",
  "user_id": 1,
  "items": [
    {
      "movie_id": 22,
      "title": "Magic Academy",
      "score": 3.635205,
      "rank_position": 1
    }
  ]
}
```

## Fallback-Сценарий

Если для пользователя нет заранее рассчитанных персональных рекомендаций, API не возвращает ошибку и не отдает пустой пользовательский сценарий. Вместо этого сервис вызывает fallback-логику:

1. Go API пытается получить персональные рекомендации из Redis.
2. Если Redis не содержит данных, Go API обращается к PostgreSQL.
3. Если в таблице `recommendations` нет записей для пользователя, сервис получает популярные фильмы через `GetPopularMovies`.
4. Популярные фильмы возвращаются как рекомендации с `source = "fallback"`.

Такой подход нужен для холодного старта, когда у нового пользователя еще нет достаточной истории взаимодействий.

## Redis-Кэширование

Redis используется как ускоряющий слой и не является критичным компонентом. Если Redis временно недоступен, Go API логирует ошибку и продолжает работу через PostgreSQL.

Ключи:

```text
recommendations:{user_id}
similar:{movie_id}
```

Примеры:

```text
recommendations:1
similar:1
```

Формат хранения - JSON.

TTL по умолчанию:

```text
30 минут
```

Логика `GET /recommendations/:user_id`:

1. Проверить Redis.
2. При cache hit вернуть данные из Redis.
3. При cache miss прочитать PostgreSQL.
4. Если PostgreSQL вернул данные, сохранить их в Redis.
5. Если PostgreSQL пустой, использовать fallback.

При вызове `POST /recommendations/generate` ключ `recommendations:{user_id}` удаляется, чтобы после пересчета модели не вернуть устаревший кэш.

## ML Pipeline

Python Recommendation Engine реализован как FastAPI-сервис.

Endpoints ML-сервиса:

- `GET /health` - проверка состояния сервиса;
- `POST /train` - запуск полного pipeline обучения.

Pipeline обучения:

1. `data_loader.py` загружает `users`, `movies`, `user_interactions` из PostgreSQL.
2. `preprocessing.py` удаляет дубликаты, обрабатывает пустые значения и строит user-item matrix.
3. `similarity.py` рассчитывает cosine similarity между фильмами.
4. `recommender.py` формирует Top-N рекомендации для каждого пользователя и исключает уже просмотренные фильмы.
5. `recommender.py` также формирует похожие фильмы для каждого фильма.
6. `evaluator.py` считает `Precision@K`, `Recall@K`, `HitRate`.
7. `trainer.py` сохраняет результаты в таблицы `recommendations` и `similar_movies`.

Go API вызывает ML-сервис по адресу:

```text
http://recommendation-ml:8000/train
```

Если Python-сервис недоступен, Go API возвращает:

```json
{
  "error": "recommendation ml service unavailable"
}
```

HTTP-статус:

```text
503 Service Unavailable
```

## Команды Тестирования

Go API:

```bash
cd api
go test ./...
```

Python ML:

```bash
cd ml
pytest
```

Smoke test через Docker Compose:

```bash
docker compose up --build
```

В другом терминале:

```bash
curl http://localhost:8080/health
curl "http://localhost:8080/recommendations/1?limit=10"
curl "http://localhost:8080/movies/similar/1?limit=10"
curl "http://localhost:8080/users/1/history"
curl -X POST http://localhost:8080/model/train
```

## Типовые Ошибки Запуска

### Порт Уже Занят

Симптом:

```text
bind: address already in use
```

Решение:

- освободить порт `8080`, `5432` или `6379`;
- либо изменить порт в `.env`.

### PostgreSQL Не Выполнил init.sql

Причина: Docker volume уже был создан ранее, а скрипты из `/docker-entrypoint-initdb.d/` выполняются только при первом создании базы.

Решение:

```bash
docker compose down -v
docker compose up --build
```

### Нет Рекомендаций

Возможные причины:

- модель еще не обучалась;
- для пользователя нет персональных рекомендаций;
- используется пользователь, которого нет в seed-данных.

Решение:

```bash
curl -X POST http://localhost:8080/model/train
```

Для тестовых данных используйте пользователей `1..5`.

### Redis Недоступен

Симптом: в логах Go API есть предупреждения о Redis.

Это не останавливает API. Сервис продолжит читать данные из PostgreSQL. Для восстановления кэша проверьте контейнер:

```bash
docker compose ps redis-cache
docker compose logs redis-cache
```

### Python ML Service Недоступен

Симптом:

```json
{
  "error": "recommendation ml service unavailable"
}
```

Решение:

```bash
docker compose ps recommendation-ml
docker compose logs recommendation-ml
docker compose up -d recommendation-ml
```

### Изменили requirements.txt, Но Контейнер Использует Старые Зависимости

Решение:

```bash
docker compose build --no-cache recommendation-ml
docker compose up -d recommendation-ml
```
