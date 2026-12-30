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

func flow(ctx context.Context, client *tf.Client, address string) error {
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
	createBatch, err := client.BatchCreateAddresses(ctx, []tf.Data{
		{"address": "0x1111111111111111111111111111111111111111"},
		{"address": "0x2222222222222222222222222222222222222222", "min_income_usd": "5", "min_expense_usd": "2.50"},
	})
	if err != nil || createBatch["results"].([]any)[1].(map[string]any)["status"].(json.Number).String() != "201" {
		return errors.New("BatchCreateAddresses 返回异常")
	}
	updateBatch, err := client.BatchUpdateAddresses(ctx, []tf.Data{
		{"id": "monitor_A", "own_state": "paused"},
		{"id": "monitor_B", "own_state": "active", "min_income_usd": "1", "min_expense_usd": "2.50"},
	})
	if err != nil || updateBatch["results"].([]any)[1].(map[string]any)["status"].(json.Number).String() != "200" {
		return errors.New("BatchUpdateAddresses 返回异常")
	}
	deleteBatch, err := client.BatchDeleteAddresses(ctx, []tf.Data{
		{"id": "monitor_A"},
		{"id": "monitor_B"},
	})
	if err != nil || deleteBatch["results"].([]any)[1].(map[string]any)["status"].(json.Number).String() != "404" {
		return errors.New("BatchDeleteAddresses 返回异常")
	}
	queryBatch, err := client.BatchQueryAddresses(ctx, []tf.Data{
		{"id": "monitor_A"},
		{"id": "monitor_B"},
	})
	if err != nil || queryBatch["results"].([]any)[1].(map[string]any)["status"].(json.Number).String() != "200" {
		return errors.New("BatchQueryAddresses 返回异常")
	}
	result, batchErr := client.BatchAddresses(ctx, "query", []tf.Data{{"id": "monitor_A"}, {"id": "monitor_B"}})
	if batchErr != nil || len(result["results"].([]any)) != 2 {
		return errors.New("分项结果丢失")
	}
	if _, err := client.AddAddress(ctx, address); err != nil {
		return err
	}
	if _, err := client.UpdateAddress(ctx, "monitor_X", tf.Data{"expires_at": 1893456000, "min_income_usd": "1", "min_expense_usd": "2.50", "transaction_types": []string{"normal"}}); err != nil {
		return err
	}
	if _, err := client.DeleteAddress(ctx, "monitor_X", nil); err != nil {
		return err
	}
	created, err := client.CreateAddress(ctx, tf.Data{"address": address, "custom_reference": "客户-42",
		"event_codes":   []string{"ethereum.usdt.income"},
		tf.MinIncomeUSD: "0.10", tf.MinExpenseUSD: "2.50", "transaction_types": []string{tf.TransactionNormal},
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
		"rule_mode":    "inherit", "expires_at": "2030-01-01T00:00:00.000Z", tf.MinIncomeUSD: "0.25", tf.MinExpenseUSD: "2.50",
		"own_state": "paused",
	})
	if err != nil {
		return err
	}
	_, err = client.DeleteAddress(ctx, key, tf.Data{
		"rule_version": paused["monitor"].(tf.Data)["rule_version"],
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
	if err := flow(ctx, client, "0x1111111111111111111111111111111111111111"); err != nil {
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
	sender, subject := events[2].(tf.Data), events[3].(tf.Data)
	principal, reward := events[4].(tf.Data), events[5].(tf.Data)
	for i, raw := range events[6:] {
		item := raw.(tf.Data)
		role, action := tf.MatchRoleOwner, tf.ApprovalApprove
		if i >= 2 {
			role = tf.MatchRoleSpender
		}
		if i%2 == 1 {
			action = tf.ApprovalRevoke
		}
		if item["match_role"] != role || item["event"].(tf.Data)["event_data"].(tf.Data)[tf.ApprovalAction] != action {
			t.Fatal("授权角色或动作错误")
		}
	}
	if reward["event_code"] != tf.TronStakingWithdraw ||
		principal["event"].(tf.Data)["event_data"].(tf.Data)[tf.WithdrawType] != tf.WithdrawPrincipal ||
		reward["event"].(tf.Data)["event_data"].(tf.Data)[tf.WithdrawType] != tf.WithdrawReward ||
		reward["event"].(tf.Data)["amount_units"] != "26954855371" {
		t.Fatal("提取类型或金额错误")
	}
	if sender["event_code"] != tf.TronAccountActivate || sender["match_role"] != tf.MatchRoleSender ||
		subject["match_role"] != tf.MatchRoleSubject ||
		sender["event"].(tf.Data)["event_data"].(tf.Data)[tf.ActivationFeeSUN] != "1000000" ||
		subject["event"].(tf.Data)["event_data"].(tf.Data)[tf.ActivationFeeSUN] != nil {
		t.Fatal("激活费用或角色错误")
	}
	if _, err = tf.VerifyWebhook("hook_demo", os.Getenv("TF_WEBHOOK_SECRET"), headers, append(body, 32)); err == nil {
		t.Fatal("篡改应失败")
	}
}
