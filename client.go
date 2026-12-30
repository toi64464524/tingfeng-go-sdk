// Package tingfeng 提供听风商户 OpenAPI 客户端与 Webhook 验签。
package tingfeng

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	MinIncomeUSD        = "min_income_usd"
	MinExpenseUSD       = "min_expense_usd"
	AmountUSD           = "amount_usd"
	TronAccountActivate = "tron.account.activate"
	MatchRoleSender     = "sender"
	MatchRoleSubject    = "subject"
	ActivationFeeSUN    = "activation_fee_sun"
	TronStakingWithdraw = "tron.staking.withdraw"
	WithdrawType        = "withdraw_type"
	WithdrawPrincipal   = "principal"
	WithdrawReward      = "reward"
	ApprovalAction      = "action"
	ApprovalApprove     = "approve"
	ApprovalRevoke      = "revoke"
	MatchRoleOwner      = "owner"
	MatchRoleSpender    = "spender"
	TransactionNormal   = "normal"
	TransactionInternal = "internal"
)

type Data = map[string]any
type Client struct {
	origin, key, secret string
	http                *http.Client
}
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string { return fmt.Sprintf("HTTP %d %s", e.Status, e.Message) }

var validID = regexp.MustCompile("^[a-zA-Z0-9_-]{1,64}$")
var validNonce = regexp.MustCompile("^[a-f0-9]{32}$")
var validTimestamp = regexp.MustCompile("^[0-9]{1,10}$")

