package resend

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCreateWebhook(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/webhooks", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		ret := `
		{
			"object": "webhook",
			"id": "4dd369bc-aa82-4ff3-97de-514ae3000ee0",
			"signing_secret": "whsec_xxxxxxxxxx"
		}`
		fmt.Fprintf(w, ret)
	})

	req := &CreateWebhookRequest{
		Endpoint: "https://webhook.example.com/handler",
		Events:   []string{"email.sent", "email.delivered", "email.bounced"},
	}
	resp, err := client.Webhooks.Create(req)
	if err != nil {
		t.Errorf("Webhooks.Create returned error: %v", err)
	}
	assert.Equal(t, "webhook", resp.Object)
	assert.Equal(t, "4dd369bc-aa82-4ff3-97de-514ae3000ee0", resp.Id)
	assert.Equal(t, "whsec_xxxxxxxxxx", resp.SigningSecret)
}

func TestCreateWebhookWithContext(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/webhooks", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		ret := `
		{
			"object": "webhook",
			"id": "test-webhook-id",
			"signing_secret": "whsec_test_secret"
		}`
		fmt.Fprintf(w, ret)
	})

	ctx := context.Background()
	req := &CreateWebhookRequest{
		Endpoint: "https://webhook.example.com/handler",
		Events:   []string{"email.sent"},
	}
	resp, err := client.Webhooks.CreateWithContext(ctx, req)
	if err != nil {
		t.Errorf("Webhooks.CreateWithContext returned error: %v", err)
	}
	assert.Equal(t, "webhook", resp.Object)
	assert.Equal(t, "test-webhook-id", resp.Id)
	assert.Equal(t, "whsec_test_secret", resp.SigningSecret)
}

func TestGetWebhook(t *testing.T) {
	setup()
	defer teardown()

	webhookId := "4dd369bc-aa82-4ff3-97de-514ae3000ee0"

	mux.HandleFunc(fmt.Sprintf("/webhooks/%s", webhookId), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		ret := `
		{
			"object": "webhook",
			"id": "4dd369bc-aa82-4ff3-97de-514ae3000ee0",
			"created_at": "2023-08-22 15:28:00+00",
			"status": "enabled",
			"endpoint": "https://webhook.example.com/handler",
			"events": ["email.sent", "email.received"],
			"signing_secret": "whsec_xxxxxxxxxx"
		}`
		fmt.Fprintf(w, ret)
	})

	resp, err := client.Webhooks.Get(webhookId)
	if err != nil {
		t.Errorf("Webhooks.Get returned error: %v", err)
	}
	assert.Equal(t, "webhook", resp.Object)
	assert.Equal(t, "4dd369bc-aa82-4ff3-97de-514ae3000ee0", resp.Id)
	assert.Equal(t, "2023-08-22 15:28:00+00", resp.CreatedAt)
	assert.Equal(t, "enabled", resp.Status)
	assert.Equal(t, "https://webhook.example.com/handler", resp.Endpoint)
	assert.Equal(t, 2, len(resp.Events))
	assert.Equal(t, "email.sent", resp.Events[0])
	assert.Equal(t, "email.received", resp.Events[1])
	assert.Equal(t, "whsec_xxxxxxxxxx", resp.SigningSecret)
}

func TestGetWebhookWithContext(t *testing.T) {
	setup()
	defer teardown()

	webhookId := "test-webhook-id"

	mux.HandleFunc(fmt.Sprintf("/webhooks/%s", webhookId), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		ret := `
		{
			"object": "webhook",
			"id": "test-webhook-id",
			"created_at": "2024-01-01 00:00:00+00",
			"status": "enabled",
			"endpoint": "https://test.example.com/webhook",
			"events": ["email.delivered"],
			"signing_secret": "whsec_test_secret"
		}`
		fmt.Fprintf(w, ret)
	})

	ctx := context.Background()
	resp, err := client.Webhooks.GetWithContext(ctx, webhookId)
	if err != nil {
		t.Errorf("Webhooks.GetWithContext returned error: %v", err)
	}
	assert.Equal(t, "webhook", resp.Object)
	assert.Equal(t, "test-webhook-id", resp.Id)
	assert.Equal(t, "2024-01-01 00:00:00+00", resp.CreatedAt)
	assert.Equal(t, "enabled", resp.Status)
	assert.Equal(t, "https://test.example.com/webhook", resp.Endpoint)
	assert.Equal(t, 1, len(resp.Events))
	assert.Equal(t, "email.delivered", resp.Events[0])
	assert.Equal(t, "whsec_test_secret", resp.SigningSecret)
}

func TestUpdateWebhook(t *testing.T) {
	setup()
	defer teardown()

	webhookId := "430eed87-632a-4ea6-90db-0aace67ec228"

	mux.HandleFunc(fmt.Sprintf("/webhooks/%s", webhookId), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPatch)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		ret := `
		{
			"object": "webhook",
			"id": "430eed87-632a-4ea6-90db-0aace67ec228"
		}`
		fmt.Fprintf(w, ret)
	})

	endpoint := "https://new-webhook.example.com/handler"
	status := "enabled"
	req := &UpdateWebhookRequest{
		Endpoint: &endpoint,
		Events:   []string{"email.sent", "email.delivered"},
		Status:   &status,
	}
	resp, err := client.Webhooks.Update(webhookId, req)
	if err != nil {
		t.Errorf("Webhooks.Update returned error: %v", err)
	}
	assert.Equal(t, "webhook", resp.Object)
	assert.Equal(t, "430eed87-632a-4ea6-90db-0aace67ec228", resp.Id)
}

func TestUpdateWebhookWithContext(t *testing.T) {
	setup()
	defer teardown()

	webhookId := "test-update-id"

	mux.HandleFunc(fmt.Sprintf("/webhooks/%s", webhookId), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPatch)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		ret := `
		{
			"object": "webhook",
			"id": "test-update-id"
		}`
		fmt.Fprintf(w, ret)
	})

	ctx := context.Background()
	status := "disabled"
	req := &UpdateWebhookRequest{
		Status: &status,
	}
	resp, err := client.Webhooks.UpdateWithContext(ctx, webhookId, req)
	if err != nil {
		t.Errorf("Webhooks.UpdateWithContext returned error: %v", err)
	}
	assert.Equal(t, "webhook", resp.Object)
	assert.Equal(t, "test-update-id", resp.Id)
}

func TestListWebhooks(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/webhooks", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		ret := `
		{
			"object": "list",
			"has_more": false,
			"data": [
				{
					"id": "7ab123cd-ef45-6789-abcd-ef0123456789",
					"created_at": "2023-09-10 10:15:30+00",
					"status": "disabled",
					"endpoint": "https://first-webhook.example.com/handler",
					"events": ["email.delivered", "email.bounced"]
				},
				{
					"id": "4dd369bc-aa82-4ff3-97de-514ae3000ee0",
					"created_at": "2023-08-22 15:28:00+00",
					"status": "enabled",
					"endpoint": "https://second-webhook.example.com/receive",
					"events": ["email.received"]
				}
			]
		}`
		fmt.Fprintf(w, ret)
	})

	resp, err := client.Webhooks.List()
	if err != nil {
		t.Errorf("Webhooks.List returned error: %v", err)
	}
	assert.Equal(t, "list", resp.Object)
	assert.Equal(t, false, resp.HasMore)
	assert.Equal(t, 2, len(resp.Data))
	assert.Equal(t, "7ab123cd-ef45-6789-abcd-ef0123456789", resp.Data[0].Id)
	assert.Equal(t, "disabled", resp.Data[0].Status)
	assert.Equal(t, "https://first-webhook.example.com/handler", resp.Data[0].Endpoint)
	assert.Equal(t, 2, len(resp.Data[0].Events))
	assert.Equal(t, "4dd369bc-aa82-4ff3-97de-514ae3000ee0", resp.Data[1].Id)
	assert.Equal(t, "enabled", resp.Data[1].Status)
}

func TestListWebhooksWithOptions(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/webhooks", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)

		// Verify query parameters
		query := r.URL.Query()
		assert.Equal(t, "10", query.Get("limit"))
		assert.Equal(t, "cursor123", query.Get("after"))

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		ret := `
		{
			"object": "list",
			"has_more": true,
			"data": [
				{
					"id": "webhook-1",
					"created_at": "2024-01-01 00:00:00+00",
					"status": "enabled",
					"endpoint": "https://test.example.com/webhook",
					"events": ["email.sent"]
				}
			]
		}`
		fmt.Fprintf(w, ret)
	})

	limit := 10
	after := "cursor123"
	options := &ListOptions{
		Limit: &limit,
		After: &after,
	}

	resp, err := client.Webhooks.ListWithOptions(context.Background(), options)
	if err != nil {
		t.Errorf("Webhooks.ListWithOptions returned error: %v", err)
	}
	assert.Equal(t, "list", resp.Object)
	assert.Equal(t, true, resp.HasMore)
	assert.Equal(t, 1, len(resp.Data))
}

func TestListWebhookEvents(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/webhooks/webhook-id/events", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		assert.Equal(t, "10", r.URL.Query().Get("limit"))
		assert.Equal(t, "msg_1srOrx2ZWZBpBUvZwXKQmoEYga2", r.URL.Query().Get("after"))
		fmt.Fprint(w, `{
			"object": "list",
			"has_more": true,
			"data": [{"id":"msg_1srOrx2ZWZBpBUvZwXKQmoEYga2","type":"email.sent","created_at":"2026-08-22T15:28:00.000Z","status":"success"}]
		}`)
	})

	limit := 10
	after := "msg_1srOrx2ZWZBpBUvZwXKQmoEYga2"
	resp, err := client.Webhooks.ListEventsWithOptions(context.Background(), "webhook-id", &ListWebhookEventsOptions{Limit: &limit, After: &after})

	assert.NoError(t, err)
	assert.Equal(t, "list", resp.Object)
	assert.True(t, resp.HasMore)
	assert.Equal(t, WebhookEventLog{
		Id:        "msg_1srOrx2ZWZBpBUvZwXKQmoEYga2",
		Type:      "email.sent",
		CreatedAt: "2026-08-22T15:28:00.000Z",
		Status:    WebhookEventStatusSuccess,
	}, resp.Data[0])
}

func TestGetWebhookEvent(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/webhooks/webhook-id/events/msg_1srOrx2ZWZBpBUvZwXKQmoEYga2", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		fmt.Fprint(w, `{
			"object": "webhook_event",
			"id": "msg_1srOrx2ZWZBpBUvZwXKQmoEYga2",
			"type": "email.sent",
			"created_at": "2026-08-22T15:28:00.000Z",
			"status": "failed",
			"next_attempt_at": null,
			"payload": {"type":"email.sent","data":{"email_id":"email-id"}}
		}`)
	})

	resp, err := client.Webhooks.GetEvent("webhook-id", "msg_1srOrx2ZWZBpBUvZwXKQmoEYga2")

	assert.NoError(t, err)
	assert.Equal(t, "webhook_event", resp.Object)
	assert.Equal(t, WebhookEventStatusFailed, resp.Status)
	assert.Nil(t, resp.NextAttemptAt)
	assert.Equal(t, "email.sent", resp.Payload["type"])
	assert.Equal(t, "email-id", resp.Payload["data"].(map[string]any)["email_id"])
}

func TestReplayWebhookEvent(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/webhooks/webhook-id/events/msg_1srOrx2ZWZBpBUvZwXKQmoEYga2/replay", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		fmt.Fprint(w, `{"object":"webhook_event","id":"msg_1srOrx2ZWZBpBUvZwXKQmoEYga2"}`)
	})

	resp, err := client.Webhooks.ReplayEvent("webhook-id", "msg_1srOrx2ZWZBpBUvZwXKQmoEYga2")

	assert.NoError(t, err)
	assert.Equal(t, "webhook_event", resp.Object)
	assert.Equal(t, "msg_1srOrx2ZWZBpBUvZwXKQmoEYga2", resp.Id)
}

func TestListWebhookEventAttempts(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/webhooks/webhook-id/events/msg_1srOrx2ZWZBpBUvZwXKQmoEYga2/attempts", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodGet)
		assert.Equal(t, "5", r.URL.Query().Get("limit"))
		assert.Equal(t, "atmpt_2ZbUCwvGmIT4mLIN6d3Yz0Ainbd", r.URL.Query().Get("after"))
		fmt.Fprint(w, `{
			"object": "list",
			"has_more": false,
			"data": [{"id":"atmpt_2ZbUCwvGmIT4mLIN6d3Yz0Ainbd","http_status_code":200,"response":"{\"ok\":true}","sent_at":"2026-08-22T15:33:12.000Z"}]
		}`)
	})

	limit := 5
	after := "atmpt_2ZbUCwvGmIT4mLIN6d3Yz0Ainbd"
	resp, err := client.Webhooks.ListEventAttemptsWithOptions(context.Background(), "webhook-id", "msg_1srOrx2ZWZBpBUvZwXKQmoEYga2", &ListWebhookEventAttemptsOptions{Limit: &limit, After: &after})

	assert.NoError(t, err)
	assert.Equal(t, "list", resp.Object)
	assert.False(t, resp.HasMore)
	assert.Equal(t, WebhookEventAttempt{
		Id:             "atmpt_2ZbUCwvGmIT4mLIN6d3Yz0Ainbd",
		HttpStatusCode: 200,
		Response:       `{"ok":true}`,
		SentAt:         "2026-08-22T15:33:12.000Z",
	}, resp.Data[0])
}

func TestRotateWebhookSigningSecret(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/webhooks/webhook-id/signing-secret/rotate", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodPost)
		fmt.Fprint(w, `{"object":"webhook","id":"webhook-id","signing_secret":"whsec_rotated_secret"}`)
	})

	resp, err := client.Webhooks.RotateSigningSecret("webhook-id")

	assert.NoError(t, err)
	assert.Equal(t, "webhook", resp.Object)
	assert.Equal(t, "webhook-id", resp.Id)
	assert.Equal(t, "whsec_rotated_secret", resp.SigningSecret)
}

func TestRemoveWebhook(t *testing.T) {
	setup()
	defer teardown()

	webhookId := "4dd369bc-aa82-4ff3-97de-514ae3000ee0"

	mux.HandleFunc(fmt.Sprintf("/webhooks/%s", webhookId), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		ret := `
		{
			"object": "webhook",
			"id": "4dd369bc-aa82-4ff3-97de-514ae3000ee0",
			"deleted": true
		}`
		fmt.Fprintf(w, ret)
	})

	resp, err := client.Webhooks.Remove(webhookId)
	if err != nil {
		t.Errorf("Webhooks.Remove returned error: %v", err)
	}
	assert.Equal(t, "webhook", resp.Object)
	assert.Equal(t, "4dd369bc-aa82-4ff3-97de-514ae3000ee0", resp.Id)
	assert.Equal(t, true, resp.Deleted)
}

func TestRemoveWebhookWithContext(t *testing.T) {
	setup()
	defer teardown()

	webhookId := "test-delete-id"

	mux.HandleFunc(fmt.Sprintf("/webhooks/%s", webhookId), func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, http.MethodDelete)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		ret := `
		{
			"object": "webhook",
			"id": "test-delete-id",
			"deleted": true
		}`
		fmt.Fprintf(w, ret)
	})

	ctx := context.Background()
	resp, err := client.Webhooks.RemoveWithContext(ctx, webhookId)
	if err != nil {
		t.Errorf("Webhooks.RemoveWithContext returned error: %v", err)
	}
	assert.Equal(t, "webhook", resp.Object)
	assert.Equal(t, "test-delete-id", resp.Id)
	assert.Equal(t, true, resp.Deleted)
}

func TestInboxWebhookEventConstants(t *testing.T) {
	assert.Equal(t, []string{
		"inbox.created",
		"inbox.updated",
		"inbox.deleted",
		"inbox.thread.created",
		"inbox.email.received",
		"inbox.email.sent",
		"inbox.thread.folder.updated",
		"inbox.thread.assigned",
		"inbox.thread.unassigned",
		"inbox.thread.labels.updated",
		"inbox.draft.created",
		"inbox.draft.updated",
		"inbox.draft.sent",
		"inbox.draft.deleted",
	}, []string{
		EventInboxCreated,
		EventInboxUpdated,
		EventInboxDeleted,
		EventInboxThreadCreated,
		EventInboxEmailReceived,
		EventInboxEmailSent,
		EventInboxThreadFolderUpdated,
		EventInboxThreadAssigned,
		EventInboxThreadUnassigned,
		EventInboxThreadLabelsUpdated,
		EventInboxDraftCreated,
		EventInboxDraftUpdated,
		EventInboxDraftSent,
		EventInboxDraftDeleted,
	})
}

func TestVerifyWebhook(t *testing.T) {
	c := NewClient("")
	rawSecret := []byte("0123456789abcdef0123456789abcdef")
	secret := "whsec_" + base64.StdEncoding.EncodeToString(rawSecret)
	payload := `{"type":"email.sent","data":{"email_id":"123"}}`
	id := "msg_2KWP5mF123456"

	sign := func(msgID, ts, body string) string {
		mac := hmac.New(sha256.New, rawSecret)
		mac.Write([]byte(fmt.Sprintf("%s.%s.%s", msgID, ts, body)))
		return "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))
	}

	nowUnix := time.Now().Unix()
	nowTS := strconv.FormatInt(nowUnix, 10)
	validOpts := func() VerifyWebhookOptions {
		return VerifyWebhookOptions{
			Payload:       payload,
			WebhookSecret: secret,
			Headers: WebhookHeaders{
				Id:        id,
				Timestamp: nowTS,
				Signature: sign(id, nowTS, payload),
			},
		}
	}

	assert.Equal(t, 300, DefaultWebhookToleranceSeconds)

	t.Run("valid signature", func(t *testing.T) {
		opts := validOpts()
		assert.NoError(t, c.Webhooks.Verify(&opts))
	})

	t.Run("multiple signatures with one valid", func(t *testing.T) {
		opts := validOpts()
		opts.Headers.Signature = "v1,invalid invalidformat " + opts.Headers.Signature
		assert.NoError(t, c.Webhooks.Verify(&opts))
	})

	t.Run("invalid inputs", func(t *testing.T) {
		cases := []struct {
			name    string
			mutate  func(*VerifyWebhookOptions)
			nilOpts bool
			wantErr string
		}{
			{name: "nil options", nilOpts: true, wantErr: "options cannot be nil"},
			{name: "empty payload", mutate: func(o *VerifyWebhookOptions) { o.Payload = "" }, wantErr: "payload cannot be empty"},
			{name: "empty secret", mutate: func(o *VerifyWebhookOptions) { o.WebhookSecret = "" }, wantErr: "webhook secret cannot be empty"},
			{name: "missing id", mutate: func(o *VerifyWebhookOptions) { o.Headers.Id = "" }, wantErr: "svix-id header is required"},
			{name: "missing timestamp", mutate: func(o *VerifyWebhookOptions) { o.Headers.Timestamp = "" }, wantErr: "svix-timestamp header is required"},
			{name: "missing signature", mutate: func(o *VerifyWebhookOptions) { o.Headers.Signature = "" }, wantErr: "svix-signature header is required"},
			{name: "non-numeric timestamp", mutate: func(o *VerifyWebhookOptions) { o.Headers.Timestamp = "not-a-timestamp" }, wantErr: "invalid timestamp format"},
			{name: "invalid base64 secret", mutate: func(o *VerifyWebhookOptions) { o.WebhookSecret = "whsec_!!!not-base64!!!" }, wantErr: "failed to decode webhook secret"},
			{name: "signature mismatch", mutate: func(o *VerifyWebhookOptions) { o.Payload = `{"type":"email.bounced"}` }, wantErr: "no matching signature found"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if tc.nilOpts {
					assert.ErrorContains(t, c.Webhooks.Verify(nil), tc.wantErr)
					return
				}
				opts := validOpts()
				tc.mutate(&opts)
				assert.ErrorContains(t, c.Webhooks.Verify(&opts), tc.wantErr)
			})
		}
	})

	t.Run("timestamp outside tolerance window", func(t *testing.T) {
		for _, offset := range []int64{-600, 600} {
			ts := strconv.FormatInt(nowUnix+offset, 10)
			opts := validOpts()
			opts.Headers.Timestamp = ts
			opts.Headers.Signature = sign(id, ts, payload)
			assert.ErrorContains(t, c.Webhooks.Verify(&opts), "timestamp outside tolerance window")
		}
	})
}
