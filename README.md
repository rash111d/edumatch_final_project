# EduMatch

EduMatch помогает студентам создавать учебные проекты и находить участников. Студенты заполняют профили, указывают навыки и доступное время. Автор публикует проект, получает заявки и принимает участников.

## Возможности

- Регистрация, вход и выход с JWT access/refresh. Пароли хешируются с помощью bcrypt.
- Профили студентов, аватары, навыки с уровнями 1–5 и запросы на подтверждение навыков.
- Создание, редактирование и удаление собственных проектов.
- Поиск, фильтры и пагинация проектов.
- Подача заявок, принятие и отклонение автором, просмотр состава команды.
- Smart Team Builder с ролями и подбором по навыкам, времени и надёжности.
- Приглашения в команду и взаимная оценка участников после завершения проекта.
- Уведомления, чат проекта и подключение Telegram при настройке бота.

## Технологии

| Часть | Технологии |
| --- | --- |
| Frontend | Next.js 16, React 19, TypeScript, Tailwind CSS |
| Backend | Go, Gin, GORM, JWT, bcrypt, WebSocket |
| База данных | PostgreSQL |
| Кеш | Redis, опционален при локальном запуске |
| Инфраструктура | Docker Compose, опционален |

## Запуск на Windows без Docker

### 1. Установите программы

Понадобятся PostgreSQL, Go 1.23+ и Node.js 22+ с npm. pgAdmin 4 можно использовать для управления PostgreSQL. Убедитесь, что служба PostgreSQL запущена.

Проверка версий в PowerShell

~~~powershell
go version
node --version
npm --version
~~~

### 2. Настройте базу данных

В pgAdmin создайте базу и пользователя с правом создавать таблицы в её схеме public. Если база EduMatch уже настроена, используйте её.

Откройте настройки backend

~~~powershell
cd C:\Users\Rashid\Desktop\edumatch\backend
if (!(Test-Path .env)) { Copy-Item .env.example .env }
notepad .env
~~~

В backend/.env укажите действительные параметры подключения. Пример формата

~~~dotenv
APP_ENV=development
DATABASE_URL=postgres://USER:PASSWORD@localhost:5432/DATABASE?sslmode=disable
JWT_SECRET=YOUR_PRIVATE_RANDOM_SECRET
~~~

Замените USER, PASSWORD и DATABASE своими значениями. Спецсимволы в пароле URL нужно кодировать.

Для JWT_SECRET используйте случайное значение длиной от 32 символов. Сгенерировать его можно командой

~~~powershell
node -e "console.log(require('crypto').randomBytes(32).toString('hex'))"
~~~

Сохраните файл. Если backend/.env уже настроен и работает, оставьте его значения. Не публикуйте заполненный .env.

### 3. Запустите backend

Первый терминал PowerShell

~~~powershell
cd C:\Users\Rashid\Desktop\edumatch\backend
go mod download
go run ./cmd
~~~

Оставьте терминал открытым. Миграции применяются при запуске. Redis можно не устанавливать для локального запуска.

### 4. Запустите frontend

Второй терминал PowerShell

~~~powershell
cd C:\Users\Rashid\Desktop\edumatch\frontend
npm ci
npm run dev
~~~

npm ci нужен после распаковки или изменения зависимостей. При следующих запусках обычно достаточно npm run dev.

Откройте http://localhost:3000.

Проверка backend в третьем терминале

~~~powershell
Invoke-RestMethod http://localhost:8080/health
~~~

Ожидаемый статус — ok.

Для остановки серверов нажмите Ctrl+C в их терминалах.

## Тестовые аккаунты

| Назначение | Email | Пароль |
| --- | --- | --- |
| Автор проекта | author.test@edumatch.local | EduMatchTest123! |
| Студент | student.test@edumatch.local | EduMatchTest123! |

Эти аккаунты предназначены для локального показа. Они уже созданы в исходной локальной базе.

В новой базе после первого запуска backend создайте их вручную командой

~~~powershell
cd C:\Users\Rashid\Desktop\edumatch\backend
go run ./cmd/test-accounts
~~~

Команда доступна в development и test. Она не создаёт проекты.

Оба аккаунта изначально являются студентами. При создании проекта пользователь становится его автором.

Для обычной работы доступна регистрация новых пользователей.

## Демонстрация с двумя аккаунтами

1. Войдите как автор и откройте «Проекты».
2. Создайте проект, заполните описание, дедлайн, число мест и навыки.
3. Откройте окно инкогнито или другой профиль браузера.
4. Войдите как студент либо зарегистрируйте нового пользователя.
5. Найдите проект и отправьте заявку.
6. В первом окне откройте «Заявки» и вкладку «Входящие».
7. Примите заявку.
8. Во втором окне проверьте статус и состав команды.

## Telegram

