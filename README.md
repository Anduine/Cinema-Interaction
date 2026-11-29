# Cinema Platform - Interaction Service

Мікросервіс на Go, який відповідає за взаємодію користувачів з контентом. Керує історією переглядів, збереженням прогресу (таймкодів) та користувацькими оцінками/реакціями.

## 🚀 Технологічний стек

- **Мова:** Go 1.24
- **База даних:** PostgreSQL
- **Об'єктне сховище:** MinIO (S3 API)
- **Брокер повідомлень:** RabbitMQ
- **Роутинг:** Chi
- **Логування:** `log/slog`

## ✨ Основні функції

- **Збереження прогресу:** Оптимізована логіка Upsert для відстеження таймкоду на якому зупинився користувач (для фільмів та конкретних серій серіалів).
- **Історія переглядів:** Трекінг переглянутого контенту та визначення статусу "Переглянуто" (completed).
- **Оцінки та відгуки (В планах):** Система лайків/дизлайків та коментарів до медіа.
- **Оптимізація навантаження:** Налаштовані ліміти та батчінг (batching) для обробки частих запитів (кожні 10-15 секунд) від відеоплеєрів без перевантаження БД.

## 🛠 Локальний запуск

### Вимоги

- Go 1.24
- Піднята інфраструктура через репозиторій `cinema-infra` (Postgres + MinIO + Redis).

### Встановлення

1. Клонуйте репозиторій:

```bash
git clone [https://github.com/***/cinema-interaction-service.git](https://github.com/***/cinema-interaction-service.git)
cd cinema-interaction-service
```

2. Завантажте залежності:

```bash
go mod download
```

3. Створіть файл .env, або використовуйте docker-compose для встановлення env змінних:

```
PORT=8080
TIMEOUT=5
API_GATEWAY_URL=localhost:8080
DB_HOST=localhost
DB_NAME=cinema_db
DB_USER=user
DB_PASSWORD=password
S3_PUBLIC_URL=https://localstorageurl.com
S3_URL=localhost:9000
S3_ACCESS_KEY_ID=access_key
S3_SECRET_ACCESS_KEY=secret_key
S3_PUBLIC_BUCKET=public-media
S3_PRIVATE_BUCKET=private-media
RABBITMQ_HOST=https://localrabbitmq.com
RABBITMQ_USER=user
RABBITMQ_PASSWORD=password
SECRET_JWT_KEY=secret_jwt
```

4. Запустіть сервіс:

```bash
go run cmd/app/main.go
```

## 📁 Структура проєкту

Проєкт побудований за принципами чистої архітектури (Clean Architecture / Deep Coding) та DDD:

- cmd/ — точки входу в додаток.
- internal/app — збір усіх залежностей, та запуск.
- internal/delivery/rest/ — http-контролери запитів.
- internal/service/ — бізнес-логіка (робота з медіа, жанрами та іншим).
- internal/repository/ — робота з PostgreSQL та виконання складних SQL-запитів.
- internal/server — створення роутера, та запуск http-сервера.
- internal/domain — структури для роботи з базою даних, запитів, відповідей, помилками та іншим.
- internal/config — пакет для завантаження конфігів.
- pkg/storage/ — пакети для роботи з об'єктним сховищем (MinIO), базою Postgres та інші.
