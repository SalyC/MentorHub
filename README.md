# MentorHub

Образовательная платформа для менторства — информационная система для организации учебного процесса между учениками и менторами.


---

## О проекте

MentorHub — это веб-приложение, в котором:
- **Ученики** записываются на курсы, изучают материалы, сдают задания и получают оценки.
- **Менторы** создают курсы, добавляют уроки и задания, проверяют работы и общаются с учениками в чате.
- **Администраторы** управляют пользователями, курсами и ролями.

Система построена на микросервисной архитектуре с асинхронной обработкой событий через Kafka,
хранением refresh-токенов в Redis и уведомлениями в Telegram.

---

## Возможности

### Для ученика
- Регистрация и вход (JWT-аутентификация)
- Профиль с именем, аватаром, статусом верификации и учебной статистикой
- Запись на курс после верификации Telegram
- Изучение модулей и скачивание материалов курса
- Отправка решений заданий с учётом дедлайнов
- Просмотр оценок и комментариев ментора
- Участие в чате курса в реальном времени (WebSocket)
- Внутренние уведомления и сообщения в Telegram об оценках и приближающихся дедлайнах

### Для ментора
- Профиль и список своих курсов
- Создание, редактирование и удаление собственных курсов
- Добавление модулей, материалов и заданий
- Проверка решений, выставление оценок
- Объявления для учеников курса
- Чат курса для участников

### Для администратора
- Просмотр пользователей и статистики платформы
- Блокировка и разблокировка пользователей, смена роли
- Управление всеми курсами и назначение активных менторов

Материалы курсов хранятся в PostgreSQL (`BYTEA`), максимальный размер одного файла — 10 MiB.
Для production-развёртывания файловое хранилище лучше вынести в объектное хранилище.

---

## Стек технологий

### Frontend
- **React 18** + **TypeScript**
- **Vite** — сборка и dev-сервер
- **Tailwind CSS** + **shadcn/ui** — стилизация
- **TanStack Query** — работа с API
- **Zustand** — глобальное состояние
- **React Router** — маршрутизация
- **WebSocket** — чат в реальном времени

### Backend
- **Go 1.27.5+** — язык разработки (версия, указанная в `backend/go.mod`)
- **chi** — маршрутизация Auth Service; остальные сервисы используют `net/http`
- **pgx** + **sqlx** — работа с PostgreSQL
- **go-redis** — клиент Redis
- **kafka-go** — клиент Kafka
- **log** — стандартное логирование Go
- **JWT** — аутентификация

### Инфраструктура
- **PostgreSQL 16** — основная БД
- **Redis 7** — хранение refresh-токенов
- **Apache Kafka** (KRaft) — брокер сообщений
- **Docker Compose** — локальная разработка

---

## Архитектура

Проект разделён на пять прикладных Go-сервисов и API Gateway. Gateway маршрутизирует запросы;
аутентификацию и авторизацию выполняют сами сервисы.

### Сервисы
| Сервис | Назначение |
|---|---|
| **API Gateway** | Единая точка входа и reverse proxy к сервисам |
| **Auth Service** | Регистрация, аутентификация, управление пользователями |
| **Course Service** | CRUD курсов, модулей, материалов, записи и объявлений |
| **Grade Service** | CRUD заданий, сдача решений, проверка и оценки |
| **Chat Service** | WebSocket-чат, проверка участника и сохранение истории |
| **Notification Service** | Kafka consumer оценок, Telegram bot и worker дедлайнов |

### Взаимодействие
- Синхронные запросы — через **REST** (маршрутизируются Gateway).
- **Kafka** передаёт событие оценки из Grade Service в Notification Service; Auth Service также
  публикует `user.registered`, для которого consumer пока не реализован.
- **Redis** хранит refresh-токены и поддерживает logout/отзыв refresh-токена; общий cache и
  межпроцессная рассылка чата сейчас не реализованы.
- Chat Service рассылает WebSocket-сообщения через in-memory Hub одного экземпляра; история
  сообщений сохраняется в PostgreSQL.

