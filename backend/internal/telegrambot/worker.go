package telegrambot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"edumatch/backend/internal/domain"
	"edumatch/backend/internal/entities"
	"edumatch/backend/internal/repositories"
	"edumatch/backend/internal/services"
)

type Worker struct {
	token       string
	store       *repositories.Store
	telegram    *services.TelegramService
	invitations *services.InvitationService
	client      *http.Client
	baseURL     string
}

func New(token string, store *repositories.Store, telegram *services.TelegramService, invitations *services.InvitationService) *Worker {
	return &Worker{token: token, store: store, telegram: telegram, invitations: invitations, client: &http.Client{Timeout: 35 * time.Second}, baseURL: "https://api.telegram.org/bot" + token}
}

func (w *Worker) Run(ctx context.Context) error {
	if strings.TrimSpace(w.token) == "" {
		return errors.New("TELEGRAM_BOT_TOKEN is not configured")
	}
	var offset int64
	poll := time.NewTicker(2 * time.Second)
	defer poll.Stop()
	schedule := time.NewTicker(time.Hour)
	defer schedule.Stop()
	if err := w.dispatchPending(ctx); err != nil {
		fmt.Printf("telegram initial dispatch: %v\n", err)
	}
	if err := w.scheduleReminders(time.Now()); err != nil {
		fmt.Printf("telegram reminder scan: %v\n", err)
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-schedule.C:
			if err := w.scheduleReminders(time.Now()); err != nil {
				fmt.Printf("telegram reminder scan: %v\n", err)
			}
			if err := w.dispatchPending(ctx); err != nil {
				fmt.Printf("telegram notification dispatch: %v\n", err)
			}
		case <-poll.C:
			updates, err := w.updates(ctx, offset)
			if err != nil {
				fmt.Printf("telegram getUpdates: %v\n", err)
				continue
			}
			for _, update := range updates {
				if update.UpdateID >= offset {
					offset = update.UpdateID + 1
				}
				w.handleUpdate(ctx, update)
			}
			if err := w.dispatchPending(ctx); err != nil {
				fmt.Printf("telegram notification dispatch: %v\n", err)
			}
		}
	}
}

type telegramResponse[T any] struct {
	OK          bool   `json:"ok"`
	Result      T      `json:"result"`
	Description string `json:"description"`
}
type Update struct {
	UpdateID int64          `json:"update_id"`
	Message  *Message       `json:"message"`
	Callback *CallbackQuery `json:"callback_query"`
}
type Message struct {
	Text string       `json:"text"`
	From TelegramUser `json:"from"`
	Chat Chat         `json:"chat"`
}
type TelegramUser struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
}
type Chat struct {
	ID int64 `json:"id"`
}
type CallbackQuery struct {
	ID      string       `json:"id"`
	From    TelegramUser `json:"from"`
	Data    string       `json:"data"`
	Message *Message     `json:"message"`
}
type InlineButton struct {
	Text         string `json:"text"`
	CallbackData string `json:"callback_data"`
}
type InlineKeyboard struct {
	InlineKeyboard [][]InlineButton `json:"inline_keyboard"`
}

func (w *Worker) updates(ctx context.Context, offset int64) ([]Update, error) {
	var result []Update
	query := fmt.Sprintf("getUpdates?timeout=25&offset=%d", offset)
	err := w.call(ctx, query, nil, &result)
	return result, err
}

func (w *Worker) call(ctx context.Context, method string, payload any, result any) error {
	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		body = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.baseURL+"/"+method, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := w.client.Do(req)
	if err != nil {
		return errors.New("Telegram API request failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Telegram API HTTP %d", resp.StatusCode)
	}
	var envelope telegramResponse[json.RawMessage]
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return err
	}
	if !envelope.OK {
		return fmt.Errorf("Telegram API rejected request: %s", envelope.Description)
	}
	if result != nil && len(envelope.Result) > 0 {
		return json.Unmarshal(envelope.Result, result)
	}
	return nil
}

func (w *Worker) send(ctx context.Context, chatID int64, text string, keyboard *InlineKeyboard) error {
	payload := map[string]any{"chat_id": chatID, "text": text, "disable_web_page_preview": true}
	if keyboard != nil {
		payload["reply_markup"] = keyboard
	}
	return w.call(ctx, "sendMessage", payload, nil)
}

