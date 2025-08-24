package mexc

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const DefaultBaseURL = "https://contract.mexc.com"

type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string) *Client {
	if baseURL == "" { baseURL = DefaultBaseURL }
	return &Client{baseURL: baseURL, http: &http.Client{Timeout: 10 * time.Second}}
}

// sign per MEXC Futures docs: signature = HMAC_SHA256(secret, accessKey + timestamp + paramString)
func sign(secret, accessKey, timestamp, paramString string) string {
	payload := accessKey + timestamp + paramString
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(payload))
	return hex.EncodeToString(h.Sum(nil))
}

func (c *Client) doPrivate(ctx context.Context, method, path, accessKey, secret string, body any, query url.Values) (*http.Response, error) {
	var bodyBytes []byte
	var err error
	if body != nil {
		bodyBytes, err = json.Marshal(body)
		if err != nil { return nil, err }
	}
	paramString := ""
	if method == http.MethodGet {
		if query != nil { paramString = query.Encode() }
	} else {
		if bodyBytes != nil { paramString = string(bodyBytes) }
	}
	ts := strconv.FormatInt(time.Now().UnixMilli(), 10)
	sig := sign(secret, accessKey, ts, paramString)

	u := c.baseURL + path
	if method == http.MethodGet && query != nil {
		if qs := query.Encode(); qs != "" {
			u += "?" + qs
		}
	}

	var reqBody io.Reader
	if method != http.MethodGet {
		reqBody = bytes.NewReader(bodyBytes)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, reqBody)
	if err != nil { return nil, err }
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("ApiKey", accessKey)
	req.Header.Set("Request-Time", ts)
	req.Header.Set("Signature", sig)

	return c.http.Do(req)
}

// --- Public endpoints ---

func (c *Client) GetFairPrice(ctx context.Context, symbol string) (float64, error) {
	u := c.baseURL + "/api/v1/contract/fair_price/" + url.PathEscape(symbol)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	resp, err := c.http.Do(req)
	if err != nil { return 0, err }
	defer resp.Body.Close()
	var out struct {
		Success bool `json:"success"`
		Code int `json:"code"`
		Data struct { FairPrice float64 `json:"fairPrice"` } `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return 0, err }
	if !out.Success { return 0, fmt.Errorf("fair_price failed code=%d", out.Code) }
	return out.Data.FairPrice, nil
}

// --- Private endpoints ---

type Asset struct {
	Currency         string  `json:"currency"`
	PositionMargin   float64 `json:"positionMargin"`
	AvailableBalance float64 `json:"availableBalance"`
	CashBalance      float64 `json:"cashBalance"`
	FrozenBalance    float64 `json:"frozenBalance"`
	Equity           float64 `json:"equity"`
	Unrealized       float64 `json:"unrealized"`
	Bonus            float64 `json:"bonus"`
}

func (c *Client) GetAssets(ctx context.Context, accessKey, secret string) (map[string]Asset, error) {
	resp, err := c.doPrivate(ctx, http.MethodGet, "/api/v1/private/account/assets", accessKey, secret, nil, nil)
	if err != nil { return nil, err }
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("assets http %d: %s", resp.StatusCode, string(b))
	}
	var out struct {
		Success bool `json:"success"`
		Code    int  `json:"code"`
		Data    []Asset `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil { return nil, err }
	if !out.Success { return nil, fmt.Errorf("assets failed code=%d", out.Code) }
	res := map[string]Asset{}
	for _, a := range out.Data { res[a.Currency] = a }
	return res, nil
}

type SubmitOrderRequest struct {
	Symbol   string  `json:"symbol"`
	Price    float64 `json:"price,omitempty"`
	Vol      float64 `json:"vol"`
	Side     int     `json:"side"`
	Type     int     `json:"type"`
	OpenType int     `json:"openType"`
	Leverage int     `json:"leverage,omitempty"`
	// PositionId int `json:"positionId,omitempty"`
}

func (c *Client) SubmitOrder(ctx context.Context, accessKey, secret string, req SubmitOrderRequest) (*struct{ OrderId string `json:"orderId"` }, error) {
	resp, err := c.doPrivate(ctx, http.MethodPost, "/api/v1/private/order/submit", accessKey, secret, req, nil)
	if err != nil { return nil, err }
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("order http %d: %s", resp.StatusCode, string(b))
	}
	var out struct {
		Success bool `json:"success"`
		Code int `json:"code"`
		Data struct { OrderId string `json:"orderId"` } `json:"data"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(b, &out); err != nil { return nil, err }
	if !out.Success { return nil, errors.New(out.Message) }
	return &out.Data, nil
}

// SideFromString maps logical side to MEXC side enum
// Common mapping: 1 open long, 2 close short, 3 open short, 4 close long
func SideFromString(s string) int {
	switch s {
	case "OPEN_LONG": return 1
	case "CLOSE_SHORT": return 2
	case "OPEN_SHORT": return 3
	case "CLOSE_LONG": return 4
	default: return 1
	}
}