### Основные события Kafka
| Топик | Описание |
|---|---|
| `user.registered` | Публикуется Auth Service; consumer можно добавить для будущих интеграций |
| `submission.graded` | Grade Service публикует оценку; Notification Service создаёт внутреннее уведомление и отправляет оценку в Telegram |

Напоминания о дедлайнах запускаются периодическим worker-ом Notification Service и сохраняются
как внутренние уведомления; при привязанном Telegram дополнительно отправляется сообщение.

---

## Структура проекта

```
mentorhub/
├── src/                        # Фронтенд (React + TypeScript)
│   ├── components/             # Переиспользуемые компоненты
│   ├── pages/                  # Страницы (роуты)
│   ├── hooks/                  # Кастомные хуки
│   ├── lib/                    # Утилиты, apiClient, wsClient
│   ├── store/                  # Zustand-стор
│   └── types/                  # TypeScript-типы
│
├── backend/                    # Бэкенд (Go)
│   ├── cmd/                    # Точки входа сервисов
│   │   ├── gateway/
│   │   ├── auth/
│   │   ├── course/
│   │   ├── grade/
│   │   ├── chat/
│   │   ├── notification/
│   │   ├── seed-demo/
│   │   └── healthcheck/
│   ├── internal/               # Приватный код
│   │   ├── config/             # Конфигурация
│   │   ├── db/                 # PostgreSQL
│   │   ├── redisclient/        # Redis
│   │   └── kafkaclient/        # Kafka
│   ├── migrations/             # SQL-миграции
│   ├── docker-compose.yml      # Инфраструктура
│   └── go.mod
│
└── README.md
```

---

## Быстрый старт

### Требования
- **Node.js** 20+
- **Go** 1.27.5+
- **Docker Desktop** с Docker Compose

### 1. Клонирование

```bash
git clone https://github.com/SalyC/MentorHub.git
cd MentorHub
```

### 2. Запуск инфраструктуры

В новом терминале из корня проекта:

```bash
cd backend
docker compose up -d --wait
```

Поднимутся PostgreSQL, Redis, Kafka и Kafka UI:
- PostgreSQL: `localhost:5433`
- Redis: `localhost:6379`
- Kafka: `localhost:9094`
- Kafka UI: http://localhost:9000

### 3. Настройка бэкенда

В другом терминале из корня проекта:

```powershell
cd backend
if (-not (Test-Path .env)) { Copy-Item .env.example .env }
# При необходимости отредактируй .env; не перезаписывай существующий файл с настройками.
go mod download
go run ./cmd/healthcheck
```

`healthcheck` подключается ко всем сервисам и печатает статус конфигурации.

### 4. Применение миграций

```bash
cd backend
migrate -path migrations -database "postgres://mentorhub:mentorhub@127.0.0.1:5433/mentorhub?sslmode=disable" up
```

Если `migrate` не установлен:

```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

### 4.1. Чистое демо-окружение и тестовые данные

> **Внимание:** `docker compose down -v` удаляет все данные в volumes этого Compose-проекта
> (PostgreSQL, Redis и Kafka). Выполняйте только для локального демо, если эти данные можно
> безвозвратно удалить.

В PowerShell из папки `backend`:

```powershell
docker compose down -v
docker compose up -d --wait
migrate -path migrations -database "postgres://mentorhub:mentorhub@127.0.0.1:5433/mentorhub?sslmode=disable" up
```

Seed создаёт `admin@gmail.com`, `mentor@example.com`, `student@example.com`, один курс,
модуль и задание с дедлайном через 6 часов. Он отказывается работать, если в БД уже есть
пользователи, чтобы случайно не перезаписать реальные данные. Пароли передаются только через
переменные окружения и хранятся в БД в виде bcrypt-хэшей:

```powershell
$env:DEMO_ADMIN_PASSWORD = [Net.NetworkCredential]::new('', (Read-Host -Prompt "Demo admin password" -AsSecureString)).Password
$env:DEMO_MENTOR_PASSWORD = [Net.NetworkCredential]::new('', (Read-Host -Prompt "Demo mentor password" -AsSecureString)).Password
$env:DEMO_STUDENT_PASSWORD = [Net.NetworkCredential]::new('', (Read-Host -Prompt "Demo student password" -AsSecureString)).Password
go run ./cmd/seed-demo
Remove-Item Env:DEMO_ADMIN_PASSWORD, Env:DEMO_MENTOR_PASSWORD, Env:DEMO_STUDENT_PASSWORD
```

Пароли должны содержать 12–72 байта. По умолчанию студент намеренно остаётся
неверифицированным: привяжите его через профиль и Telegram-бота, затем покажите ограничение
записи до верификации. Для изолированного локального демо можно передать
`DEMO_TELEGRAM_CHAT_ID` с вашим личным Telegram chat ID; тогда seed пометит студента
верифицированным. Не используйте этот обход штатной привязки вне локального демо и не
сохраняйте chat ID в репозитории.

### 5. Запуск фронтенда

В новом терминале, из корня проекта:

```bash
npm install
npm run dev
```

Фронтенд будет доступен на http://localhost:5173

Проверки фронтенда:

```bash
npm run build
npm run lint
```

### 6. Запуск сервисов бэкенда

Открой отдельный терминал для каждого сервиса и из папки `backend` запусти:

```bash
go run ./cmd/auth
go run ./cmd/chat
go run ./cmd/course
go run ./cmd/gateway
go run ./cmd/grade
```

Для привязки Telegram укажи токен бота в `backend/.env` в переменной
`TELEGRAM_BOT_TOKEN`, затем запусти отдельный сервис:

```bash
go run ./cmd/notification
```

Notification Service запускает long-polling бота, Kafka consumer оценок и worker напоминаний.
Для полного набора функций сначала примени все миграции из `backend/migrations` (включая
`000009`–`000011`). Для Telegram-привязки также требуются `000006` и `000007`.
Не публикуй значение `TELEGRAM_BOT_TOKEN`.
Если сеть требует прокси, задай `HTTPS_PROXY` в том же терминале до запуска сервиса;
не добавляй адрес с секретами в репозиторий.

---

## Разработка

### Ветки

- **`main`** — стабильная версия, защищена от прямых пушей
- **`develop`** — основная ветка разработки
- **`feat/*`** — по одной на каждый модуль/сервис
- **`chore/*`** — рутина (конфиги, зависимости)
- **`docs/*`** — документация

### Процесс

1. Создать ветку от `develop`
2. Сделать изменения, закоммитить
3. Открыть Pull Request в `develop`
4. После ревью — squash and merge

### Соглашение о коммитах

Используется [Conventional Commits](https://www.conventionalcommits.org/):

- `feat:` — новая функциональность
- `fix:` — исправление бага
- `chore:` — рутина
- `docs:` — документация
- `refactor:` — рефакторинг
- `test:` — тесты

---

## Статус проекта

Функции отмечены как готовые на уровне реализации; интеграционный прогон на чистом стенде
и Telegram end-to-end всё ещё нужно выполнить перед публичной демонстрацией.

- [x] Frontend: основные пользовательские, менторские и административные сценарии подключены к API
- [x] Backend: Auth, Course, Grade, Chat и API Gateway
- [x] Backend: Telegram-привязка, уведомления об оценках, дедлайнах и внутри приложения
- [x] Backend: админка, enrollments, профили и Telegram-верификация
- [x] Backend: объявления, материалы курса, удаление курсов по ролям
- [x] Backend: уведомления об оценках и дедлайнах
- [x] Backend: миграции `000001`–`000011`
- [ ] Интеграционные/E2E-проверки полного сценария на отдельном окружении
- [x] Документация к защите: ER, Use Case, Sequence, Deployment, архитектура и демо-сценарий
- [ ] OpenAPI-спецификация
- [ ] Деплой

---

## Документация

Материалы к защите: [docs/defense/README.md](docs/defense/README.md).

В планах: OpenAPI-спецификация и production-развёртывание.

---