func (w *Worker) handleUpdate(ctx context.Context, update Update) {
	if update.Callback != nil {
		w.handleCallback(ctx, *update.Callback)
		return
	}
	if update.Message == nil {
		return
	}
	message := *update.Message
	command, argument, _ := strings.Cut(strings.TrimSpace(message.Text), " ")
	command = strings.ToLower(strings.SplitN(command, "@", 2)[0])
	switch command {
	case "/start":
		if argument == "" {
			_ = w.send(ctx, message.Chat.ID, "Привет! Подключите аккаунт EduMatch кнопкой «Подключить Telegram» в настройках, затем снова откройте ссылку бота.", nil)
			return
		}
		if err := w.telegram.ConsumeLink(strings.TrimSpace(argument), message.From.ID, message.Chat.ID); err != nil {
			_ = w.send(ctx, message.Chat.ID, "Ссылка недействительна или срок её действия истёк. Создайте новую ссылку в настройках EduMatch.", nil)
			return
		}
		_ = w.send(ctx, message.Chat.ID, "Telegram подключён к EduMatch. Команды: /projects, /invites, /on, /off.", nil)
	case "/projects":
		account, ok := w.accountFor(message.From.ID, message.Chat.ID)
		if !ok {
			_ = w.send(ctx, message.Chat.ID, "Сначала подключите аккаунт в настройках EduMatch.", nil)
			return
		}
		projects, err := w.store.CandidateProjects(account.UserID)
		if err != nil {
			_ = w.send(ctx, message.Chat.ID, "Не удалось загрузить проекты. Попробуйте позже.", nil)
			return
		}
		if len(projects) == 0 {
			_ = w.send(ctx, message.Chat.ID, "У вас пока нет проектов.", nil)
			return
		}
		lines := make([]string, 0, len(projects))
		for _, project := range projects {
			lines = append(lines, fmt.Sprintf("• %s — %s, дедлайн %s", project.Title, project.Status, project.Deadline.Format("02.01.2006")))
		}
		_ = w.send(ctx, message.Chat.ID, strings.Join(lines, "\n"), nil)
	case "/invites":
		account, ok := w.accountFor(message.From.ID, message.Chat.ID)
		if !ok {
			_ = w.send(ctx, message.Chat.ID, "Сначала подключите аккаунт в настройках EduMatch.", nil)
			return
		}
		items, err := w.store.UserInvitations(account.UserID)
		if err != nil {
			_ = w.send(ctx, message.Chat.ID, "Не удалось загрузить приглашения.", nil)
			return
		}
		count := 0
		for _, item := range items {
			if item.Status == entities.InvitationPending {
				count++
				keyboard := &InlineKeyboard{InlineKeyboard: [][]InlineButton{{{Text: "Принять", CallbackData: fmt.Sprintf("invite:%d:accept", item.ID)}, {Text: "Отказаться", CallbackData: fmt.Sprintf("invite:%d:reject", item.ID)}}}}
				_ = w.send(ctx, message.Chat.ID, fmt.Sprintf("Приглашение в проект «%s», роль «%s»", item.Project.Title, item.ProjectRole.Name), keyboard)
			}
		}
		if count == 0 {
			_ = w.send(ctx, message.Chat.ID, "Новых приглашений нет.", nil)
		}
	case "/on", "/off":
		account, ok := w.accountFor(message.From.ID, message.Chat.ID)
		if !ok {
			_ = w.send(ctx, message.Chat.ID, "Сначала подключите аккаунт в настройках EduMatch.", nil)
			return
		}
		enabled := command == "/on"
		if err := w.telegram.SetNotifications(account.UserID, enabled); err != nil {
			_ = w.send(ctx, message.Chat.ID, "Не удалось изменить настройку.", nil)
			return
		}
		if enabled {
			_ = w.send(ctx, message.Chat.ID, "Уведомления включены.", nil)
		} else {
			_ = w.send(ctx, message.Chat.ID, "Уведомления выключены.", nil)
		}
	default:
		_ = w.send(ctx, message.Chat.ID, "EduMatch: /start, /projects, /invites, /on, /off.", nil)
	}
}

func (w *Worker) accountFor(telegramID, chatID int64) (*entities.TelegramAccount, bool) {
	account, err := w.store.TelegramAccountByChat(chatID)
	return account, err == nil && account.TelegramID == telegramID
}

