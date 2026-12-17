package tingfeng_test

import (
	"context"
	"encoding/json"
	"errors"
	tf "github.com/toi64464524/tingfeng-go-sdk"
	"net/http"
	"os"
	"strings"
	"testing"
)

func flow(ctx context.Context, client *tf.Client, address, height string) error {
	if _, err := client.Events(ctx); err != nil {
		return err
	}
	page, err := client.Addresses(ctx, 25, "")
	if err != nil {
		return err
	}
	if next, ok := page["next_after_id"].(string); ok && next != "" {
		if _, err := client.Addresses(ctx, 25, next); err != nil {
			return err
		}
	}
	basis := tf.Data{"height": height}
	created, err := client.CreateAddress(ctx, tf.Data{"address": address, "effective_basis": basis, "custom_reference": "客户-42",
		"rule_mode": "custom", "event_codes": []string{"ethereum.usdt.income"},
		"event_options": tf.Data{tf.MinIncomeUSD: "0.10", "transaction_types": []string{tf.TransactionNormal}},
	})
	if err != nil {
		return err
	}
	key := created["monitor"].(tf.Data)["id"].(string)
	detail, err := client.Address(ctx, key)
	if err != nil {
		return err
	}
	paused, err := client.UpdateAddress(ctx, key, tf.Data{
		"rule_version": detail["monitor"].(tf.Data)["rule_version"],
		"rule_mode":    "inherit", "expires_at": "2030-01-01T00:00:00.000Z", "event_options": tf.Data{tf.MinIncomeUSD: "0.25"},
		"own_state": "paused", "effective_basis": basis,
	})
	if err != nil {
		return err
	}
	_, err = client.DeleteAddress(ctx, key, tf.Data{
		"rule_version": paused["monitor"].(tf.Data)["rule_version"], "effective_basis": basis,
	})
	return err
}
func TestContract(t *testing.T) {
	if os.Getenv("TF_TEST_HEADERS") == "" || !strings.HasPrefix(os.Getenv("TF_BASE_URL"), "http://127.0.0.1:") {
		t.Skip("请使用 tests/mock.py")
	}
	client, err := tf.New(os.Getenv("TF_BASE_URL"), os.Getenv("TF_API_KEY_ID"), os.Getenv("TF_API_SECRET"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := client.App(ctx); err != nil {
		t.Fatal(err)
	}
	if err := flow(ctx, client, "0x1111111111111111111111111111111111111111", "12345"); err != nil {
		t.Fatal(err)
	}
	var api *tf.APIError
	if _, err = client.Address(ctx, "missing"); !errors.As(err, &api) || api.Status != 404 {
		t.Fatal(err)
	}
	var m map[string]string
	if err = json.Unmarshal([]byte(os.Getenv("TF_TEST_HEADERS")), &m); err != nil {
		t.Fatal(err)
	}
	headers := http.Header{}
	for k, v := range m {
		headers.Set(k, v)
	}
	body := []byte(os.Getenv("TF_TEST_BODY"))
	batch, err := tf.VerifyWebhook("hook_demo", os.Getenv("TF_WEBHOOK_SECRET"), headers, body)
	if err != nil || batch["request_id"] != "batch1" {
		t.Fatal(err)
	}
	events := batch["notifications"].([]any)
	if events[0].(tf.Data)["event"].(tf.Data)[tf.AmountUSD] != "0.123456789123456789" || events[1].(tf.Data)["event"].(tf.Data)[tf.AmountUSD] != nil {
		t.Fatal("美元金额精度或空值错误")
	}
	if events[0].(tf.Data)["transaction_type"] != tf.TransactionNormal || events[1].(tf.Data)["transaction_type"] != tf.TransactionInternal {
		t.Fatal("逐条交易类型不匹配")
	}
	if _, err = tf.VerifyWebhook("hook_demo", os.Getenv("TF_WEBHOOK_SECRET"), headers, append(body, 32)); err == nil {
		t.Fatal("篡改应失败")
	}
}
