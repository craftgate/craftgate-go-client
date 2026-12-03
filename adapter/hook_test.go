package adapter

import (
	"testing"
)

func TestHook_IsWebhookVerified(t *testing.T) {
	const merchantHookKey = "Aoh7tReTybO6wOjBmOJFFsOR53SBojEp"
	const validSignature = "0wRB5XqWJxwwPbn5Z9TcbHh8EGYFufSYTsRMB74N094="
	webhookData := WebhookData{
		EventType:      WebhookEventType_API_VERIFY_AND_AUTH,
		EventTimestamp: 1661521221,
		Status:         WebhookStatus_SUCCESS,
		PayloadId:      "584",
	}

	tests := []struct {
		name            string
		merchantHookKey string
		signature       string
		want            bool
	}{
		{"valid signature", merchantHookKey, validSignature, true},
		{"different signature", merchantHookKey, "0wRB5XqWJxwwPbn5Z9TcbHh8EGYFufSYTsRMB74N095=", false},
		{"empty signature", merchantHookKey, "", false},
		{"shorter signature", merchantHookKey, validSignature[1:], false},
		{"longer signature", merchantHookKey, validSignature + "A", false},
		{"empty merchant hook key", "", validSignature, false},
	}

	hook := &Hook{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hook.IsWebhookVerified(tt.merchantHookKey, tt.signature, webhookData); got != tt.want {
				t.Errorf("IsWebhookVerified() = %v, want %v", got, tt.want)
			}
		})
	}
}