func (w *Worker) handleCallback(ctx context.Context, callback CallbackQuery) {
	if callback.Message == nil {
		return
	}
	parts := strings.Split(callback.Data, ":")
	if len(parts) != 3 || parts[0] != "invite" {
		_ = w.answerCallback(ctx, callback.ID, "Кнопка устарела")
		return
	}
	account, ok := w.accountFor(callback.From.ID, callback.Message.Chat.ID)
	if !ok {
		_ = w.answerCallback(ctx, callback.ID, "Сначала подключите аккаунт EduMatch")
		return
	}
	id, err := strconv.ParseUint(parts[1], 10, 64)
	if err != nil {
		_ = w.answerCallback(ctx, callback.ID, "Некорректное приглашение")
		return
	}
	status := entities.InvitationAccepted
	if parts[2] == "reject" {
		status = entities.InvitationRejected
	} else if parts[2] != "accept" {
		_ = w.answerCallback(ctx, callback.ID, "Неизвестное действие")
		return
	}
	if _, err := w.invitations.Respond(account.UserID, uint(id), status); err != nil {
		if errors.Is(err, domain.ErrConflict) {
			_ = w.answerCallback(ctx, callback.ID, "Приглашение уже обработано или проект заполнен")
		} else {
			_ = w.answerCallback(ctx, callback.ID, "Не удалось обработать приглашение")
		}
		return
	}
	_ = w.answerCallback(ctx, callback.ID, "Ответ сохранён")
	if status == entities.InvitationAccepted {
		_ = w.send(ctx, callback.Message.Chat.ID, "Вы приняли приглашение. Состав команды обновлён.", nil)
	} else {
		_ = w.send(ctx, callback.Message.Chat.ID, "Вы отказались от приглашения.", nil)
	}
}

func (w *Worker) answerCallback(ctx context.Context, id, text string) error {
	return w.call(ctx, "answerCallbackQuery", map[string]any{"callback_query_id": id, "text": text}, nil)
}

func (w *Worker) dispatchPending(ctx context.Context) error {
	logs, chats, err := w.store.PendingTelegramLogs(40)
	if err != nil {
		return err
	}
	for i, logEntry := range logs {
		attempts := logEntry.Attempts + 1
		var keyboard *InlineKeyboard
		if logEntry.ActionKind == "invitation" && logEntry.ActionID > 0 {
			keyboard = &InlineKeyboard{InlineKeyboard: [][]InlineButton{{{Text: "Принять", CallbackData: fmt.Sprintf("invite:%d:accept", logEntry.ActionID)}, {Text: "Отказаться", CallbackData: fmt.Sprintf("invite:%d:reject", logEntry.ActionID)}}}}
		}
		err := w.send(ctx, chats[i], logEntry.Text, keyboard)
		if err != nil {
			if len(err.Error()) > 500 {
				err = errors.New(err.Error()[:500])
			}
			_ = w.store.UpdateNotificationLog(logEntry.ID, "failed", err.Error(), attempts, nil)
			continue
		}
		now := time.Now()
		if err := w.store.UpdateNotificationLog(logEntry.ID, "sent", "", attempts, &now); err != nil {
			return err
		}
	}
	return nil
}

func (w *Worker) scheduleReminders(now time.Time) error {
	projects, err := w.store.DeadlineProjects(now, now.Add(24*time.Hour))
	if err != nil {
		return err
	}
	for _, project := range projects {
		users := map[uint]bool{project.OwnerID: true}
		for _, member := range project.Members {
			users[member.UserID] = true
		}
		for userID := range users {
			key := fmt.Sprintf("deadline:%d:%d:%d", project.ID, userID, project.Deadline.Unix())
			body := fmt.Sprintf("Дедлайн проекта «%s» наступит %s", project.Title, project.Deadline.Format("02.01.2006 15:04"))
			if err := w.store.CreateReminderIfMissing(userID, "deadline_reminder", "Скоро дедлайн", body, key, fmt.Sprintf("/projects/%d", project.ID)); err != nil {
				return err
			}
		}
	}
	invites, err := w.store.OldPendingInvitations(now.Add(-24 * time.Hour))
	if err != nil {
		return err
	}
	for _, invitation := range invites {
		key := fmt.Sprintf("invitation-reminder:%d", invitation.ID)
		body := fmt.Sprintf("Не забудьте ответить на приглашение в проект «%s»", invitation.Project.Title)
		if err := w.store.CreateReminderIfMissing(invitation.InviteeID, "invitation_reminder", "Ожидает ваш ответ", body, key, "/invitations"); err != nil {
			return err
		}
	}
	return nil
}
