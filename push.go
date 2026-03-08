package expo

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	maxRetries      = 2
	maxResponseSize = 10 << 20 // 10 MB
	userAgent       = "expo-server-sdk-go/0.1.0"
)

// SendPushNotifications sends a batch of push notifications and returns a
// ticket for each recipient. The number of returned tickets matches the total
// number of recipients across all messages.
func (c *Client) SendPushNotifications(ctx context.Context, messages []PushMessage) ([]PushTicket, error) {
	var result []PushTicket
	if err := c.doRequest(ctx, c.baseURL+sendPath, messages, &result); err != nil {
		return nil, err
	}

	expected := 0
	for _, m := range messages {
		expected += len(m.To)
	}
	if len(result) != expected {
		return nil, fmt.Errorf("expected %d tickets but got %d", expected, len(result))
	}
	return result, nil
}

// GetPushNotificationReceipts retrieves delivery receipts for the given
// receipt IDs (obtained from push tickets).
func (c *Client) GetPushNotificationReceipts(ctx context.Context, receiptIDs []string) (map[string]PushReceipt, error) {
	body := struct {
		IDs []string `json:"ids"`
	}{IDs: receiptIDs}

	var result map[string]PushReceipt
	if err := c.doRequest(ctx, c.baseURL+receiptsPath, body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// doRequest marshals the payload, optionally gzips it, sends it with retries
// on 429, and decodes the response into dest.
func (c *Client) doRequest(ctx context.Context, url string, payload any, dest any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}

	var reqBody []byte
	compressed := false
	if len(body) > gzipThreshold {
		var buf bytes.Buffer
		buf.Grow(len(body))
		gz := gzip.NewWriter(&buf)
		if _, err := gz.Write(body); err != nil {
			return fmt.Errorf("gzip write: %w", err)
		}
		if err := gz.Close(); err != nil {
			return fmt.Errorf("gzip close: %w", err)
		}
		reqBody = buf.Bytes()
		compressed = true
	} else {
		reqBody = body
	}

	// Acquire semaphore.
	select {
	case c.sem <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-c.sem }()

	for attempt := range maxRetries + 1 {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(reqBody))
		if err != nil {
			return fmt.Errorf("create request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", userAgent)
		if compressed {
			req.Header.Set("Content-Encoding", "gzip")
		}
		if c.accessToken != "" {
			req.Header.Set("Authorization", "Bearer "+c.accessToken)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("http request: %w", err)
		}

		respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseSize))
		resp.Body.Close()
		if err != nil {
			return fmt.Errorf("read response: %w", err)
		}

		if resp.StatusCode == http.StatusTooManyRequests && attempt < maxRetries {
			delay := c.retryMinTimeout * (1 << attempt)
			if err := sleep(ctx, delay); err != nil {
				return err
			}
			continue
		}

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return parseAPIError(resp.StatusCode, respBody)
		}

		return unmarshalResponse(respBody, dest)
	}

	// unreachable, but the compiler needs it
	return nil
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func parseAPIError(statusCode int, body []byte) error {
	var errResp struct {
		Errors []APIErrorDetail `json:"errors"`
	}
	if json.Unmarshal(body, &errResp) == nil && len(errResp.Errors) > 0 {
		return &APIError{StatusCode: statusCode, Errors: errResp.Errors}
	}
	return &APIError{StatusCode: statusCode, Message: string(body)}
}

// unmarshalResponse unwraps the {"data": ...} envelope and decodes into dest.
func unmarshalResponse(body []byte, dest any) error {
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return fmt.Errorf("unmarshal response: %w", err)
	}
	if len(envelope.Data) == 0 {
		return fmt.Errorf("response missing data field")
	}
	if err := json.Unmarshal(envelope.Data, dest); err != nil {
		return fmt.Errorf("unmarshal response data: %w", err)
	}
	return nil
}
