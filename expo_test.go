package expo

import (
	"encoding/json"
	"testing"
)

func TestIsExpoPushToken(t *testing.T) {
	tests := []struct {
		token string
		want  bool
	}{
		{"ExponentPushToken[xxxxxxxxxxxxxxxxxxxxxx]", true},
		{"ExpoPushToken[xxxxxxxxxxxxxxxxxxxxxx]", true},
		{"F5741A13-BCDA-434B-A8FB-C5D4BE6B1A04", true},
		{"f5741a13-bcda-434b-a8fb-c5d4be6b1a04", true},
		{"", false},
		{"ExponentPushToken", false},
		{"ExpoPushToken[]", false},
		{"not-a-token", false},
		{"ExponentPushToken[", false},
		{"bear", false},
	}
	for _, tt := range tests {
		t.Run(tt.token, func(t *testing.T) {
			if got := IsExpoPushToken(tt.token); got != tt.want {
				t.Errorf("IsExpoPushToken(%q) = %v, want %v", tt.token, got, tt.want)
			}
		})
	}
}

func TestPushMessage_MarshalJSON_SingleTo(t *testing.T) {
	msg := PushMessage{
		To:   []string{"ExponentPushToken[abc]"},
		Body: "hello",
	}
	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	var to string
	if err := json.Unmarshal(raw["to"], &to); err != nil {
		t.Fatalf("expected 'to' to be a string, got %s", raw["to"])
	}
	if to != "ExponentPushToken[abc]" {
		t.Errorf("to = %q, want ExponentPushToken[abc]", to)
	}
}

func TestPushMessage_MarshalJSON_MultipleTo(t *testing.T) {
	msg := PushMessage{
		To:   []string{"token1", "token2"},
		Body: "hello",
	}
	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	var to []string
	if err := json.Unmarshal(raw["to"], &to); err != nil {
		t.Fatalf("expected 'to' to be an array, got %s", raw["to"])
	}
	if len(to) != 2 {
		t.Errorf("len(to) = %d, want 2", len(to))
	}
}

func TestPushMessage_MarshalJSON_OptionalFields(t *testing.T) {
	ttl := 0
	badge := 5
	msg := PushMessage{
		To:    []string{"token"},
		TTL:   &ttl,
		Badge: &badge,
	}
	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	if _, ok := raw["ttl"]; !ok {
		t.Error("expected ttl to be present (zero value is valid)")
	}
	if _, ok := raw["badge"]; !ok {
		t.Error("expected badge to be present")
	}
}

func TestSound_MarshalJSON_String(t *testing.T) {
	s := SoundDefault()
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `"default"` {
		t.Errorf("got %s, want %q", data, "default")
	}
}

func TestPushMessage_MarshalJSON_EmptyTo(t *testing.T) {
	msg := PushMessage{Body: "hello"}
	_, err := json.Marshal(msg)
	if err == nil {
		t.Fatal("expected error for empty To")
	}
}

func TestPushMessage_MarshalJSON_DataAny(t *testing.T) {
	msg := PushMessage{
		To: []string{"token"},
		Data: map[string]any{
			"count":  42,
			"nested": map[string]any{"key": "value"},
			"flag":   true,
		},
	}
	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	var d map[string]any
	if err := json.Unmarshal(raw["data"], &d); err != nil {
		t.Fatal(err)
	}
	if d["count"] != float64(42) {
		t.Errorf("count = %v, want 42", d["count"])
	}
	if d["flag"] != true {
		t.Errorf("flag = %v, want true", d["flag"])
	}
}

func TestSound_MarshalJSON_Config(t *testing.T) {
	vol := 0.8
	s := Sound{Config: &SoundConfig{Critical: true, Name: "alert", Volume: &vol}}
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var cfg SoundConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatal(err)
	}
	if !cfg.Critical || cfg.Name != "alert" || cfg.Volume == nil || *cfg.Volume != 0.8 {
		t.Errorf("unexpected config: %+v", cfg)
	}
}

func TestSound_MarshalJSON_VolumeZero(t *testing.T) {
	vol := 0.0
	s := Sound{Config: &SoundConfig{Critical: true, Volume: &vol}}
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	// volume=0.0 should be present, not omitted
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	if _, ok := raw["volume"]; !ok {
		t.Error("expected volume to be present (0.0 is a valid volume)")
	}
}

func TestSound_UnmarshalJSON_String(t *testing.T) {
	var s Sound
	if err := json.Unmarshal([]byte(`"default"`), &s); err != nil {
		t.Fatal(err)
	}
	if s.Name != "default" || s.Config != nil {
		t.Errorf("unexpected sound: %+v", s)
	}
}

func TestSound_UnmarshalJSON_Object(t *testing.T) {
	var s Sound
	if err := json.Unmarshal([]byte(`{"critical":true,"name":"beep","volume":1.0}`), &s); err != nil {
		t.Fatal(err)
	}
	if s.Config == nil || !s.Config.Critical || s.Config.Name != "beep" || s.Config.Volume == nil || *s.Config.Volume != 1.0 {
		t.Errorf("unexpected sound: %+v", s)
	}
}

func TestPushTicket_Ok(t *testing.T) {
	ok := PushTicket{Status: "ok", ID: "abc"}
	if !ok.Ok() {
		t.Error("expected Ok() to return true")
	}
	fail := PushTicket{Status: "error", Message: "bad"}
	if fail.Ok() {
		t.Error("expected Ok() to return false")
	}
}

func TestPushReceipt_Ok(t *testing.T) {
	ok := PushReceipt{Status: "ok"}
	if !ok.Ok() {
		t.Error("expected Ok() to return true")
	}
	fail := PushReceipt{Status: "error", Message: "bad"}
	if fail.Ok() {
		t.Error("expected Ok() to return false")
	}
}
