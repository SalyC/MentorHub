# Материалы к защите MentorHub

Документ содержит фактическую архитектуру проекта, диаграммы и сценарий демонстрации.
Диаграммы написаны на Mermaid: их можно просматривать в GitHub или импортировать/перерисовать
в draw.io для оформления диплома. Перед защитой замените схематические диаграммы на изображения,
если этого требует шаблон учебного заведения.

## 1. ER-диаграмма

Схема отражает миграции `000001`–`000011`. Внешние ключи и каскадное удаление задаются SQL
миграциями; таблицы сервисов находятся в одной PostgreSQL базе.

```mermaid
erDiagram
    USERS {
        uuid id PK
        text email UK
        text password_hash
        user_role role
        boolean is_blocked
        text first_name
        text last_name
        text avatar_url
        boolean is_verified
        bigint telegram_chat_id "nullable"
        varchar telegram_link_code "nullable"
        timestamptz telegram_link_expires_at "nullable"
        timestamptz created_at
        timestamptz updated_at
    }
    COURSES {
        uuid id PK
        uuid mentor_id FK
        text title
        text description
        text cover_url
        timestamptz created_at
        timestamptz updated_at
    }
    MODULES {
        uuid id PK
        uuid course_id FK
        text title
        text content
        int order_index
        timestamptz created_at
        timestamptz updated_at
    }
    ASSIGNMENTS {
        uuid id PK
        uuid course_id FK
        text title
        text description
        int max_score
        timestamptz deadline
        timestamptz created_at
        timestamptz updated_at
    }
    SUBMISSIONS {
        uuid id PK
        uuid assignment_id FK
        uuid student_id FK
        text content
        int score "nullable"
        text feedback "nullable"
        timestamptz submitted_at
        timestamptz graded_at "nullable"
    }
    CHAT_MESSAGES {
        uuid id PK
        uuid course_id FK
        uuid sender_id FK
        text content
        timestamptz created_at
    }
    ENROLLMENTS {
        uuid course_id PK, FK
        uuid student_id PK, FK
        timestamptz enrolled_at
    }
    COURSE_ANNOUNCEMENTS {
        uuid id PK
        uuid course_id FK
        uuid author_id FK
        text body
        timestamptz created_at
    }
    NOTIFICATIONS {
        uuid id PK
        uuid user_id FK
        text type
        text title
        text body
        text link
        uuid reference_id "nullable"
        timestamptz created_at
        timestamptz read_at "nullable"
    }
    DEADLINE_REMINDERS {
        uuid assignment_id PK, FK
        uuid student_id PK, FK
        timestamptz notification_created_at "nullable"
        timestamptz telegram_sent_at "nullable"
    }
    COURSE_MATERIALS {
        uuid id PK
        uuid module_id FK
        text file_name
        text mime_type
        bigint file_size
        bytea content
        timestamptz created_at
    }

    USERS ||--o{ COURSES : mentors
    COURSES ||--o{ MODULES : contains
    COURSES ||--o{ ASSIGNMENTS : defines
    ASSIGNMENTS ||--o{ SUBMISSIONS : receives
    USERS ||--o{ SUBMISSIONS : submits
    COURSES ||--o{ CHAT_MESSAGES : has
    USERS ||--o{ CHAT_MESSAGES : sends
    COURSES ||--o{ ENROLLMENTS : has_students
    USERS ||--o{ ENROLLMENTS : joins
    COURSES ||--o{ COURSE_ANNOUNCEMENTS : publishes
    USERS ||--o{ COURSE_ANNOUNCEMENTS : authors
    USERS ||--o{ NOTIFICATIONS : receives
    ASSIGNMENTS ||--o{ DEADLINE_REMINDERS : triggers
    USERS ||--o{ DEADLINE_REMINDERS : receives
    MODULES ||--o{ COURSE_MATERIALS : contains
```

### Новые поля и таблицы

- `users.first_name`, `last_name`, `avatar_url` — данные профиля; `is_verified` и
  Telegram-поля — состояние привязки и подтверждения аккаунта.
- `enrollments` — связь студентов с курсами, составной ключ не допускает повторную запись.
- `course_announcements` и `notifications` — объявления курса и персональные уведомления.
- `deadline_reminders` — сохранённое состояние доставки напоминания, предотвращает повторную
  отправку одного напоминания одному студенту.
- `course_materials` — файл хранится в PostgreSQL `BYTEA`, ограничение размера — 10 MiB.

## 2. UML Use Case

