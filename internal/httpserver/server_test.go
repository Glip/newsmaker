package httpserver

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"newsmaker/internal/channels"
	"newsmaker/internal/cryptoutil"
	"newsmaker/internal/db"
	"newsmaker/internal/publish"
	"newsmaker/internal/settings"
)

func TestImmediateSendSurvivesClientDisconnect(t *testing.T) {
	database, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	box, err := cryptoutil.NewBox("test-secret")
	if err != nil {
		t.Fatal(err)
	}
	store := channels.NewStore(database, box)
	id, err := store.Create(channels.Channel{Platform: channels.PlatformMAX, Name: "test", TargetID: "1", Credential: "token", Enabled: true})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s := &Server{
		db: database, channels: store, settings: settings.NewStore(database), tmp: t.TempDir(),
		dispatch: &publish.Dispatcher{Publishers: map[channels.Platform]publish.Publisher{
			channels.PlatformMAX: disconnectPublisher{cancel: cancel},
		}},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/send", strings.NewReader(fmt.Sprintf(`{"text":"test","channel_ids":[%d]}`, id))).WithContext(ctx)
	res := httptest.NewRecorder()
	s.apiSend(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("send returned %d: %s", res.Code, res.Body.String())
	}
	var ok bool
	if err := database.QueryRow(`SELECT ok FROM send_results WHERE channel_id = ?`, id).Scan(&ok); err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatalf("client disconnect interrupted publishing: %s", res.Body.String())
	}
}

type disconnectPublisher struct{ cancel context.CancelFunc }

func (disconnectPublisher) Platform() channels.Platform { return channels.PlatformMAX }

func (p disconnectPublisher) Publish(ctx context.Context, _ channels.Channel, _ publish.Post, _ []string) (string, error) {
	p.cancel()
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		return "", fmt.Errorf("publish context has no timeout")
	}
	return "test-message", ctx.Err()
}
