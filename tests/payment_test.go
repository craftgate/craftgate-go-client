package tests

import (
	"context"
	"testing"

	"github.com/craftgate/craftgate-go-client/adapter"
	"github.com/davecgh/go-spew/spew"
	"github.com/stretchr/testify/require"
)

var paymentClient, _ = adapter.New("api-key", "secret-key", "https://sandbox-api.craftgate.io")

func TestPayment_CreatePayment(t *testing.T) {
	request := adapter.CreatePaymentRequest{
		Price:          1.25,
		PaidPrice:      1.25,
		Installment:    1,
		Currency:       adapter.Currency_TRY,
		PaymentGroup:   adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId: "foo-bar",
		ExternalId:     "115",
		Card: &adapter.Card{
			CardHolderName: "Card Holder",
			CardNumber:     "4256690000000001",
			ExpireYear:     "2035",
			ExpireMonth:    "11",
			Cvc:            "123",
		},
		Items: []adapter.PaymentItem{
			{
				Name:       "Item 1",
				Price:      1,
				ExternalId: "1",
			},
			{
				Name:       "Item 2",
				Price:      0.25,
				ExternalId: "2",
			},
		},
	}

	res, err := paymentClient.Payment.CreatePayment(context.Background(), request)

	require.NotNil(t, res.Id)
	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_CreateApmPayment(t *testing.T) {
	request := adapter.CreateApmPaymentRequest{
		ApmType:        adapter.ApmType_CASH_ON_DELIVERY,
		Price:          1.25,
		PaidPrice:      1.25,
		Currency:       adapter.Currency_TRY,
		PaymentGroup:   adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId: "foo-bar",
		ExternalId:     "115",
		Items: []adapter.PaymentItem{
			{
				Name:       "Item 1",
				Price:      1,
				ExternalId: "1",
			},
			{
				Name:       "Item 2",
				Price:      0.25,
				ExternalId: "2",
			},
		},
	}

	res, err := paymentClient.Payment.CreateApmPayment(context.Background(), request)

	require.NotNil(t, res.Id)
	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_RetrievePayment(t *testing.T) {
	paymentId := int64(1)
	res, err := paymentClient.Payment.RetrievePayment(context.Background(), paymentId)

	require.Equal(t, *res.Id, paymentId)
	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_Init3DSPayment(t *testing.T) {
	request := adapter.Init3DSPaymentRequest{
		Price:          1.25,
		PaidPrice:      1.25,
		Installment:    1,
		Currency:       adapter.Currency_TRY,
		PaymentGroup:   adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId: "foo-bar",
		ExternalId:     "115",
		Card: &adapter.Card{
			CardHolderName: "Card Holder",
			CardNumber:     "4256690000000001",
			ExpireYear:     "2035",
			ExpireMonth:    "11",
			Cvc:            "123",
		},
		Items: []adapter.PaymentItem{
			{
				Name:       "Item 1",
				Price:      1,
				ExternalId: "1",
			},
			{
				Name:       "Item 2",
				Price:      0.25,
				ExternalId: "2",
			},
		},
		CallbackUrl: "https://www.your-website.com/callback",
	}

	res, err := paymentClient.Payment.Init3DSPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	require.NotEmpty(t, *res.HtmlContent)
	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_Complete3DSPayment(t *testing.T) {
	request := adapter.Complete3DSPaymentRequest{
		PaymentId: 123,
	}
	res, err := paymentClient.Payment.Complete3DSPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_CreatePreAuthPayment(t *testing.T) {
	request := adapter.CreatePaymentRequest{
		Price:          1.25,
		PaidPrice:      1.25,
		Installment:    1,
		Currency:       adapter.Currency_TRY,
		PaymentGroup:   adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		PaymentPhase:   adapter.PaymentPhase_PRE_AUTH,
		ConversationId: "foo-bar",
		ExternalId:     "115",
		Card: &adapter.Card{
			CardHolderName: "Card Holder",
			CardNumber:     "4256690000000001",
			ExpireYear:     "2035",
			ExpireMonth:    "11",
			Cvc:            "123",
		},
		Items: []adapter.PaymentItem{
			{
				Name:       "Item 1",
				Price:      1,
				ExternalId: "1",
			},
			{
				Name:       "Item 2",
				Price:      0.25,
				ExternalId: "2",
			},
		},
	}

	res, err := paymentClient.Payment.CreatePayment(context.Background(), request)

	require.NotNil(t, res.Id)
	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_PostAuthPayment(t *testing.T) {
	request := adapter.PostAuthPaymentRequest{
		PaidPrice: 1.25,
	}
	res, err := paymentClient.Payment.PostAuthPayment(context.Background(), 123, request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitCheckoutPayment(t *testing.T) {
	request := adapter.InitCheckoutPaymentRequest{
		Price:          1.25,
		PaidPrice:      1.25,
		Currency:       adapter.Currency_TRY,
		PaymentGroup:   adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		PaymentPhase:   adapter.PaymentPhase_AUTH,
		ConversationId: "foo-bar",
		ExternalId:     "115",
		Items: []adapter.PaymentItem{
			{
				Name:       "Item 1",
				Price:      1,
				ExternalId: "1",
			},
			{
				Name:       "Item 2",
				Price:      0.25,
				ExternalId: "2",
			},
		},
		CallbackUrl: "https://www.your-website.com/callback",
	}
	res, err := paymentClient.Payment.InitCheckoutPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitCheckoutCardVerifyWithNon3DSAuthType(t *testing.T) {
	request := adapter.InitCheckoutCardVerifyRequest{
		VerificationPrice:         10,
		Currency:                  adapter.Currency_TRY,
		ConversationId:            "456d1297-908e-4bd6-a13b-4be31a6e47d5",
		CallbackUrl:               "https://www.your-website.com/craftgate-checkout-card-verify-callback",
		PaymentAuthenticationType: adapter.CardVerificationAuthType_NON_THREE_DS,
	}

	res, err := paymentClient.Payment.InitCheckoutCardVerify(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	require.NotNil(t, res)
	require.NotNil(t, res.PageUrl)
	require.NotNil(t, res.Token)
	require.NotNil(t, res.TokenExpireDate)
	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_RetrieveCheckoutCardVerify(t *testing.T) {
	res, err := paymentClient.Payment.RetrieveCheckoutCardVerify(context.Background(), "foo-bar")
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_RetrieveCheckoutPayment(t *testing.T) {
	res, err := paymentClient.Payment.RetrieveCheckoutPayment(context.Background(), "foo-bar")
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_ExpireCheckoutPayment(t *testing.T) {
	err := paymentClient.Payment.ExpireCheckoutPayment(context.Background(),
		adapter.ExpireCheckoutPaymentRequest{Token: "foo-bar"})

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_CreateDepositPayment(t *testing.T) {
	request := adapter.DepositPaymentRequest{
		Price:          100,
		BuyerMemberId:  1,
		ConversationId: "456d1297-908e-4bd6-a13b-4be31a6e47d5",
		Card: adapter.Card{
			CardHolderName: "Haluk Demir",
			CardNumber:     "5258640000000001",
			ExpireYear:     "2044",
			ExpireMonth:    "07",
			Cvc:            "000",
		},
	}
	res, err := paymentClient.Payment.CreateDepositPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_Init3DSDepositPayment(t *testing.T) {
	request := adapter.DepositPaymentRequest{
		Price:          100,
		BuyerMemberId:  1,
		CallbackUrl:    "https://www.your-website.com/craftgate-3DSecure-callback",
		ConversationId: "456d1297-908e-4bd6-a13b-4be31a6e47d5",
		Card: adapter.Card{
			CardHolderName: "Haluk Demir",
			CardNumber:     "5258640000000001",
			ExpireYear:     "2044",
			ExpireMonth:    "07",
			Cvc:            "000",
		},
	}
	res, err := paymentClient.Payment.Init3DSDepositPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_Complete3DSDepositPayment(t *testing.T) {
	request := adapter.Complete3DSPaymentRequest{
		PaymentId: 1,
	}
	res, err := paymentClient.Payment.Complete3DSDepositPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_CreateFundTransferDepositPayment(t *testing.T) {
	request := adapter.CreateFundTransferDepositPaymentRequest{
		Price:          100,
		BuyerMemberId:  1,
		ConversationId: "456d1297-908e-4bd6-a13b-4be31a6e47d5",
	}

	res, err := paymentClient.Payment.CreateFundTransferDepositPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitDepositApmPayment(t *testing.T) {
	request := adapter.InitApmDepositPaymentRequest{
		ApmType:        adapter.ApmType_PAPARA,
		Price:          1.25,
		Currency:       adapter.Currency_TRY,
		BuyerMemberId:  1,
		ConversationId: "foo-bar",
		CallbackUrl:    "https://www.your-website.com/callback",
		ClientIp:       "127.0.0.1",
	}
	res, err := paymentClient.Payment.InitApmDepositPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitGarantiPayPayment(t *testing.T) {
	request := adapter.InitGarantiPayPaymentRequest{
		Price:               100,
		PaidPrice:           100,
		Currency:            adapter.Currency_TRY,
		PaymentGroup:        adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId:      "456d1297-908e-4bd6-a13b-4be31a6e47d5",
		CallbackUrl:         "https://www.your-website.com/craftgate-garantipay-callback",
		EnabledInstallments: []int{1, 2},
		Items: []adapter.PaymentItem{
			{
				Name:       "Item 1",
				Price:      60,
				ExternalId: "1",
			},
			{
				Name:       "Item 2",
				Price:      40,
				ExternalId: "2",
			},
		},
		Installments: []adapter.GarantiPayInstallment{
			{
				Number:     2,
				TotalPrice: 120,
			},
			{
				Number:     3,
				TotalPrice: 125,
			},
		},
	}
	res, err := paymentClient.Payment.InitGarantiPayPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitApmPayment(t *testing.T) {
	request := adapter.InitApmPaymentRequest{
		ApmType:         adapter.ApmType_EDENRED,
		Price:           1.25,
		PaidPrice:       1.25,
		Currency:        adapter.Currency_TRY,
		PaymentGroup:    adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId:  "foo-bar",
		ApmUserIdentity: "4242424242424242",
		CallbackUrl:     "https://www.your-website.com/callback",
		Items: []adapter.PaymentItem{
			{
				Name:       "Item 1",
				Price:      1,
				ExternalId: "1",
			},
			{
				Name:       "Item 2",
				Price:      0.25,
				ExternalId: "2",
			},
		},
	}
	res, err := paymentClient.Payment.InitApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitMetropolApmPayment(t *testing.T) {
	request := adapter.InitApmPaymentRequest{
		ApmType:        adapter.ApmType_METROPOL,
		Price:          1.25,
		PaidPrice:      1.25,
		Currency:       adapter.Currency_TRY,
		PaymentGroup:   adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId: "foo-bar",
		Items: []adapter.PaymentItem{
			{
				Name:       "Item 1",
				Price:      1,
				ExternalId: "1",
			},
			{
				Name:       "Item 2",
				Price:      0.25,
				ExternalId: "2",
			},
		},
		AdditionalParams: map[string]string{
			"cardNumber": "6375780115068760",
		},
	}
	res, err := paymentClient.Payment.InitApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_CompleteMetropolApmPayment(t *testing.T) {
	request := adapter.CompleteApmPaymentRequest{
		PaymentId: 126,
		AdditionalParams: map[string]string{
			"otpCode":   "00000",
			"productId": "1",
			"walletId":  "1",
		},
	}
	res, err := paymentClient.Payment.CompleteApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitSetcardApmPayment(t *testing.T) {
	request := adapter.InitApmPaymentRequest{
		ApmType:        adapter.ApmType_SETCARD,
		Price:          1.25,
		PaidPrice:      1.25,
		Currency:       adapter.Currency_TRY,
		PaymentGroup:   adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId: "foo-bar",
		CallbackUrl:    "https://www.your-website.com/callback",
		Items: []adapter.PaymentItem{
			{
				Name:       "Item 1",
				Price:      1,
				ExternalId: "1",
			},
			{
				Name:       "Item 2",
				Price:      0.25,
				ExternalId: "2",
			},
		},
		AdditionalParams: map[string]string{
			"cardNumber": "77500131700998087",
		},
	}
	res, err := paymentClient.Payment.InitApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_CompleteSetcardApmPayment(t *testing.T) {
	request := adapter.CompleteApmPaymentRequest{
		PaymentId: 1,
		AdditionalParams: map[string]string{
			"otpCode": "00000",
		},
	}
	res, err := paymentClient.Payment.CompleteApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitSetcardGiftApmPayment(t *testing.T) {
	request := adapter.InitApmPaymentRequest{
		ApmType:        adapter.ApmType_SETCARD_GIFT,
		Price:          1.25,
		PaidPrice:      1.25,
		Currency:       adapter.Currency_TRY,
		PaymentGroup:   adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId: "foo-bar",
		CallbackUrl:    "https://www.your-website.com/callback",
		Items: []adapter.PaymentItem{
			{
				Name:       "Item 1",
				Price:      1,
				ExternalId: "1",
			},
			{
				Name:       "Item 2",
				Price:      0.25,
				ExternalId: "2",
			},
		},
		AdditionalParams: map[string]string{
			"cardNumber": "77500131700998087",
		},
	}
	res, err := paymentClient.Payment.InitApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_CompleteSetcardGiftApmPayment(t *testing.T) {
	request := adapter.CompleteApmPaymentRequest{
		PaymentId: 1,
		AdditionalParams: map[string]string{
			"otpCode": "00000",
		},
	}
	res, err := paymentClient.Payment.CompleteApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitIWalletApmPayment(t *testing.T) {
	request := adapter.InitApmPaymentRequest{
		ApmType:        adapter.ApmType_IWALLET,
		Price:          1.25,
		PaidPrice:      1.25,
		Currency:       adapter.Currency_TRY,
		PaymentGroup:   adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId: "foo-bar",
		CallbackUrl:    "https://www.your-website.com/callback",
		AdditionalParams: map[string]string{
			"cardNumber": "1111222233334444",
		},
		Items: []adapter.PaymentItem{
			{
				Name:       "Item 1",
				Price:      1,
				ExternalId: "1",
			},
			{
				Name:       "Item 2",
				Price:      0.25,
				ExternalId: "2",
			},
		},
	}
	res, err := paymentClient.Payment.InitApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_CompleteIWalletApmPayment(t *testing.T) {
	request := adapter.CompleteApmPaymentRequest{
		PaymentId: 126,
		AdditionalParams: map[string]string{
			"passCode": "00000",
		},
	}
	res, err := paymentClient.Payment.CompleteApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitTokenflexPayment(t *testing.T) {
	request := adapter.InitApmPaymentRequest{
		ApmType:        adapter.ApmType_TOKENFLEX,
		Price:          1.25,
		PaidPrice:      1.25,
		Currency:       adapter.Currency_TRY,
		PaymentGroup:   adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId: "foo-bar",
		AdditionalParams: map[string]string{
			"paymentCode": "123456",
		},
		CallbackUrl: "https://www.your-website.com/callback",
		Items: []adapter.PaymentItem{
			{
				Name:       "Item 1",
				Price:      1,
				ExternalId: "1",
			},
			{
				Name:       "Item 2",
				Price:      0.25,
				ExternalId: "2",
			},
		},
	}
	res, err := paymentClient.Payment.InitApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_CompleteTokenflexPayment(t *testing.T) {
	request := adapter.CompleteApmPaymentRequest{
		PaymentId: 1,
		AdditionalParams: map[string]string{
			"otpCode": "0000",
		},
	}
	res, err := paymentClient.Payment.CompleteApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitTokenflexGiftPayment(t *testing.T) {
	request := adapter.InitApmPaymentRequest{
		ApmType:        adapter.ApmType_TOKENFLEX_GIFT,
		Price:          1.25,
		PaidPrice:      1.25,
		Currency:       adapter.Currency_TRY,
		PaymentGroup:   adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId: "foo-bar",
		AdditionalParams: map[string]string{
			"paymentCode": "123456",
		},
		CallbackUrl: "https://www.your-website.com/callback",
		Items: []adapter.PaymentItem{
			{
				Name:       "Item 1",
				Price:      1,
				ExternalId: "1",
			},
			{
				Name:       "Item 2",
				Price:      0.25,
				ExternalId: "2",
			},
		},
	}
	res, err := paymentClient.Payment.InitApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_CompleteTokenflexGiftPayment(t *testing.T) {
	request := adapter.CompleteApmPaymentRequest{
		PaymentId: 1,
		AdditionalParams: map[string]string{
			"otpCode": "0000",
		},
	}
	res, err := paymentClient.Payment.CompleteApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitKlarnaApmPayment(t *testing.T) {
	request := adapter.InitApmPaymentRequest{
		ApmType:        adapter.ApmType_KLARNA,
		Price:          1,
		PaidPrice:      1,
		Currency:       adapter.Currency_USD,
		PaymentGroup:   adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId: "foo-bar",
		CallbackUrl:    "https://www.your-website.com/callback",
		Items: []adapter.PaymentItem{
			{
				Name:  "Item 1",
				Price: 0.6,
			},
			{
				Name:  "Item 2",
				Price: 0.4,
			},
		},
		AdditionalParams: map[string]string{
			"country": "de",
			"locale":  "en-DE",
		},
	}
	res, err := paymentClient.Payment.InitApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitAfterpayApmPayment(t *testing.T) {
	request := adapter.InitApmPaymentRequest{
		ApmType:        adapter.ApmType_AFTERPAY,
		Price:          1,
		PaidPrice:      1,
		Currency:       adapter.Currency_USD,
		PaymentGroup:   adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId: "foo-bar",
		CallbackUrl:    "https://www.your-website.com/callback",
		Items: []adapter.PaymentItem{
			{
				Name:  "Item 1",
				Price: 0.6,
			},
			{
				Name:  "Item 2",
				Price: 0.4,
			},
		},
	}
	res, err := paymentClient.Payment.InitApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitKaspiApmPayment(t *testing.T) {
	request := adapter.InitApmPaymentRequest{
		ApmType:        adapter.ApmType_KASPI,
		Price:          1,
		PaidPrice:      1,
		Currency:       adapter.Currency_KZT,
		PaymentGroup:   adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId: "foo-bar",
		CallbackUrl:    "https://www.your-website.com/callback",
		Items: []adapter.PaymentItem{
			{
				Name:  "Item 1",
				Price: 0.6,
			},
			{
				Name:  "Item 2",
				Price: 0.4,
			},
		},
	}
	res, err := paymentClient.Payment.InitApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitTompayApmPayment(t *testing.T) {
	additionalParams := make(map[string]string)
	additionalParams["phone"] = "phone"
	additionalParams["channel"] = "channel"

	request := adapter.InitApmPaymentRequest{
		ApmType:        adapter.ApmType_TOMPAY,
		Price:          1,
		PaidPrice:      1,
		Currency:       adapter.Currency_TRY,
		PaymentGroup:   adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId: "foo-bar",
		CallbackUrl:    "https://www.your-website.com/callback",
		Items: []adapter.PaymentItem{
			{
				Name:  "Item 1",
				Price: 0.6,
			},
			{
				Name:  "Item 2",
				Price: 0.4,
			},
		},
		AdditionalParams: additionalParams,
	}
	res, err := paymentClient.Payment.InitApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitChippinApmPayment(t *testing.T) {
	request := adapter.InitApmPaymentRequest{
		ApmType:         adapter.ApmType_CHIPPIN,
		ApmUserIdentity: "1000000", // Chippin Numarası
		Price:           1,
		PaidPrice:       1,
		Currency:        adapter.Currency_TRY,
		PaymentGroup:    adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId:  "foo-bar",
		CallbackUrl:     "https://www.your-website.com/callback",
		Items: []adapter.PaymentItem{
			{
				Name:  "Item 1",
				Price: 0.6,
			},
			{
				Name:  "Item 2",
				Price: 0.4,
			},
		},
	}
	res, err := paymentClient.Payment.InitApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitBizumApmPayment(t *testing.T) {
	request := adapter.InitApmPaymentRequest{
		ApmType:        adapter.ApmType_BIZUM,
		Price:          1,
		PaidPrice:      1,
		Currency:       adapter.Currency_EUR,
		PaymentGroup:   adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId: "foo-bar",
		Items: []adapter.PaymentItem{
			{
				Name:  "Item 1",
				Price: 0.6,
			},
			{
				Name:  "Item 2",
				Price: 0.4,
			},
		},
		AdditionalParams: map[string]string{
			"buyerPhoneNumber": "34700000000",
		},
	}
	res, err := paymentClient.Payment.InitApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitMbwayApmPayment(t *testing.T) {
	request := adapter.InitApmPaymentRequest{
		ApmType:        adapter.ApmType_PAYLANDS_MB_WAY,
		Price:          1,
		PaidPrice:      1,
		Currency:       adapter.Currency_EUR,
		PaymentGroup:   adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId: "foo-bar",
		Items: []adapter.PaymentItem{
			{
				Name:  "Item 1",
				Price: 0.6,
			},
			{
				Name:  "Item 2",
				Price: 0.4,
			},
		},
		AdditionalParams: map[string]string{
			"buyerPhoneNumber": "34700000000",
		},
	}
	res, err := paymentClient.Payment.InitApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitCecabankBizumApmPayment(t *testing.T) {
	request := adapter.InitApmPaymentRequest{
		ApmType:        adapter.ApmType_CECABANK_BIZUM,
		Price:          1,
		PaidPrice:      1,
		Currency:       adapter.Currency_EUR,
		PaymentGroup:   adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId: "foo-bar",
		Items: []adapter.PaymentItem{
			{
				Name:  "Item 1",
				Price: 0.6,
			},
			{
				Name:  "Item 2",
				Price: 0.4,
			},
		},
		AdditionalParams: map[string]string{
			"buyerPhoneNumber": "34700000000",
		},
	}
	res, err := paymentClient.Payment.InitApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitPaylandsBizumApmPayment(t *testing.T) {
	request := adapter.InitApmPaymentRequest{
		ApmType:        adapter.ApmType_PAYLANDS_BIZUM,
		Price:          1,
		PaidPrice:      1,
		Currency:       adapter.Currency_EUR,
		PaymentGroup:   adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId: "foo-bar",
		Items: []adapter.PaymentItem{
			{
				Name:  "Item 1",
				Price: 0.6,
			},
			{
				Name:  "Item 2",
				Price: 0.4,
			},
		},
		AdditionalParams: map[string]string{
			"buyerPhoneNumber": "34700000000",
		},
	}
	res, err := paymentClient.Payment.InitApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitIsbankIdealApmPayment(t *testing.T) {
	request := adapter.InitApmPaymentRequest{
		ApmType:        adapter.ApmType_ISBANK_IDEAL,
		Price:          1,
		PaidPrice:      1,
		Currency:       adapter.Currency_EUR,
		PaymentGroup:   adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId: "foo-bar",
		CallbackUrl:    "https://www.your-website.com/craftgate-apm-callback",
		Items: []adapter.PaymentItem{
			{
				Name:  "Item 1",
				Price: 0.6,
			},
			{
				Name:  "Item 2",
				Price: 0.4,
			},
		},
	}
	res, err := paymentClient.Payment.InitApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitPaycellDCBApmPayment(t *testing.T) {
	request := adapter.InitApmPaymentRequest{
		ApmType:        adapter.ApmType_PAYCELL_DCB,
		Price:          1,
		PaidPrice:      1,
		Currency:       adapter.Currency_TRY,
		PaymentGroup:   adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId: "foo-bar",
		CallbackUrl:    "callbackurl",
		Items: []adapter.PaymentItem{
			{
				Name:  "Item 1",
				Price: 0.6,
			},
			{
				Name:  "Item 2",
				Price: 0.4,
			},
		},
		AdditionalParams: map[string]string{
			"paycellGsmNumber": "5305289290",
		},
	}
	res, err := paymentClient.Payment.InitApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitPaymobApmPayment(t *testing.T) {
	request := adapter.InitApmPaymentRequest{
		ApmType:        adapter.ApmType_PAYMOB,
		Price:          1,
		PaidPrice:      1,
		Currency:       adapter.Currency_EGP,
		PaymentGroup:   adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId: "foo-bar",
		CallbackUrl:    "https://www.your-website.com/callback",
		Items: []adapter.PaymentItem{
			{
				Name:  "Item 1",
				Price: 0.6,
			},
			{
				Name:  "Item 2",
				Price: 0.4,
			},
		},
		AdditionalParams: map[string]string{
			"integrationId": "11223344",
		},
	}
	res, err := paymentClient.Payment.InitApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_CompleteApmPayment(t *testing.T) {
	request := adapter.CompleteApmPaymentRequest{
		PaymentId:        123,
		AdditionalParams: map[string]string{"otpCode": "123456"},
	}
	res, err := paymentClient.Payment.CompleteApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitYkbWorldPayPosApmPayment(t *testing.T) {
	request := adapter.InitPosApmPaymentRequest{
		Price:           1.25,
		PaidPrice:       1.25,
		Currency:        adapter.Currency_TRY,
		PaymentGroup:    adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId:  "foo-bar",
		PaymentProvider: adapter.PosApmPaymentProvider_YKB_WORLD_PAY,
		CallbackUrl:     "https://www.your-website.com/callback",
		Items: []adapter.PaymentItem{
			{
				Name:       "Item 1",
				Price:      1,
				ExternalId: "1",
			},
			{
				Name:       "Item 2",
				Price:      0.25,
				ExternalId: "2",
			},
		},
		AdditionalParams: map[string]string{
			"sourceCode": "WEB2QR",
		},
	}
	res, err := paymentClient.Payment.InitPosApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitGarantiPayPosApmPayment(t *testing.T) {
	request := adapter.InitPosApmPaymentRequest{
		Price:           1.25,
		PaidPrice:       1.25,
		Currency:        adapter.Currency_TRY,
		PaymentGroup:    adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		ConversationId:  "foo-bar",
		PaymentProvider: adapter.PosApmPaymentProvider_GARANTI_PAY,
		CallbackUrl:     "https://www.your-website.com/callback",
		Items: []adapter.PaymentItem{
			{
				Name:       "Item 1",
				Price:      1,
				ExternalId: "1",
			},
			{
				Name:       "Item 2",
				Price:      0.25,
				ExternalId: "2",
			},
		},
		AdditionalParams: map[string]string{
			"integrationType": "WEB2APP",
		},
	}
	res, err := paymentClient.Payment.InitPosApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_CompletePosApmPayment(t *testing.T) {
	request := adapter.CompletePosApmPaymentRequest{
		PaymentId: 123,
	}
	res, err := paymentClient.Payment.CompletePosApmPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_RetrieveLoyalties(t *testing.T) {
	request := adapter.RetrieveLoyaltiesRequest{
		CardNumber:  "4043080000000003",
		ExpireYear:  "2044",
		ExpireMonth: "07",
		Cvc:         "000",
	}
	res, err := paymentClient.Payment.RetrieveLoyalties(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_RetrieveLoyaltiesWithSecureFields(t *testing.T) {
	request := adapter.RetrieveLoyaltiesRequest{
		SecureFieldsToken: "xxXXxx",
	}
	res, err := paymentClient.Payment.RetrieveLoyalties(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_RetrieveLoyaltiesByInstallment(t *testing.T) {
	request := adapter.RetrieveLoyaltiesRequest{
		CardNumber:  "5482370000000003",
		ExpireYear:  "2044",
		ExpireMonth: "07",
		Cvc:         "000",
		Installment: 2,
		LoyaltyType: adapter.LoyaltyType_ADDITIONAL_INSTALLMENT,
	}
	res, err := paymentClient.Payment.RetrieveLoyalties(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_RefundPaymentTransaction(t *testing.T) {
	request := adapter.RefundPaymentTransactionRequest{
		PaymentTransactionId:  1,
		ConversationId:        "456d1297-908e-4bd6-a13b-4be31a6e47d5",
		RefundPrice:           20,
		RefundDestinationType: adapter.RefundDestinationType_PROVIDER,
	}

	res, err := paymentClient.Payment.RefundPaymentTransaction(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_RefundPaymentTransactionMarkAsRefunded(t *testing.T) {
	ConversationId := "456d1297-908e-4bd6-a13b-4be31a6e47d5"

	request := adapter.RefundPaymentTransactionMarkAsRefundedRequest{
		PaymentTransactionId: 1, // change it with a valid PaymentTransactionId
		ConversationId:       &ConversationId,
		RefundPrice:          20,
	}

	res, err := paymentClient.Payment.RefundPaymentTransactionMarkAsRefunded(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_RetrievePaymentTransactionRefund(t *testing.T) {
	res, err := paymentClient.Payment.RetrievePaymentTransactionRefund(context.Background(), 123)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_RefundPayment(t *testing.T) {
	request := adapter.RefundPaymentRequest{
		PaymentId:             1,
		RefundDestinationType: adapter.RefundDestinationType_PROVIDER,
	}
	res, err := paymentClient.Payment.RefundPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_RefundPaymentMarkAsRefunded(t *testing.T) {
	request := adapter.RefundPaymentRequest{
		PaymentId:      1, // change it with a valid paymentId
		ConversationId: "456d1297-908e-4bd6-a13b-4be31a6e47d5",
	}
	res, err := paymentClient.Payment.RefundPaymentMarkAsRefunded(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_RefundWaitingPayment(t *testing.T) {
	request := adapter.RefundWaitingPaymentRequest{
		PaymentId: 1,
	}
	res, err := paymentClient.Payment.RefundWaitingPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_RetrievePaymentRefund(t *testing.T) {
	res, err := paymentClient.Payment.RetrievePaymentRefund(context.Background(), 123)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_StoreCard(t *testing.T) {
	request := adapter.StoreCardRequest{
		CardHolderName: "Haluk Demir",
		CardNumber:     "5258640000000001",
		ExpireYear:     "2044",
		ExpireMonth:    "07",
		CardAlias:      "My Card",
	}
	res, err := paymentClient.Payment.StoreCard(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_StoreCard_With_SecureFields(t *testing.T) {
	request := adapter.StoreCardRequest{
		SecureFieldsToken: "xxXXxx",
	}
	res, err := paymentClient.Payment.StoreCard(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)
	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_UpdateStoredCard(t *testing.T) {
	request := adapter.UpdateStoredCardRequest{
		CardUserKey: "6bcbac4b-6460-418d-b060-2d9896c08156",
		CardToken:   "aa57f470-7423-449e-87b7-afb1fba151fb",
		ExpireYear:  "2050",
		ExpireMonth: "12",
	}
	res, err := paymentClient.Payment.UpdateStoredCard(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_CloneStoredCard(t *testing.T) {
	request := adapter.CloneStoredCardRequest{
		SourceCardUserKey: "6bcbac4b-6460-418d-b060-2d9896c08156",
		SourceCardToken:   "aa57f470-7423-449e-87b7-afb1fba151fb",
		TargetMerchantId:  1,
	}
	res, err := paymentClient.Payment.CloneStoredCard(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_DeleteStoredCard(t *testing.T) {
	request := adapter.DeleteStoredCardRequest{
		CardUserKey: "d94018bb-baa9-4418-84f8-760942f669af",
		CardToken:   "76efcbfd-6bef-4b85-bc85-f0beb0baf664",
	}
	err := paymentClient.Payment.DeleteStoredCard(context.Background(), request)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_VerifyCardWith3DS(t *testing.T) {
	request := adapter.VerifyCardRequest{
		Card: &adapter.VerifyCard{
			CardHolderName: "Haluk Demir",
			CardNumber:     "5258640000000001",
			ExpireYear:     "2044",
			ExpireMonth:    "07",
			Cvc:            "000",
			CardAlias:      "My YKB Card",
		},
		PaymentAuthenticationType: adapter.CardVerificationAuthType_THREE_DS,
		CallbackUrl:               "https://www.your-website.com/craftgate-3DSecure-card-verify-callback",
		ConversationId:            "456d1297-908e-4bd6-a13b-4be31a6e47d5",
		VerificationPrice:         10,
		Currency:                  adapter.Currency_TRY,
		ClientIp:                  "127.0.0.1",
	}
	res, err := paymentClient.Payment.VerifyCard(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	require.NotNil(t, res)
	require.NotNil(t, res.HtmlContent)
	require.NotNil(t, res.CardVerifyStatus)
	require.Equal(t, adapter.CardVerifyStatus_THREE_DS_PENDING, *res.CardVerifyStatus)
	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_SearchStoredCards(t *testing.T) {
	request := adapter.SearchStoredCardsRequest{
		CardAlias:       "My YKB Card",
		CardBankName:    "YAPI VE KREDI BANKASI A.S.",
		CardBrand:       "World",
		CardType:        adapter.CardType_CREDIT_CARD,
		CardAssociation: adapter.CardAssociation_MASTER_CARD,
	}

	res, err := paymentClient.Payment.SearchStoredCards(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_Verify3DSCallback(t *testing.T) {
	merchantThreeDsCallbackKey := "merchantThreeDsCallbackKeySndbox"

	params := make(map[string]string)
	params["hash"] = "1d3fa1e51fe7c350185c5a7f8c3ff513a991367b08c16a56f4ab9abeb738a1e1"
	params["paymentId"] = "5"
	params["conversationData"] = "conversation-data"
	params["conversationId"] = "conversation-id"
	params["status"] = "SUCCESS"
	params["completeStatus"] = "WAITING"

	is3DSecureCallbackVerified := paymentClient.Payment.Is3DSecureCallbackVerified(merchantThreeDsCallbackKey, params)

	require.True(t, is3DSecureCallbackVerified)
}

func TestPayment_NotVerify3DSCallback(t *testing.T) {
	merchantThreeDsCallbackKey := "merchantThreeDsCallbackKeySndbox"

	params := make(map[string]string)
	params["hash"] = "39427942bcaasjaduqabzhdancaASasdhbcxjancakjscace82"
	params["paymentId"] = "5"
	params["conversationData"] = "conversation-data"
	params["conversationId"] = "conversation-id"
	params["status"] = "SUCCESS"
	params["completeStatus"] = "WAITING"

	is3DSecureCallbackVerified := paymentClient.Payment.Is3DSecureCallbackVerified(merchantThreeDsCallbackKey, params)

	require.False(t, is3DSecureCallbackVerified)
}

func TestPayment_BnplPaymentOffer(t *testing.T) {
	request := adapter.BnplPaymentOfferRequest{
		ApmType:  adapter.ApmType_MASLAK,
		Price:    10000,
		Currency: adapter.Currency_TRY,
		Items: []adapter.BnplPaymentCartItem{
			{
				Id:        "200",
				Name:      "Test Elektronik 2",
				BrandName: "iphone",
				Type:      adapter.BnplCartItemType_MOBILE_PHONE_PRICE_BELOW_REGULATION_LIMIT,
				UnitPrice: 3000,
				Quantity:  2,
			},
			{
				Id:        "100",
				Name:      "Test Elektronik 1",
				BrandName: "Samsung",
				Type:      adapter.BnplCartItemType_OTHER,
				UnitPrice: 4000,
				Quantity:  1,
			},
		},
	}
	res, err := paymentClient.Payment.RetrieveBnplOffers(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitBnplPayment(t *testing.T) {
	request := adapter.InitBnplPaymentRequest{
		ApmType:        adapter.ApmType_MASLAK,
		Price:          10000,
		PaidPrice:      10000,
		PaymentType:    adapter.PaymentType_APM,
		Currency:       adapter.Currency_TRY,
		ApmOrderId:     "order_id",
		PaymentGroup:   adapter.PaymentGroup_PRODUCT,
		ConversationId: "29393-mXld92ko3",
		ExternalId:     "external_id-345",
		CallbackUrl:    "callback",
		BankCode:       "103",
		Items: []adapter.PaymentItem{
			{
				Name:       "Item 1",
				Price:      6000,
				ExternalId: "38983903",
			},
			{
				Name:       "Item 2",
				Price:      4000,
				ExternalId: "92983294",
			},
		},
		CartItems: []adapter.BnplPaymentCartItem{
			{
				Id:        "200",
				Name:      "Test Elektronik 2",
				BrandName: "iphone",
				Type:      adapter.BnplCartItemType_OTHER,
				UnitPrice: 3000,
				Quantity:  2,
			},
			{
				Id:        "100",
				Name:      "Test Elektronik 1",
				BrandName: "Samsung",
				Type:      adapter.BnplCartItemType_MOBILE_PHONE_PRICE_ABOVE_REGULATION_LIMIT,
				UnitPrice: 4000,
				Quantity:  1,
			},
		},
	}
	res, err := paymentClient.Payment.InitBnplPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitTomFinanceBnplPayment(t *testing.T) {
	request := adapter.InitBnplPaymentRequest{
		ApmType:        adapter.ApmType_TOM_FINANCE,
		Price:          100,
		PaidPrice:      100,
		PaymentType:    adapter.PaymentType_APM,
		Currency:       adapter.Currency_TRY,
		ApmOrderId:     "myUniqueApmOrderId",
		PaymentGroup:   adapter.PaymentGroup_PRODUCT,
		ConversationId: "conversationId",
		ExternalId:     "externalId",
		CallbackUrl:    "https://www.your-website.com/callback",
		Items: []adapter.PaymentItem{
			{
				Name:       "Item 1",
				Price:      100,
				ExternalId: "externalId",
			},
		},
		AdditionalParams: map[string]string{
			"buyerName":        "John Doe",
			"buyerPhoneNumber": "5554443322",
		},
		CartItems: []adapter.BnplPaymentCartItem{
			{
				Id:        "26020874",
				Name:      "Test Item 1",
				BrandName: "26010303",
				Type:      adapter.BnplCartItemType_OTHER,
				UnitPrice: 100,
				Quantity:  1,
			},
		},
	}
	res, err := paymentClient.Payment.InitBnplPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitCompayBnplPayment(t *testing.T) {
	request := adapter.InitBnplPaymentRequest{
		ApmType:        adapter.ApmType_COMPAY_BNPL,
		Price:          100,
		PaidPrice:      100,
		PaymentType:    adapter.PaymentType_APM,
		Currency:       adapter.Currency_TRY,
		ApmOrderId:     "myUniqueApmOrderId",
		PaymentGroup:   adapter.PaymentGroup_PRODUCT,
		ConversationId: "conversationId",
		ExternalId:     "externalId",
		CallbackUrl:    "https://www.your-website.com/callback",
		Items: []adapter.PaymentItem{
			{
				Name:       "Item 1",
				Price:      100,
				ExternalId: "externalId",
			},
		},
		AdditionalParams: map[string]string{
			"buyerName":        "John Doe",
			"buyerPhoneNumber": "5551112233",
		},
		CartItems: []adapter.BnplPaymentCartItem{
			{
				Id:        "26020874",
				Name:      "Test Item 1",
				BrandName: "26010303",
				Type:      adapter.BnplCartItemType_OTHER,
				UnitPrice: 100,
				Quantity:  1,
			},
		},
	}
	res, err := paymentClient.Payment.InitBnplPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Fatalf("Error %s", err)
	}
	if res.PaymentStatus != adapter.PaymentStatus_WAITING {
		t.Errorf("expected paymentStatus WAITING, got %s", res.PaymentStatus)
	}
	if res.AdditionalAction != adapter.ApmAdditionalAction_SHOW_HTML_CONTENT {
		t.Errorf("expected additionalAction SHOW_HTML_CONTENT, got %s", res.AdditionalAction)
	}
}

func TestPayment_InitPayguruBnplPayment(t *testing.T) {
	request := adapter.InitBnplPaymentRequest{
		ApmType:        adapter.ApmType_PAYGURU,
		Price:          100,
		PaidPrice:      100,
		PaymentType:    adapter.PaymentType_APM,
		Currency:       adapter.Currency_TRY,
		ApmOrderId:     "myUniqueApmOrderId",
		PaymentGroup:   adapter.PaymentGroup_PRODUCT,
		ConversationId: "conversationId",
		ExternalId:     "externalId",
		CallbackUrl:    "https://www.your-website.com/callback",
		Items: []adapter.PaymentItem{
			{
				Name:       "Item 1",
				Price:      100,
				ExternalId: "externalId",
			},
		},
		AdditionalParams: map[string]string{
			"buyerName":        "John Doe",
			"buyerPhoneNumber": "5551112233",
		},
		CartItems: []adapter.BnplPaymentCartItem{
			{
				Id:        "26020874",
				Name:      "Test Item 1",
				BrandName: "26010303",
				Type:      adapter.BnplCartItemType_OTHER,
				UnitPrice: 100,
				Quantity:  1,
			},
		},
	}
	res, err := paymentClient.Payment.InitBnplPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Fatalf("Error %s", err)
	}
	if res.PaymentStatus != adapter.PaymentStatus_WAITING {
		t.Errorf("expected paymentStatus WAITING, got %s", res.PaymentStatus)
	}
	if res.RedirectUrl == "" {
		t.Errorf("expected redirectUrl to be set")
	}
	if res.AdditionalAction != adapter.ApmAdditionalAction_REDIRECT_TO_URL {
		t.Errorf("expected additionalAction REDIRECT_TO_URL, got %s", res.AdditionalAction)
	}
}

func TestPayment_BnplLimitInquiryInit(t *testing.T) {
	request := adapter.BnplLimitInquiryRequest{
		ApmType: adapter.ApmType_ZIP,
		AdditionalParams: map[string]string{
			"buyerPhoneNumber":    "5554443322",
			"buyerIdentityNumber": "11111111110",
			"buyerBirthdate":      "2000-01-01",
		},
	}
	res, err := paymentClient.Payment.BnplLimitInquiryInit(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_BnplLimitInquiry(t *testing.T) {
	request := adapter.BnplLimitInquiryRequest{
		ApmType: adapter.ApmType_ZIP,
		AdditionalParams: map[string]string{
			"buyerPhoneNumber": "5554443322",
			"otpCode":          "123456",
		},
	}
	res, err := paymentClient.Payment.BnplLimitInquiry(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_ApproveBnplPayment(t *testing.T) {
	res, err := paymentClient.Payment.ApproveBnplPayment(context.Background(), adapter.ApproveBnplPaymentRequest{PaymentId: 1})
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_VerifyBnplPayment(t *testing.T) {
	res, err := paymentClient.Payment.VerifyBnplPayment(context.Background(), adapter.VerifyBnplPaymentRequest{PaymentId: 1})
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_InitMultiPayment(t *testing.T) {
	request := adapter.InitMultiPaymentRequest{
		Price:          100,
		CallbackUrl:    "https://www.your-website.com/callback",
		Currency:       adapter.Currency_TRY,
		ConversationId: "foo-bar",
		ExternalId:     "115",
		PaymentGroup:   adapter.PaymentGroup_LISTING_OR_SUBSCRIPTION,
		Items: []adapter.PaymentItem{
			{
				Name:       "Item 1",
				Price:      50,
				ExternalId: "1",
			},
			{
				Name:       "Item 2",
				Price:      50,
				ExternalId: "2",
			},
		},
	}

	res, err := paymentClient.Payment.InitMultiPayment(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func TestPayment_RetrieveMultiPayment(t *testing.T) {
	res, err := paymentClient.Payment.RetrieveMultiPayment(context.Background(), "6d7e66b5-9b1c-4c1d-879a-2557b651096e")
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func Test_RetrieveProviderCards(t *testing.T) {
	request := adapter.RetrieveProviderCardRequest{
		ProviderCardToken:  "45f12c74-3000-465c-96dc-876850e7dd7a",
		ProviderCardUserId: "0309ac2d-c5a5-4b4f-a91f-5c444ba07b24",
		ExternalId:         "1001",
		CardProvider:       string(adapter.CardProvider_MEX),
	}
	res, err := paymentClient.Payment.RetrieveProviderCards(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}

func Test_RetrieveCardFromIvr(t *testing.T) {
	request := adapter.RetrieveCardFromIvrRequest{
		CallToken:   "45f12c74-3000-465c-96dc-876850e7dd7a",
		CardUserKey: "0309ac2d-c5a5-4b4f-a91f-5c444ba07b24",
	}
	res, err := paymentClient.Payment.RetrieveCardFromIvr(context.Background(), request)
	_, _ = spew.Printf("%#v\n", res)

	if err != nil {
		t.Errorf("Error %s", err)
	}
}
