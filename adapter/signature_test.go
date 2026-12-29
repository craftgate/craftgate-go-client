package adapter

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

func Test_SignatureUsesDecodedURL(t *testing.T) {
	const baseURL = "https://api.example.com"

	client, err := New("api-key", "secret-key", baseURL)
	if err != nil {
		t.Fatal(err)
	}

	for _, value := range []string{"order123", "ali@example.com", "Ayşe Yılmaz", "a+b", "A/12", "A#12", "10:00", "100%"} {
		t.Run(value, func(t *testing.T) {
			req, err := client.NewRequest(context.Background(), http.MethodGet, "/payments",
				SearchProductsRequest{ConversationId: value})
			if err != nil {
				t.Fatal(err)
			}

			want := GenerateHash(baseURL+"/payments?conversationId="+value, "api-key", "secret-key",
				req.Header.Get(RandomHeaderName), "")
			if got := req.Header.Get(SignatureHeaderName); got != want {
				t.Errorf("signature = %q, want %q (URL %s)", got, want, req.URL)
			}
			if got := req.URL.Query().Get("conversationId"); got != value {
				t.Errorf("sent value = %q, want %q", got, value)
			}
			if strings.Contains(req.URL.RawQuery, "+") {
				t.Errorf("query = %q, want spaces sent as %%20", req.URL.RawQuery)
			}
		})
	}
}
