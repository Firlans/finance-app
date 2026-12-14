package main

import (
	"context"
	"io"
	"reflect"
	"testing"

	"github.com/sirupsen/logrus"
)

type pollingTestClient struct {
	offsets  []int64
	updates  []telegramUpdate
	sentTo   []int64
	sentText []string
	cancel   context.CancelFunc
}

func (c *pollingTestClient) GetUpdates(_ context.Context, offset int64, _ int) ([]telegramUpdate, error) {
	c.offsets = append(c.offsets, offset)
	if len(c.offsets) == 1 {
		return c.updates, nil
	}

	c.cancel()
	return nil, context.Canceled
}

func (c *pollingTestClient) SendMessage(_ context.Context, chatID int64, text string) error {
	c.sentTo = append(c.sentTo, chatID)
	c.sentText = append(c.sentText, text)
	return nil
}

func TestListenAdvancesOffsetAndStopsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	client := &pollingTestClient{
		updates: []telegramUpdate{{UpdateID: 3}, {UpdateID: 5}},
		cancel:  cancel,
	}
	log := logrus.New()
	log.SetOutput(io.Discard)

	if err := listen(ctx, client, log); err != nil {
		t.Fatalf("listen returned an unexpected error: %v", err)
	}

	wantOffsets := []int64{0, 6}
	if !reflect.DeepEqual(client.offsets, wantOffsets) {
		t.Fatalf("poll offsets = %v, want %v", client.offsets, wantOffsets)
	}
}

func TestListenRespondsToHelpCommand(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	client := &pollingTestClient{
		updates: []telegramUpdate{
			{UpdateID: 1, Message: &telegramMessage{Chat: telegramChat{ID: 101}, Text: "halo"}},
			{UpdateID: 2, Message: &telegramMessage{Chat: telegramChat{ID: 202}, Text: "/help"}},
			{UpdateID: 3, Message: &telegramMessage{Chat: telegramChat{ID: 303}, Text: "/help@test_bot"}},
		},
		cancel: cancel,
	}
	log := logrus.New()
	log.SetOutput(io.Discard)

	if err := listen(ctx, client, log); err != nil {
		t.Fatalf("listen returned an unexpected error: %v", err)
	}

	wantSentTo := []int64{202, 303}
	if !reflect.DeepEqual(client.sentTo, wantSentTo) {
		t.Fatalf("sentTo = %v, want %v", client.sentTo, wantSentTo)
	}
}
