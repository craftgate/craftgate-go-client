package adapter

import (
	"testing"
)

func TestPayment_Is3DSecureCallbackVerified(t *testing.T) {
	const callbackKey = "merchantThreeDsCallbackKeySndbox"
	const validHash = "1d3fa1e51fe7c350185c5a7f8c3ff513a991367b08c16a56f4ab9abeb738a1e1"
	params := func(hash string) map[string]string {
		p := map[string]string{
			"paymentId":        "5",
			"conversationData": "conversation-data",
			"conversationId":   "conversation-id",
			"status":           "SUCCESS",
			"completeStatus":   "WAITING",
		}
		if hash != "" {
			p["hash"] = hash
		}
		return p
	}

	tests := []struct {
		name        string
		callbackKey string
		params      map[string]string
		want        bool
	}{
		{"valid hash", callbackKey, params(validHash), true},
		{"different hash", callbackKey, params("1d3fa1e51fe7c350185c5a7f8c3ff513a991367b08c16a56f4ab9abeb738a1e2"), false},
		{"shorter hash", callbackKey, params(validHash[1:]), false},
		{"longer hash", callbackKey, params(validHash + "0"), false},
		{"missing hash", callbackKey, params(""), false},
		{"empty callback key", "", params(validHash), false},
		{"nil params", callbackKey, nil, false},
	}

	payment := &Payment{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := payment.Is3DSecureCallbackVerified(tt.callbackKey, tt.params); got != tt.want {
				t.Errorf("Is3DSecureCallbackVerified() = %v, want %v", got, tt.want)
			}
		})
	}
}