```mermaid
flowchart LR
    student[Студент]
    mentor[Ментор]
    admin[Администратор]

    auth((Регистрация и вход))
    profile((Редактировать профиль))
    telegram((Привязать Telegram и подтвердить аккаунт))
    browse((Просматривать курсы и модули))
    enroll((Записаться на курс после верификации))
    materials((Скачивать материалы курса))
    submit((Сдать задание до дедлайна))
    grades((Просматривать баллы и комментарии))
    chat((Общаться в чате курса))
    notices((Получать уведомления))

    course((Создавать и редактировать свои курсы))
    module((Управлять модулями и файлами))
    assignment((Создавать задания и дедлайны))
    grade((Проверять работы и выставлять оценки))
    announce((Публиковать объявления))

    users((Просматривать пользователей и статистику))
    block((Блокировать и разблокировать аккаунты))
    roles((Менять роли))
    manage((Удалять любой курс и назначать ментора))

    student --> auth
    student --> profile
    student --> telegram
    student --> browse
    student --> enroll
    student --> materials
    student --> submit
    student --> grades
    student --> chat
    student --> notices

    mentor --> auth
    mentor --> profile
    mentor --> course
    mentor --> module
    mentor --> assignment
    mentor --> grade
    mentor --> announce
    mentor --> chat

    admin --> auth
    admin --> users
    admin --> block
    admin --> roles
    admin --> manage
```

## 3. UML Sequence

### 3.1 Регистрация и вход

```mermaid
sequenceDiagram
    actor U as Пользователь
    participant UI as React
    participant GW as API Gateway
    participant A as Auth Service
    participant DB as PostgreSQL
    participant R as Redis
    participant K as Kafka

    U->>UI: Заполняет регистрацию
    UI->>GW: POST /api/auth/register
    GW->>A: Проксирует запрос
    A->>DB: Создаёт пользователя (bcrypt-хэш)
    A->>K: Публикует user.registered
    A-->>UI: Результат регистрации
    U->>UI: Вводит email и пароль
    UI->>GW: POST /api/auth/login
    GW->>A: Проксирует запрос
    A->>DB: Проверяет пользователя и блокировку
    A->>R: Сохраняет refresh token с TTL
    A-->>UI: Access и refresh токены
```

### 3.2 Создание курса, модуля и задания

```mermaid
sequenceDiagram
    actor M as Ментор
    participant UI as React
    participant GW as API Gateway
    participant C as Course Service
    participant G as Grade Service
    participant DB as PostgreSQL

    M->>UI: Создаёт курс
    UI->>GW: POST /api/courses + Bearer JWT
    GW->>C: Проксирует запрос
    C->>DB: Проверяет роль и сохраняет курс
    C-->>UI: Созданный курс
    M->>UI: Добавляет модуль
    UI->>GW: POST /api/courses/{id}/modules
    GW->>C: Проксирует запрос
    C->>DB: Проверяет владельца и сохраняет модуль
    M->>UI: Создаёт задание с дедлайном
    UI->>GW: POST /api/assignments
    GW->>G: Проксирует запрос
    G->>DB: Проверяет владельца курса и сохраняет задание
    G-->>UI: Созданное задание
```

### 3.3 Сдача, оценка и Telegram-уведомление

```mermaid
sequenceDiagram
    actor S as Студент
    actor M as Ментор
    participant UI as React
    participant GW as API Gateway
    participant G as Grade Service
    participant DB as PostgreSQL
    participant K as Kafka
    participant N as Notification Service
    participant TG as Telegram Bot API

    S->>UI: Отправляет решение
    UI->>GW: POST /api/submissions
    GW->>G: Проксирует запрос
    G->>DB: Проверяет запись на курс и дедлайн
    G->>DB: Сохраняет submission
    G-->>UI: Подтверждение сдачи
    M->>UI: Выставляет балл и комментарий
    UI->>GW: POST /api/submissions/{id}/grade
    GW->>G: Проксирует запрос
    G->>DB: Сохраняет оценку
    G->>K: Публикует submission.graded
    N->>K: Читает событие
    N->>DB: Создаёт in-app notification
    N->>DB: Находит Telegram chat ID студента
    N->>TG: Отправляет оценку
```

### 3.4 Чат курса (WebSocket)

```mermaid
sequenceDiagram
    actor U as Участник курса
    participant UI as React
    participant GW as API Gateway
    participant C as Chat Service
    participant DB as PostgreSQL
    participant H as In-memory Hub

    U->>UI: Открывает чат курса
    UI->>GW: WebSocket /api/ws/chat/{courseID}?token=...
    GW->>C: Проксирует WebSocket upgrade
    C->>C: Проверяет JWT и Origin
    C->>DB: Проверяет роль/участие и блокировку
    C->>H: Регистрирует соединение
    U->>UI: Отправляет сообщение
    UI->>C: WebSocket message
    C->>DB: Сохраняет сообщение
    C->>H: Рассылает подключённым участникам
    H-->>UI: Новое сообщение
```