func New(baseURL, key, secret string) (*Client, error) {
	u, err := url.Parse(baseURL)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery || (u.Path != "" && u.Path != "/") || u.RawPath != "" ||
		!(u.Scheme == "https" || u.Scheme == "http" && u.Hostname() == "127.0.0.1") || !validID.MatchString(key) || secret == "" {
		return nil, errors.New("请检查服务地址及密钥")
	}
	return &Client{strings.TrimSuffix(baseURL, "/"), key, secret, &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

func hash(body []byte) string { return fmt.Sprintf("%x", sha256.Sum256(body)) }
func sign(secret, text string) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(text))
	return hex.EncodeToString(m.Sum(nil))
}
func decode(raw []byte) (Data, error) {
	if !json.Valid(raw) {
		return nil, errors.New("JSON 无效")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var data Data
	err := dec.Decode(&data)
	return data, err
}
func (c *Client) request(ctx context.Context, method, path string, data Data) (Data, error) {
	target := "/api/v1/" + path
	var body []byte
	var err error
	if data != nil {
		body, err = json.Marshal(data)
		if err != nil {
			return nil, err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, c.origin+target, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	b := make([]byte, 16)
	if _, err = rand.Read(b); err != nil {
		return nil, err
	}
	nonce, ts := hex.EncodeToString(b), strconv.FormatInt(time.Now().Unix(), 10)
	text := strings.Join([]string{"TINGFENG-API-V1", c.key, ts, nonce, method, target, hash(body)}, "\n")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Tingfeng-Key-Id", c.key)
	req.Header.Set("X-Tingfeng-Timestamp", ts)
	req.Header.Set("X-Tingfeng-Nonce", nonce)
	req.Header.Set("X-Tingfeng-Signature", sign(c.secret, text))
	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	obj, err := decode(raw)
	result, ok := obj["data"].(Data)
	if err != nil || !ok || res.StatusCode < 200 || res.StatusCode >= 300 {
		msg, _ := obj["message"].(string)
		if msg == "" {
			msg = "请求失败或响应格式错误"
		}
		return nil, &APIError{res.StatusCode, msg}
	}
	return result, nil
}
func (c *Client) App(ctx context.Context) (Data, error) { return c.request(ctx, "GET", "app", nil) }
func (c *Client) Events(ctx context.Context) (Data, error) {
	return c.request(ctx, "GET", "events", nil)
}
func (c *Client) Addresses(ctx context.Context, limit int, after string) (Data, error) {
	if limit < 1 || limit > 100 || after != "" && !validID.MatchString(after) {
		return nil, errors.New("分页参数无效")
	}
	p := "addresses?limit=" + strconv.Itoa(limit)
	if after != "" {
		p += "&after_id=" + after
	}
	return c.request(ctx, "GET", p, nil)
}

// BatchCreateAddresses 批量添加监控地址，逐项结果见 results。
func (c *Client) BatchCreateAddresses(ctx context.Context, items []Data) (Data, error) {
	return c.BatchAddresses(ctx, "create", items)
}

// BatchUpdateAddresses 批量修改监控地址，逐项结果见 results。
func (c *Client) BatchUpdateAddresses(ctx context.Context, items []Data) (Data, error) {
	return c.BatchAddresses(ctx, "update", items)
}

// BatchDeleteAddresses 批量删除监控地址，逐项结果见 results。
func (c *Client) BatchDeleteAddresses(ctx context.Context, items []Data) (Data, error) {
	return c.BatchAddresses(ctx, "delete", items)
}

// BatchQueryAddresses 批量查询监控地址，逐项结果见 results。
func (c *Client) BatchQueryAddresses(ctx context.Context, items []Data) (Data, error) {
	return c.BatchAddresses(ctx, "query", items)
}

// BatchAddresses 按输入顺序返回各项结果，调用方需检查每项状态。
func (c *Client) BatchAddresses(ctx context.Context, action string, items []Data) (Data, error) {
	return c.request(ctx, "POST", "addresses/batch", Data{"action": action, "items": items})
}

// AddAddress 使用应用规则，从当前扫描高度开始监控。
func (c *Client) AddAddress(ctx context.Context, address string) (Data, error) {
	return c.CreateAddress(ctx, Data{"address": address})
}
func (c *Client) CreateAddress(ctx context.Context, data Data) (Data, error) {
	return c.request(ctx, "POST", "addresses", data)
}
func (c *Client) monitor(ctx context.Context, method, id string, data Data) (Data, error) {
	if !validID.MatchString(id) {
		return nil, errors.New("编号无效")
	}
	return c.request(ctx, method, "addresses/"+id, data)
}
func (c *Client) Address(ctx context.Context, id string) (Data, error) {
	return c.monitor(ctx, "GET", id, nil)
}
func (c *Client) UpdateAddress(ctx context.Context, id string, data Data) (Data, error) {
	return c.monitor(ctx, "PATCH", id, data)
}
func (c *Client) DeleteAddress(ctx context.Context, id string, data Data) (Data, error) {
	return c.monitor(ctx, "DELETE", id, data)
}

// VerifyWebhook 校验原始字节后返回通知批次。
func VerifyWebhook(key, secret string, h http.Header, body []byte) (Data, error) {
	get := func(n string) string {
		v := h.Values("X-Tingfeng-" + n)
		if len(v) != 1 {
			return ""
		}
		return v[0]
	}
	ts, nonce := get("Timestamp"), get("Nonce")
	t, err := strconv.ParseInt(ts, 10, 64)
	delta := time.Now().Unix() - t
	if !validID.MatchString(key) || secret == "" || get("Key-Id") != key || !validTimestamp.MatchString(ts) || err != nil || delta > 300 || delta < -300 || !validNonce.MatchString(nonce) {
		return nil, errors.New("回调标识或时间无效")
	}
	expected := "v1=" + sign(secret, strings.Join([]string{"v1", ts, nonce, hash(body)}, "\n"))
	if !hmac.Equal([]byte(expected), []byte(get("Signature"))) {
		return nil, errors.New("回调签名无效")
	}
	d, err := decode(body)
	if err != nil {
		return nil, err
	}
	if _, ok := d["notifications"].([]any); !ok || !validID.MatchString(get("Request-Id")) || d["request_id"] != get("Request-Id") {
		return nil, errors.New("回调批次无效")
	}
	return d, nil
}
