package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/firlans/finance-tracker-app/backend/internal/infra"
	"github.com/sirupsen/logrus"
)

const telegramAPIURL = "https://api.telegram.org"

type telegramBot struct {
	ID int64 `json:"id"`
}

type telegramUpdate struct {
	UpdateID int64            `json:"update_id"`
	Message  *telegramMessage `json:"message,omitempty"`
}

type telegramMessage struct {
	Chat telegramChat `json:"chat"`
	Text string       `json:"text,omitempty"`
}

type telegramChat struct {
	ID int64 `json:"id"`
}

type telegramAPIResponse struct {
	OK          bool            `json:"ok"`
	Description string          `json:"description"`
	Result      json.RawMessage `json:"result"`
}

type botClient interface {
	GetUpdates(ctx context.Context, offset int64, timeout int) ([]telegramUpdate, error)
	SendMessage(ctx context.Context, chatID int64, text string) error
}

type telegramClient struct {
	token      string
	httpClient *http.Client
}

func main() {
	log := logrus.New()
	log.SetFormatter(&logrus.TextFormatter{
		FullTimestamp:   true,
		TimestampFormat: "2006-01-02 15:04:05",
	})

	config := infra.NewViper()
	token := strings.TrimSpace(os.Getenv("TELEGRAM_BOT_TOKEN"))
	if token == "" {
		token = strings.TrimSpace(os.Getenv("BOT_TOKEN"))
	}
	if token == "" {
		token = strings.TrimSpace(config.GetString("telegram.bot_token"))
	}
	if token == "" {
		log.Fatal("telegram.bot_token belum diatur di config.json atau environment variable")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	client := &telegramClient{
		token: token,
		httpClient: &http.Client{
			Timeout: 45 * time.Second,
		},
	}
	bot, err := client.getMe(ctx)
	if err != nil {
		log.Fatalf("Gagal terhubung ke Telegram: %v", err)
	}
	log.Infof("Koneksi Telegram berhasil untuk bot ID %d; listener aktif", bot.ID)

	if err := listen(ctx, client, log); err != nil {
		log.Fatalf("Listener Telegram berhenti dengan error: %v", err)
	}
}

func listen(ctx context.Context, client botClient, log *logrus.Logger) error {
	var offset int64

	for {
		updates, err := client.GetUpdates(ctx, offset, 30)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}

			log.WithError(err).Error("Gagal menerima update Telegram; mencoba kembali")
			timer := time.NewTimer(2 * time.Second)
			select {
			case <-ctx.Done():
				timer.Stop()
				return nil
			case <-timer.C:
			}
			continue
		}

		for _, update := range updates {
			if update.UpdateID >= offset {
				offset = update.UpdateID + 1
			}

			if isHelpCommand(update.Message) {
				reply := "Bot Telegram terhubung dan aktif.\nPerintah tersedia:\n/help - Menampilkan pesan bantuan ini"
				if err := client.SendMessage(ctx, update.Message.Chat.ID, reply); err != nil {
					log.WithError(err).Error("Gagal mengirim balasan /help ke Telegram")
				}
			}
		}
	}
}

func isHelpCommand(msg *telegramMessage) bool {
	if msg == nil {
		return false
	}
	fields := strings.Fields(msg.Text)
	if len(fields) == 0 {
		return false
	}
	cmd := fields[0]
	if idx := strings.IndexByte(cmd, '@'); idx != -1 {
		cmd = cmd[:idx]
	}
	return cmd == "/help"
}

func (c *telegramClient) getMe(ctx context.Context) (*telegramBot, error) {
	var bot telegramBot
	if err := c.call(ctx, "getMe", struct{}{}, &bot); err != nil {
		return nil, err
	}
	return &bot, nil
}

func (c *telegramClient) GetUpdates(ctx context.Context, offset int64, timeout int) ([]telegramUpdate, error) {
	payload := struct {
		Offset  int64 `json:"offset,omitempty"`
		Timeout int   `json:"timeout"`
	}{
		Offset:  offset,
		Timeout: timeout,
	}

	var updates []telegramUpdate
	if err := c.call(ctx, "getUpdates", payload, &updates); err != nil {
		return nil, err
	}
	return updates, nil
}

func (c *telegramClient) SendMessage(ctx context.Context, chatID int64, text string) error {
	payload := struct {
		ChatID int64  `json:"chat_id"`
		Text   string `json:"text"`
	}{
		ChatID: chatID,
		Text:   text,
	}
	return c.call(ctx, "sendMessage", payload, nil)
}

func (c *telegramClient) call(ctx context.Context, method string, payload any, result any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode Telegram %s request: %w", method, err)
	}

	endpoint := fmt.Sprintf("%s/bot%s/%s", telegramAPIURL, c.token, method)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create Telegram %s request: %s", method, c.redact(err.Error()))
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send Telegram %s request: %s", method, c.redact(err.Error()))
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("read Telegram %s response: %w", method, err)
	}

	var apiResponse telegramAPIResponse
	if err := json.Unmarshal(responseBody, &apiResponse); err != nil {
		return fmt.Errorf("decode Telegram %s response: %w", method, err)
	}
	if !apiResponse.OK {
		description := apiResponse.Description
		if description == "" {
			description = "Telegram API returned ok=false"
		}
		return fmt.Errorf("Telegram API %s failed: %s", method, c.redact(description))
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("Telegram API %s returned HTTP %d", method, resp.StatusCode)
	}

	if result != nil && len(apiResponse.Result) > 0 {
		if err := json.Unmarshal(apiResponse.Result, result); err != nil {
			return fmt.Errorf("decode Telegram %s result: %w", method, err)
		}
	}
	return nil
}

func (c *telegramClient) redact(value string) string {
	if c.token == "" {
		return value
	}
	return strings.ReplaceAll(value, c.token, "[redacted]")
}