### 3.5 Напоминание о дедлайне

```mermaid
sequenceDiagram
    participant N as Notification Service worker
    participant DB as PostgreSQL
    participant TG as Telegram Bot API
    actor S as Студент

    N->>DB: Ищет незавершённые задания с дедлайном в ближайшие 24 часа
    DB-->>N: Записи студентов курса без submission
    N->>DB: Создаёт уведомление и состояние дедупликации
    opt Telegram привязан
        N->>TG: Отправляет напоминание
        TG-->>S: Сообщение о приближающемся дедлайне
        N->>DB: Сохраняет время Telegram-доставки
    end
    S->>DB: Открывает уведомление в профиле
```

Worker проверяет расписание при запуске и затем раз в час. Отдельного публичного endpoint для
ручного запуска напоминания нет.

## 4. Диаграмма развёртывания

```mermaid
flowchart TB
    Browser[Браузер: React + TypeScript]
    Gateway[API Gateway<br/>reverse proxy]

    subgraph Services[Go-сервисы, запускаемые отдельно]
        Auth[Auth Service<br/>chi]
        Course[Course Service<br/>net/http]
        Grade[Grade Service<br/>net/http]
        Chat[Chat Service<br/>WebSocket]
        Notification[Notification Service<br/>bot + consumer + worker]
    end

    DB[(PostgreSQL 16)]
    Redis[(Redis 7<br/>refresh-token store)]
    Kafka[(Kafka KRaft)]
    Telegram[Telegram Bot API]

    Browser -->|REST / WebSocket| Gateway
    Gateway --> Auth
    Gateway --> Course
    Gateway --> Grade
    Gateway --> Chat
    Auth --> DB
    Course --> DB
    Grade --> DB
    Chat --> DB
    Notification --> DB
    Auth --> Redis
    Auth -->|user.registered| Kafka
    Grade -->|submission.graded| Kafka
    Kafka --> Notification
    Notification -->|getUpdates / sendMessage| Telegram
```

В `docker-compose.yml` контейнеризована инфраструктура (PostgreSQL, Redis, Kafka и Kafka UI).
Пять прикладных Go-сервисов и Gateway в локальной инструкции запускаются отдельными процессами,
а React — Vite dev-сервером. На диаграмме показаны логические соединения системы.

## 5. Архитектура и компромиссы

### Выбор технологий

- **Go** — статическая типизация, простой конкурентный код для HTTP-сервисов и фоновых задач,
  единый toolchain зафиксирован в `backend/go.mod`. Диаграммы не являются доказательством
  производительности; для такого вывода нужны отдельные нагрузочные измерения.
- **chi** используется в Auth Service для группировки маршрутов и middleware. Course, Grade,
  Chat и Gateway используют `net/http` и его маршрутизатор; утверждать, что весь backend построен
  на chi, было бы неверно.
- **Kafka** отделяет публикацию результата проверки от обработки уведомления. Сейчас
  `submission.graded` фактически потребляется Notification Service. `user.registered`
  публикуется Auth Service, но отдельного consumer для него пока нет.
- **Redis** хранит refresh-токены с TTL, позволяя отзывать их при logout. Он не используется
  как общий cache или как pub/sub транспорт для чата.
- **JWT** позволяет передавать идентификатор пользователя и роль между сервисами; права и статус
  блокировки для HTTP-маршрутов дополнительно сверяются с БД.
- **WebSocket** обеспечивает двустороннюю связь для чата. История сохраняется в PostgreSQL,
  а текущая рассылка выполняется in-memory Hub внутри одного процесса Chat Service.
- **Микросервисы** разделяют области аутентификации, курсов, оценок, чата и уведомлений; API
  Gateway предоставляет общий HTTP entry point.

### Ограничения, которые стоит честно назвать

1. Сервисы используют **общую PostgreSQL базу и схему**: это упрощает транзакции и демонстрацию,
   но создаёт связанность при изменении схемы. Независимые базы и отдельные владельцы данных —
   возможное развитие, а не текущая реализация.
2. Все сервисы должны использовать одинаковый **JWT secret**. Ротация секрета требует
   согласованного обновления сервисов.
3. Примерная конфигурация задаёт access token на **15 минут**. HTTP middleware читает актуальную
   роль и блокировку из БД при запросе, поэтому изменения прав действуют сразу на HTTP API;
   уже открытое WebSocket-соединение не отзывается принудительно и может жить до отключения
   клиента/соединения.
