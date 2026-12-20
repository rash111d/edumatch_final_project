EduMatch — краткий запуск

Без Docker
1. Распакуйте архив. Установите PostgreSQL, Go 1.23+ и Node.js 22+.
2. Создайте базу PostgreSQL. В backend скопируйте .env.example в .env и настройте DATABASE_URL и JWT_SECRET.
3. В папке backend выполните go mod download, затем go run ./cmd.
4. В другом окне в папке frontend выполните npm ci, затем npm run dev.
5. Откройте http://localhost:3000 и зарегистрируйтесь. Создайте проект, затем войдите другим аккаунтом в отдельном профиле браузера и подайте заявку.
6. Необязательно для локального показа из backend выполните go run ./cmd/test-accounts.
   author.test@edumatch.local / EduMatchTest123!
   student.test@edumatch.local / EduMatchTest123!
7. Для Telegram заполните TELEGRAM_BOT_TOKEN и TELEGRAM_BOT_USERNAME в backend/.env. В отдельном окне из backend выполните $env:RUN_MODE="bot", затем go run ./cmd.
8. Тесты backend из папки backend запускаются командой go test ./...

С Docker
Скопируйте .env.example в .env, настройте секреты и выполните docker compose up --build -d. Для Telegram используйте профиль telegram. Подробности в README.md.
