package infrai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type CaptchaClient struct {
	BaseURL        string
	APIKey         string
	WidgetRecordID string
	HTTP           *http.Client
}

type envelope struct {
	OK       bool            `json:"ok"`
	Data     json.RawMessage `json:"data"`
	Error    *apiError       `json:"error"`
	Metadata json.RawMessage `json:"metadata"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type verifyRequest struct {
	WidgetRecordID string  `json:"widget_record_id"`
	Token          string  `json:"token"`
	IP             string  `json:"ip"`
	Action         string  `json:"action"`
	ScoreThreshold float64 `json:"score_threshold"`
}

func NewCaptchaClient() (*CaptchaClient, error) {
	key := os.Getenv("INFRAI_API_KEY")
	if key == "" {
		return nil, fmt.Errorf("INFRAI_API_KEY is required")
	}
	widgetRecordID := os.Getenv("INFRAI_CAPTCHA_WIDGET_RECORD_ID")
	if widgetRecordID == "" {
		return nil, fmt.Errorf("INFRAI_CAPTCHA_WIDGET_RECORD_ID is required")
	}
	return &CaptchaClient{BaseURL: "https://api.infrai.cc/v1", APIKey: key, WidgetRecordID: widgetRecordID, HTTP: http.DefaultClient}, nil
}

func (c *CaptchaClient) Verify(token, ip string) error {
	body, err := json.Marshal(verifyRequest{WidgetRecordID: c.WidgetRecordID, Token: token, IP: ip, Action: "game_signup", ScoreThreshold: 0.5})
	if err != nil {
		return err
	}
	for attempt := 0; attempt < 3; attempt++ {
		err = c.verifyOnce(body)
		if err == nil {
			return nil
		}
		var retry *retryError
		if !errors.As(err, &retry) || attempt == 2 {
			return err
		}
		delay := retry.after
		if delay == 0 {
			delay = time.Duration(1<<attempt) * 100 * time.Millisecond
		}
		time.Sleep(delay)
	}
	return err
}

func (c *CaptchaClient) verifyOnce(body []byte) error {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, strings.TrimRight(c.BaseURL, "/")+"/captcha/verify", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	var env envelope
	if err := json.NewDecoder(res.Body).Decode(&env); err != nil {
		return err
	}
	if !env.OK {
		if res.StatusCode == http.StatusTooManyRequests {
			return &retryError{after: retryAfter(res.Header.Get("Retry-After"))}
		}
		if env.Error != nil {
			return fmt.Errorf("%s: %s", env.Error.Code, env.Error.Message)
		}
		return fmt.Errorf("captcha verification rejected with status %d", res.StatusCode)
	}
	if res.StatusCode >= 500 {
		return fmt.Errorf("captcha service status %d", res.StatusCode)
	}
	return nil
}

type retryError struct{ after time.Duration }

func (e *retryError) Error() string { return "captcha service requested a retry" }

func retryAfter(value string) time.Duration {
	seconds, err := strconv.Atoi(value)
	if err == nil && seconds > 0 {
		return time.Duration(seconds) * time.Second
	}
	return 0
}
