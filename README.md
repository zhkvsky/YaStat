# YaStat

[![Go](https://img.shields.io/badge/Go-1.27.1+-00ADD8?style=flat&logo=go&logoColor=white)](https://go.dev/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-17-4169E1?style=flat&logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?style=flat&logo=docker&logoColor=white)](https://www.docker.com/)
[![Tailwind CSS](https://img.shields.io/badge/Tailwind_CSS-UI-06B6D4?style=flat&logo=tailwindcss&logoColor=white)](https://tailwindcss.com/)
[![ApexCharts](https://img.shields.io/badge/ApexCharts-Charts-FF4560?style=flat)](https://apexcharts.com/)
[![Yandex 360](https://img.shields.io/badge/Yandex_360-API-FC3F1D?style=flat)](https://360.yandex.ru/)
[![Linter](https://img.shields.io/badge/Linter-golangci--lint-20B2AA?style=flat)](https://golangci-lint.run/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**Русский** | [English](#english)

---

## Русский

Модуль аналитики и аудита сервисов Яндекс 360.

Веб-сервис и фоновый сборщик данных на **Go** и **PostgreSQL** для мониторинга активности сотрудников в корпоративных сервисах **Яндекс 360** (Почта, Диск, Мессенджер, Телемост) и просмотра журналов аудит-событий безопасности.

### Содержание

- [Возможности](#возможности)
- [Архитектура](#архитектура)
- [Системные требования](#системные-требования)
- [Быстрый старт](#быстрый-старт)
- [Управление базой данных и тестирование](#управление-базой-данных-и-тестирование)
- [Справочник REST API](#справочник-rest-api)
- [Частые вопросы и решение проблем](#частые-вопросы-и-решение-проблем)
- [Лицензия](#лицензия)

### Возможности

#### Автоматический ETL-сбор данных

Отдельный CLI-воркер (`cmd/sync`) и встроенный суточный планировщик инкрементально выгружают статистику по всем сотрудникам организации:

- курсорная пагинация (`iteration_key`);
- пакетная запись в PostgreSQL (`pgx.Batch`);
- догрузка с последней даты в БД или за период `BACKFILL_DAYS` на пустой базе.

#### Аналитический дашборд

Доступен по адресу `http://localhost:8080`.

| Компонент | Описание |
|---|---|
| KPI-карточки | 5 сводных показателей: вовлечённость штата, Почта, Диск, Мессенджер, Телемост |
| Графики | Динамика по дням и распределение долей по сервисам (**ApexCharts**) |
| Фильтр дат | Глобальная фильтрация по диапазону дат |
| Таблица сотрудников | Живой поиск по ФИО, логину и `user_id`, пагинация, модальное окно со всеми 21 метриками и датами последнего входа |
| Аудит-логи | Журнал безопасности Диска и Почты с фильтрацией по пользователю, типу события и датам, просмотр сырого JSON |
| Темы | Светлая тема по умолчанию и переключатель тёмной с сохранением выбора в `localStorage` |

### Архитектура

```text
YaStat/
├── cmd/
│   ├── server/main.go          # Веб-сервер (REST API + статика UI + фоновый планировщик)
│   └── sync/main.go            # Консольный воркер разовой/периодической синхронизации
├── internal/
│   ├── config/                 # Загрузка и валидация конфигурации из .env и окружения
│   ├── handler/                # HTTP-обработчики REST API
│   ├── model/                  # Доменные структуры и модели ответов Яндекс 360 API
│   ├── repository/             # Слой работы с PostgreSQL (пакетные вставки и SQL-агрегации)
│   ├── syncer/                 # Оркестратор инкрементальной загрузки статистики и аудит-логов
│   └── yandex/                 # HTTP-клиент API Яндекс 360 (OAuth, пагинация)
├── web/
│   ├── index.html              # Одностраничный интерфейс дашборда (Tailwind CSS)
│   └── app.js                  # Клиентская логика, графики ApexCharts и работа с API
├── docker-compose.yaml         # Контейнер PostgreSQL 17
├── init.sql                    # SQL-схема таблиц и индексов (применяется при старте БД)
├── seed.sql                    # Лёгкий демонстрационный набор данных для локальной отладки
├── Makefile                    # Команды сборки, тестирования, линтера и управления БД
└── .env.example                # Шаблон переменных окружения
```

### Системные требования

| Инструмент | Версия | Обязательность |
|---|---|---|
| Go | 1.27.1+ | да |
| Docker и Docker Compose | Docker Desktop (Windows/macOS) или Docker Engine + Compose Plugin (Linux) | да |
| Git | любая актуальная | да |
| Make, golangci-lint | любая | опционально, для автоматизации |

#### Установка зависимостей по ОС

**Windows 10 / 11**

Откройте PowerShell **от имени администратора** и установите пакеты через `winget`:

```powershell
winget install Git.Git
winget install GoLang.Go
winget install Docker.DockerDesktop

# Опционально (для использования команд make):
winget install GnuWin32.Make
```

После установки Docker Desktop запустите его из меню «Пуск» и дождитесь статуса **Engine running** в трее.

**macOS (Intel / Apple Silicon)**

Установите инструменты через [Homebrew](https://brew.sh):

```bash
brew install git go make golangci-lint
brew install --cask docker
```

Запустите приложение **Docker** из папки «Программы» и дождитесь запуска демона.

**Linux (Ubuntu / Debian)**

```bash
sudo apt update
sudo apt install -y git make curl ca-certificates

# Установка Docker Engine и Docker Compose
curl -fsSL https://get.docker.com | sudo sh
sudo usermod -aG docker $USER
newgrp docker

# Установка Go (актуальный архив с go.dev)
curl -LO https://go.dev/dl/go1.27.1.linux-amd64.tar.gz
sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf go1.27.1.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin:$HOME/go/bin' >> ~/.bashrc
source ~/.bashrc
```

### Быстрый старт

Шаги ниже общие для всех ОС.

#### 1. Клонирование репозитория и настройка `.env`

```bash
git clone <URL_вашего_репозитория> YaStat
cd YaStat
```

Создайте файл `.env` из шаблона.

Linux / macOS (bash/zsh):

```bash
cp .env.example .env
```

Windows (PowerShell):

```powershell
Copy-Item .env.example .env
```

Откройте `.env` в любом текстовом редакторе и укажите свой OAuth-токен Яндекс 360:

```ini
PORT=8080

DB_HOST=localhost
DB_PORT=5432
DB_USER=admin
DB_PASSWORD=admin123
DB_NAME=yastat

YANDEX_TOKEN=ваш_oauth_токен_яндекс_360
YANDEX_ORG_ID=
BACKFILL_DAYS=7
```

| Параметр | Описание |
|---|---|
| `YANDEX_TOKEN` | **Обязательный** OAuth-токен приложения Яндекс 360 с правом `ya360_data:read_reports` (для статистики) и опционально `ya360_security:audit_log_disk`, `ya360_security:audit_log_mail` (для журналов аудита) |
| `YANDEX_ORG_ID` | ID организации в Яндекс 360. Если оставить пустым, сервис определит его автоматически при первом запуске через Directory API |
| `BACKFILL_DAYS` | За сколько прошедших дней выгружать историю при первом запуске на пустой базе (по умолчанию `7`) |

#### 2. Запуск базы данных PostgreSQL 17

Поднимите контейнер с базой данных. Таблицы и индексы из `init.sql` создадутся автоматически при первой инициализации тома:

```bash
docker compose up -d
```

Проверьте, что контейнер запущен и готов принимать подключения:

```bash
docker ps
```

#### 3. Наполнение базы данными

Выберите один из двух вариантов.

**Вариант А: демонстрационные данные**

Без запросов в Яндекс API, занимает около 0.1 секунды. Подходит для быстрой проверки интерфейса, графиков и вкладки аудит-логов: **10 тестовых сотрудников**, **7 дней активности** и примеры событий безопасности.

Linux / macOS:

```bash
make seed
```

Windows (PowerShell) или без make:

```powershell
Get-Content seed.sql | docker exec -i yastat_db psql -U admin -d yastat
```

В Git Bash / Linux / macOS без `make`:

```bash
docker exec -i yastat_db psql -U admin -d yastat < seed.sql
```

**Вариант Б: реальные данные из API Яндекс 360**

Выгружает реальных сотрудников и статистику из вашей организации. Для первого теста рекомендуется указать `-days 1` или `-days 2`.

Linux / macOS:

```bash
make sync
```

Windows / macOS / Linux (напрямую через Go):

```bash
go run ./cmd/sync -days 1
```

Запуск `go run ./cmd/sync` без флага `-days` выполнит инкрементальную синхронизацию с последней даты в БД или за период `BACKFILL_DAYS`.

#### 4. Запуск веб-сервера и открытие дашборда

Linux / macOS:

```bash
make run
```

Windows / macOS / Linux (напрямую через Go):

```bash
go run ./cmd/server
```

После появления в консоли сообщения:

```text
YaStat web server listening on http://localhost:8080
```

откройте в браузере адрес `http://localhost:8080`.

### Управление базой данных и тестирование

#### Очистка базы данных

Если нужно переключиться с тестовых данных (`seed.sql`) на реальные данные из API (или наоборот).

Linux / macOS:

```bash
make reset-db
```

Windows / macOS / Linux (напрямую через Docker):

```bash
docker exec -i yastat_db psql -U admin -d yastat -c "TRUNCATE TABLE user_daily_stats, audit_logs, users RESTART IDENTITY CASCADE;"
```

#### Автотесты и проверка качества кода

> Для интеграционных тестов пакета `internal/repository` должен быть запущен контейнер `yastat_db`. Тесты автоматически создадут отдельную временную БД `yastat_test` и не затронут основные данные.

| Задача | Команда | Через make |
|---|---|---|
| Все тесты с отчётом покрытия | `go test -coverprofile=coverage.out ./...` | `make test` |
| Тесты с детектором гонок | `go test -race -v ./...` | `make test-race` |
| Проверка линтером | `golangci-lint run ./...` | `make check` |

Просмотр покрытия:

```bash
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

### Справочник REST API

| Метод | Эндпоинт | Query-параметры | Описание |
|:---:|---|---|---|
| `GET` | `/api/kpi` | `from`, `to` (`YYYY-MM-DD`) | Сводные KPI по всем сервисам и границы дат в БД |
| `GET` | `/api/charts/daily` | `from`, `to`, `user_id` | Агрегированная активность по дням для графиков |
| `GET` | `/api/users` | `from`, `to`, `search`, `limit`, `offset` | Список сотрудников с суммарными метриками и поиском |
| `GET` | `/api/users/{id}/stats` | `from`, `to` | Профиль сотрудника и его ежедневная статистика |
| `GET` | `/api/audit-logs` | `from`, `to`, `user_id`, `event_type`, `limit`, `offset` | Журнал событий безопасности с фильтрацией |

Пример запроса:

```bash
curl "http://localhost:8080/api/kpi?from=2026-12-01&to=2026-12-04"
```

### Частые вопросы и решение проблем

#### `warning: failed to fetch disk/mail audit logs: unexpected status 403`

Это **не ошибка приложения**: статистика сотрудников при этом успешно сохраняется.

Статус `403 Forbidden` означает, что у OAuth-токена есть право на отчёты (`ya360_data:read_reports`), но не выданы права администратора безопасности (`ya360_security:audit_log_disk` и `ya360_security:audit_log_mail`). Чтобы посмотреть работу вкладки «Аудит-логи» без этих прав на боевом токене, загрузите демонстрационные данные (`seed.sql`).

#### `bind: address already in use` при запуске сервера

Порт `8080` занят другим процессом. Укажите свободный порт в `.env`, например `PORT=8081`, и перезапустите сервер.

#### На Windows не работает команда `make`

Все команды из `Makefile` дублируются стандартными командами `go run ...` и `docker exec ...`, приведёнными в разделах выше. `make` не является обязательным для сборки и запуска.

### Лицензия

Проект распространяется под лицензией MIT. Подробности в файле [LICENSE](LICENSE).

---

## English

[Вернуться к русской версии](#русский)

Analytics and audit module for Yandex 360 services.

A web service and background data collector written in **Go** and **PostgreSQL**. It monitors employee activity across corporate **Yandex 360** services (Mail, Disk, Messenger, Telemost) and lets you browse security audit event logs.

### Table of Contents

- [Features](#features)
- [Architecture](#architecture-1)
- [Requirements](#requirements)
- [Quick Start](#quick-start)
- [Database Management and Testing](#database-management-and-testing)
- [REST API Reference](#rest-api-reference)
- [Troubleshooting](#troubleshooting)
- [License](#license)

### Features

#### Automated ETL

A standalone CLI worker (`cmd/sync`) and a built-in daily scheduler incrementally load statistics for every employee of the organization:

- cursor-based pagination (`iteration_key`);
- batched writes to PostgreSQL (`pgx.Batch`);
- resume from the last date stored in the database, or backfill `BACKFILL_DAYS` days on an empty one.

#### Analytics Dashboard

Available at `http://localhost:8080`.

| Component | Description |
|---|---|
| KPI cards | 5 summary indicators: staff engagement, Mail, Disk, Messenger, Telemost |
| Charts | Daily dynamics and per-service share distribution (**ApexCharts**) |
| Date filter | Global date range filtering |
| Employee table | Live search by full name, login and `user_id`, pagination, and a modal with all 21 metrics and last login dates |
| Audit logs | Security event journal for Disk and Mail with filters by user, event type and dates, plus raw JSON view |
| Themes | Light theme by default, dark theme toggle persisted in `localStorage` |

### Architecture

```text
YaStat/
├── cmd/
│   ├── server/main.go          # Web server (REST API + static UI + background scheduler)
│   └── sync/main.go            # Console worker for one-off / periodic synchronization
├── internal/
│   ├── config/                 # Configuration loading and validation from .env and environment
│   ├── handler/                # REST API HTTP handlers
│   ├── model/                  # Domain structures and Yandex 360 API response models
│   ├── repository/             # PostgreSQL layer (batch inserts and SQL aggregations)
│   ├── syncer/                 # Orchestrator for incremental statistics and audit log loading
│   └── yandex/                 # Yandex 360 API HTTP client (OAuth, pagination)
├── web/
│   ├── index.html              # Single-page dashboard UI (Tailwind CSS)
│   └── app.js                  # Client logic, ApexCharts and API calls
├── docker-compose.yaml         # PostgreSQL 17 container
├── init.sql                    # SQL schema of tables and indexes (applied on DB start)
├── seed.sql                    # Lightweight demo dataset for local debugging
├── Makefile                    # Build, test, lint and database management commands
└── .env.example                # Environment variable template
```

### Requirements

| Tool | Version | Required |
|---|---|---|
| Go | 1.27.1+ | yes |
| Docker and Docker Compose | Docker Desktop (Windows/macOS) or Docker Engine + Compose Plugin (Linux) | yes |
| Git | any recent version | yes |
| Make, golangci-lint | any | optional, for automation |

#### Installing dependencies

**Windows 10 / 11**

Open PowerShell **as administrator** and install packages with `winget`:

```powershell
winget install Git.Git
winget install GoLang.Go
winget install Docker.DockerDesktop

# Optional (to use make commands):
winget install GnuWin32.Make
```

After installing Docker Desktop, launch it from the Start menu and wait for the **Engine running** status in the tray.

**macOS (Intel / Apple Silicon)**

Install the tools with [Homebrew](https://brew.sh):

```bash
brew install git go make golangci-lint
brew install --cask docker
```

Launch **Docker** from the Applications folder and wait for the daemon to start.

**Linux (Ubuntu / Debian)**

```bash
sudo apt update
sudo apt install -y git make curl ca-certificates

# Install Docker Engine and Docker Compose
curl -fsSL https://get.docker.com | sudo sh
sudo usermod -aG docker $USER
newgrp docker

# Install Go (current archive from go.dev)
curl -LO https://go.dev/dl/go1.27.1.linux-amd64.tar.gz
sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf go1.27.1.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin:$HOME/go/bin' >> ~/.bashrc
source ~/.bashrc
```

### Quick Start

The steps below are the same for all operating systems.

#### 1. Clone the repository and configure `.env`

```bash
git clone <your_repository_url> YaStat
cd YaStat
```

Create the `.env` file from the template.

Linux / macOS (bash/zsh):

```bash
cp .env.example .env
```

Windows (PowerShell):

```powershell
Copy-Item .env.example .env
```

Open `.env` in any text editor and set your Yandex 360 OAuth token:

```ini
PORT=8080

DB_HOST=localhost
DB_PORT=5432
DB_USER=admin
DB_PASSWORD=admin123
DB_NAME=yastat

YANDEX_TOKEN=your_yandex_360_oauth_token
YANDEX_ORG_ID=
BACKFILL_DAYS=7
```

| Parameter | Description |
|---|---|
| `YANDEX_TOKEN` | **Required.** Yandex 360 application OAuth token with the `ya360_data:read_reports` scope (statistics) and, optionally, `ya360_security:audit_log_disk` and `ya360_security:audit_log_mail` (audit logs) |
| `YANDEX_ORG_ID` | Yandex 360 organization ID. If left empty, the service detects it automatically on first start via the Directory API |
| `BACKFILL_DAYS` | How many past days of history to load on the first run against an empty database (default `7`) |

#### 2. Start PostgreSQL 17

Bring up the database container. Tables and indexes from `init.sql` are created automatically on first volume initialization:

```bash
docker compose up -d
```

Check that the container is running and ready for connections:

```bash
docker ps
```

#### 3. Populate the database

Pick one of the two options.

**Option A: demo data**

No Yandex API requests, takes about 0.1 seconds. Good for a quick check of the interface, charts and the audit log tab: **10 test employees**, **7 days of activity** and sample security events.

Linux / macOS:

```bash
make seed
```

Windows (PowerShell) or without make:

```powershell
Get-Content seed.sql | docker exec -i yastat_db psql -U admin -d yastat
```

In Git Bash / Linux / macOS without `make`:

```bash
docker exec -i yastat_db psql -U admin -d yastat < seed.sql
```

**Option B: real data from the Yandex 360 API**

Loads real employees and statistics from your organization. For a first test it is recommended to pass `-days 1` or `-days 2`.

Linux / macOS:

```bash
make sync
```

Windows / macOS / Linux (directly via Go):

```bash
go run ./cmd/sync -days 1
```

Running `go run ./cmd/sync` without the `-days` flag performs an incremental sync from the last date in the database, or for the `BACKFILL_DAYS` period.

#### 4. Start the web server and open the dashboard

Linux / macOS:

```bash
make run
```

Windows / macOS / Linux (directly via Go):

```bash
go run ./cmd/server
```

Once the console prints:

```text
YaStat web server listening on http://localhost:8080
```

open `http://localhost:8080` in your browser.

### Database Management and Testing

#### Resetting the database

To switch from test data (`seed.sql`) to real API data, or the other way around.

Linux / macOS:

```bash
make reset-db
```

Windows / macOS / Linux (directly via Docker):

```bash
docker exec -i yastat_db psql -U admin -d yastat -c "TRUNCATE TABLE user_daily_stats, audit_logs, users RESTART IDENTITY CASCADE;"
```

#### Tests and code quality checks

> Integration tests of the `internal/repository` package require the `yastat_db` container to be running. They automatically create a separate temporary database `yastat_test` and do not touch your main data.

| Task | Command | Via make |
|---|---|---|
| All tests with coverage report | `go test -coverprofile=coverage.out ./...` | `make test` |
| Tests with the race detector | `go test -race -v ./...` | `make test-race` |
| Linter | `golangci-lint run ./...` | `make check` |

Viewing coverage:

```bash
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

### REST API Reference

| Method | Endpoint | Query parameters | Description |
|:---:|---|---|---|
| `GET` | `/api/kpi` | `from`, `to` (`YYYY-MM-DD`) | Summary KPIs across all services and date bounds in the database |
| `GET` | `/api/charts/daily` | `from`, `to`, `user_id` | Aggregated daily activity for charts |
| `GET` | `/api/users` | `from`, `to`, `search`, `limit`, `offset` | Employee list with total metrics and search |
| `GET` | `/api/users/{id}/stats` | `from`, `to` | Employee profile and daily statistics |
| `GET` | `/api/audit-logs` | `from`, `to`, `user_id`, `event_type`, `limit`, `offset` | Security event journal with filtering |

Example request:

```bash
curl "http://localhost:8080/api/kpi?from=2026-12-01&to=2026-12-04"
```

### Troubleshooting

#### `warning: failed to fetch disk/mail audit logs: unexpected status 403`

This is **not an application error**: employee statistics are still saved successfully.

The `403 Forbidden` status means the OAuth token has the reports scope (`ya360_data:read_reports`) but lacks the security administrator scopes (`ya360_security:audit_log_disk` and `ya360_security:audit_log_mail`). To try the "Audit logs" tab without these scopes on a production token, load the demo data (`seed.sql`).

#### `bind: address already in use` on server start

Port `8080` is taken by another process. Set a free port in `.env`, for example `PORT=8081`, and restart the server.

#### `make` does not work on Windows

Every `Makefile` command is duplicated by plain `go run ...` and `docker exec ...` commands shown above. `make` is not required to build or run the project.

### License

Distributed under the MIT License. See [LICENSE](LICENSE) for details.