4. Chat Hub хранит активные WebSocket-клиенты в памяти одного процесса. При нескольких
   экземплярах нужна межпроцессная рассылка (например, Redis Pub/Sub) и отдельная стратегия
   доставки.
5. Файлы курса сейчас хранятся в PostgreSQL `BYTEA` до 10 MiB. При росте проекта разумнее
   использовать объектное хранилище.
6. Kafka consumer использует `ReadMessage`; для production-доставки с гарантированной
   повторной обработкой потребуются ручной commit после успешной обработки и идемпотентность.
7. Reminder worker использует периодический опрос БД, а не отдельный Kafka-топик расписания.
   При нескольких экземплярах Notification Service понадобятся блокировки/claim очереди,
   чтобы избежать конкурентных отправок.
8. Gateway занимается маршрутизацией; проверка JWT выполняется сервисами. Это важно учитывать
   при описании границ доверия.

## 6. План текста диплома

1. **Введение** — проблема организации менторского обучения, цель, задачи и объект исследования.
2. **Техническое задание** — роли, функциональные сценарии, ограничения, требования к безопасности
   и производительности. Не указывать численные SLA без измерений.
3. **Обзор технологий** — Go, React/TypeScript, PostgreSQL, Kafka, Redis, JWT и WebSocket;
   обосновать выбор для конкретной задачи, а не объявлять их безусловно лучшими.
4. **Проектирование** — ER, Use Case, Sequence, Deployment, разделение сервисов и API-контрактов.
5. **Реализация** — Auth, Course, Grade, Chat, Notification, Gateway и пользовательские сценарии.
6. **Тестирование** — команды и фактические результаты unit/build/lint; отдельно указать, какие
   интеграционные/E2E-проверки выполнены на стенде. Добавить собственные скриншоты тестов.
7. **Заключение** — достигнутые требования, ограничения и направления дальнейшего развития.

Не вставляйте в текст выдуманные результаты, скриншоты или замеры: фиксируйте фактический запуск
на демонстрационном окружении.

## 7. План презентации (12 слайдов)

1. Тема, автор и научный руководитель.
2. Проблема и актуальность.
3. Цель, задачи и пользователи системы.
4. Функциональные требования и роли.
5. Архитектура сервисов и Deployment diagram.
6. ER-диаграмма и основные сущности.
7. Регистрация, JWT и верификация Telegram.
8. Курсы, модули, материалы и дедлайны.
9. Сдача, оценивание, Kafka и Telegram-уведомление.
10. Чат и ограничения доступа.
11. Тестирование: реальные команды, результаты и демонстрационные скриншоты.
12. Итоги, ограничения и развитие проекта.

## 8. Сценарий демонстрации

### Подготовка

1. Применить все миграции и выполнить seed по инструкции в корневом `README.md`.
2. Запустить PostgreSQL, Redis, Kafka, затем Auth, Course, Grade, Chat и Gateway.
3. Для настоящей привязки и отправки Telegram-сообщений заполнить `TELEGRAM_BOT_TOKEN` в
   локальном `backend/.env`, запустить Notification Service и при необходимости настроить
   `HTTPS_PROXY` в том же терминале.
4. Открыть приложение в двух браузерных профилях: студент и ментор. Для админки использовать
   отдельный профиль.

### Показ

1. Войти как seeded student (или зарегистрировать нового студента), открыть профиль и привязать
   Telegram. Показать индикатор верификации; до привязки попытка записи должна получить отказ.
2. Войти как ментор, создать курс, модуль, задание и дедлайн (либо показать подготовленный seed).
3. Вернуться к студенту, записаться на курс и показать модуль/материал.
4. Отправить решение до дедлайна.
5. Как ментор выставить балл и комментарий; показать внутреннее уведомление и Telegram-сообщение.
6. Открыть чат в двух окнах; показать обмен сообщениями. При наличии времени попробовать
   доступ с аккаунта, не записанного на курс, и показать отказ.
7. Как администратор показать список пользователей, статистику, блокировку/разблокировку,
   смену роли, назначение ментора и управление курсами.
8. Для напоминания оставить студента записанным и без отправки по заданию с дедлайном в
   ближайшие 24 часа. Worker проверяет при старте и раз в час; для показа сразу перезапустите
   Notification Service после того, как условия напоминания выполнены. Не обещайте мгновенный
   ручной триггер: его нет.

### Что сохранить как иллюстрации

- успешные `go test ./...`, `go vet ./...`, `npm run build`, `npm run lint`;
- Kafka UI с фактическим `submission.graded`;
- уведомление об оценке в профиле и реальное Telegram-сообщение;
- профиль с верификацией, отказ незаписанному участнику чата и работающую админку.

Используйте только скриншоты собственного запуска; не включайте токены, пароли или личные данные.
