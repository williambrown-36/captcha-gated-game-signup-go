package infrai

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestVerifyRequestContract(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/captcha/verify" {
			t.Errorf("unexpected endpoint: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if body["widget_record_id"] != "widget-test" || body["token"] != "token-test" {
			t.Errorf("missing required values: %v", body)
		}
		allowed := map[string]bool{"widget_record_id": true, "token": true, "vendor": true, "ip": true, "remoteip": true, "action": true, "expected_hostname": true, "score_threshold": true, "mode": true, "sitekey_label": true}
		for field := range body {
			if !allowed[field] {
				t.Errorf("unsupported field: %s", field)
			}
		}
		if vendor, exists := body["vendor"]; exists && vendor != "hcaptcha" && vendor != "tencent_captcha" {
			t.Errorf("unsupported vendor: %v", vendor)
		}
		_, _ = w.Write([]byte(`{"ok":true,"data":{}}`))
	}))
	defer server.Close()
	client := CaptchaClient{BaseURL: server.URL + "/v1", APIKey: "test", WidgetRecordID: "widget-test", HTTP: server.Client()}
	if err := client.Verify("token-test", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
}