1. Создайте бота в BotFather или используйте своего существующего бота.
2. В backend/.env заполните TELEGRAM_BOT_TOKEN и TELEGRAM_BOT_USERNAME. Имя указывается без @. Токен храните в секрете.
3. Перезапустите backend после изменения .env.
4. В отдельном терминале запустите worker

~~~powershell
cd C:\Users\Rashid\Desktop\edumatch\backend
$env:RUN_MODE="bot"
go run ./cmd
~~~

5. Откройте настройки EduMatch, нажмите «Подключить Telegram» и перейдите по ссылке.

Команды бота

- /start — запуск и привязка аккаунта.
- /projects — проекты пользователя.
- /invites — приглашения.
- /on — включить уведомления.
- /off — выключить уведомления.

Для работы уведомлений worker должен оставаться запущенным.

Если токен был опубликован, перевыпустите его через BotFather и обновите настройки.

## Переменные окружения

| Переменная | Назначение |
| --- | --- |
| APP_ENV | development, test или production |
| RUN_MODE | api или bot |
| PORT | Порт backend, по умолчанию 8080 |
| DATABASE_URL | URL подключения PostgreSQL |
| JWT_SECRET | Секрет подписи JWT |
| JWT_ACCESS_TTL_MINUTES | Время жизни access-токена |
| JWT_REFRESH_TTL_DAYS | Время жизни refresh-токена |
| FRONTEND_URL | Адрес frontend |
| API_BASE_URL | Адрес backend |
| CORS_ORIGINS | Разрешённые адреса frontend через запятую |
| REDIS_ADDR, REDIS_PASSWORD, REDIS_DB | Подключение Redis |
| TELEGRAM_BOT_TOKEN | Секретный токен бота |
| TELEGRAM_BOT_USERNAME | Имя бота |
| UPLOAD_DIR | Каталог загруженных файлов |

Для изменения адреса API во frontend создайте frontend/.env.local из frontend/.env.local.example и измените NEXT_PUBLIC_API_URL и NEXT_PUBLIC_WS_URL.

Перезапустите frontend.

## Тесты и сборка

Backend

~~~powershell
cd C:\Users\Rashid\Desktop\edumatch\backend
go test ./...
go vet ./...
go build ./...
~~~

Frontend

~~~powershell
cd C:\Users\Rashid\Desktop\edumatch\frontend
npm run typecheck
npm run lint
npm run build
~~~

## Структура проекта

~~~text
backend/
  cmd/                   запуск API и тестовых аккаунтов
  internal/config/       конфигурация и подключение к БД
  internal/entities/     модели
  internal/handlers/     HTTP-обработчики
  internal/services/     бизнес-логика
  internal/repositories/ запросы PostgreSQL
  internal/middleware/   проверка доступа
  internal/telegrambot/  Telegram worker
  migrations/            описание миграций

frontend/
  app/                   страницы Next.js
  components/            компоненты интерфейса
  services/              API-клиент

docs/
  API.md                 маршруты API
  DEPLOYMENT.md          настройка Linux VPS

docker-compose.yml       запуск через Docker
~~~

## API

Базовый адрес локального API — http://localhost:8080/api/v1.

Полное описание маршрутов находится в docs/API.md.

| Метод | Маршрут | Назначение |
| --- | --- | --- |
| POST | /auth/register | Регистрация |
| POST | /auth/login | Вход |
| POST | /auth/refresh | Обновление токенов |
| GET | /projects | Список проектов |
| POST | /projects | Создание проекта |
| POST | /projects/:id/applications | Подача заявки |
| GET | /applications/mine | Отправленные заявки |
| GET | /applications/incoming | Входящие заявки |
| PATCH | /applications/:id/status | Решение автора |

## Docker Compose

Docker Desktop нужен только для запуска через Docker на Windows.

В корне проекта скопируйте .env.example в .env, если файл ещё не существует. Задайте POSTGRES_PASSWORD и JWT_SECRET.

~~~powershell
cd C:\Users\Rashid\Desktop\edumatch
if (!(Test-Path .env)) { Copy-Item .env.example .env }
notepad .env
~~~

После сохранения настроек выполните

~~~powershell
docker compose up --build -d
docker compose ps
~~~

Для Telegram заполните переменные бота в корневом .env и запустите профиль

~~~powershell
docker compose --profile telegram up --build -d
~~~

Frontend доступен по адресу http://localhost:3000.

API доступен по адресу http://localhost:8080.

Локальный PostgreSQL может занимать порт 5432. Перед запуском Compose проверьте доступность портов.

Не используйте docker compose down -v, если нужно сохранить данные базы.

Остановка контейнеров

~~~powershell
docker compose down
~~~

## Безопасность и развёртывание

Не добавляйте заполненные .env и токены в Git.

Для production задайте собственные секреты, HTTPS и разрешённые CORS origins.

Не используйте публичные тестовые пароли на открытом сервере.

Инструкции для Linux VPS и резервного копирования находятся в docs/DEPLOYMENT.md.

Развёртывание требует отдельного сервера и настройки.