package adapter

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

type Hook struct {
	Client *Client
}

func (c *Hook) IsWebhookVerified(merchantHookKey, incomingSignature string, webhookData WebhookData) bool {
	if merchantHookKey == "" || incomingSignature == "" {
		return false
	}

	data := fmt.Sprintf("%s%d%s%s", webhookData.EventType, webhookData.EventTimestamp, webhookData.Status, webhookData.PayloadId)

	mac := hmac.New(sha256.New, []byte(merchantHookKey))
	mac.Write([]byte(data))
	signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	// Constant time comparison so the signature cannot be guessed by measuring response times.
	return hmac.Equal([]byte(signature), []byte(incomingSignature))
}
