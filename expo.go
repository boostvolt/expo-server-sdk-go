// Package expo provides a Go client for the Expo push notification service.
//
// It supports sending push notifications, retrieving delivery receipts,
// chunking large batches, gzip compression, automatic retries on rate limits,
// and concurrent request limiting.
package expo

import (
	"encoding/json"
	"fmt"
	"regexp"
)

const (
	// DefaultBaseURL is the default Expo push notification service base URL.
	DefaultBaseURL = "https://exp.host"

	// PushNotificationChunkLimit is the maximum number of recipients in a single push request.
	PushNotificationChunkLimit = 100

	// PushNotificationReceiptChunkLimit is the maximum number of receipt IDs in a single request.
	PushNotificationReceiptChunkLimit = 300

	sendPath     = "/--/api/v2/push/send"
	receiptsPath = "/--/api/v2/push/getReceipts"

	gzipThreshold = 1024
)

// PushErrorCode represents an error code returned by the Expo push notification service.
type PushErrorCode string

const (
	PushErrorDeveloperError      PushErrorCode = "DeveloperError"
	PushErrorDeviceNotRegistered PushErrorCode = "DeviceNotRegistered"
	PushErrorExpoError           PushErrorCode = "ExpoError"
	PushErrorInvalidCredentials  PushErrorCode = "InvalidCredentials"
	PushErrorMessageRateExceeded PushErrorCode = "MessageRateExceeded"
	PushErrorMessageTooBig       PushErrorCode = "MessageTooBig"
	PushErrorProviderError       PushErrorCode = "ProviderError"
)

// Priority represents the delivery priority of a push notification.
type Priority string

const (
	PriorityDefault Priority = "default"
	PriorityNormal  Priority = "normal"
	PriorityHigh    Priority = "high"
)

// InterruptionLevel controls how a notification is presented on iOS.
type InterruptionLevel string

const (
	InterruptionLevelActive        InterruptionLevel = "active"
	InterruptionLevelCritical      InterruptionLevel = "critical"
	InterruptionLevelPassive       InterruptionLevel = "passive"
	InterruptionLevelTimeSensitive InterruptionLevel = "time-sensitive"
)

// PushMessage represents a push notification to send via the Expo push service.
//
// To is a list of Expo push tokens. When marshaled to JSON, a single-element
// slice is encoded as a plain string to match the Expo API format.
type PushMessage struct {
	To                []string          `json:"-"`
	Data              map[string]any    `json:"data,omitempty"`
	Title             string            `json:"title,omitempty"`
	Subtitle          string            `json:"subtitle,omitempty"`
	Body              string            `json:"body,omitempty"`
	Sound             *Sound            `json:"sound,omitempty"`
	TTL               *int              `json:"ttl,omitempty"`
	Expiration        *int              `json:"expiration,omitempty"`
	Badge             *int              `json:"badge,omitempty"`
	Priority          Priority          `json:"priority,omitempty"`
	InterruptionLevel InterruptionLevel `json:"interruptionLevel,omitempty"`
	ChannelID         string            `json:"channelId,omitempty"`
	Icon              string            `json:"icon,omitempty"`
	CategoryID        string            `json:"categoryId,omitempty"`
	RichContent       *RichContent      `json:"richContent,omitempty"`
	MutableContent    bool              `json:"mutableContent,omitempty"`
	ContentAvailable  bool              `json:"_contentAvailable,omitempty"`
}

// MarshalJSON implements json.Marshaler. It encodes the To field as a string
// when there is exactly one recipient, and as an array otherwise.
func (m PushMessage) MarshalJSON() ([]byte, error) {
	if len(m.To) == 0 {
		return nil, fmt.Errorf("PushMessage requires at least one recipient")
	}
	var to any
	if len(m.To) == 1 {
		to = m.To[0]
	} else {
		to = m.To
	}
	// Type alias avoids infinite MarshalJSON recursion while marshaling all
	// fields except To (which is json:"-"). The explicit To field overrides it.
	type noMethod PushMessage
	return json.Marshal(struct {
		To any `json:"to"`
		noMethod
	}{
		To:       to,
		noMethod: noMethod(m),
	})
}

// Sound represents the notification sound. It can be either a simple string
// (typically "default") or a structured SoundConfig for critical alerts.
type Sound struct {
	Name   string
	Config *SoundConfig
}

// SoundDefault returns a Sound set to "default".
func SoundDefault() *Sound {
	return &Sound{Name: "default"}
}

// SoundConfig represents a structured notification sound with critical alert support.
type SoundConfig struct {
	Critical bool     `json:"critical,omitempty"`
	Name     string   `json:"name,omitempty"`
	Volume   *float64 `json:"volume,omitempty"`
}

// MarshalJSON implements json.Marshaler. A Sound with a nil Config is encoded
// as a plain JSON string. Otherwise, it is encoded as a JSON object.
func (s Sound) MarshalJSON() ([]byte, error) {
	if s.Config != nil {
		return json.Marshal(s.Config)
	}
	return json.Marshal(s.Name)
}

// UnmarshalJSON implements json.Unmarshaler. It accepts both a JSON string
// and a JSON object.
func (s *Sound) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err == nil {
		s.Name = str
		s.Config = nil
		return nil
	}
	var cfg SoundConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("sound must be a string or object: %w", err)
	}
	s.Config = &cfg
	return nil
}

// RichContent contains rich media for a push notification.
type RichContent struct {
	Image string `json:"image,omitempty"`
}

// PushTicket is the response for a single push notification send attempt.
type PushTicket struct {
	Status  string           `json:"status"`
	ID      string           `json:"id,omitempty"`
	Message string           `json:"message,omitempty"`
	Details *PushErrorDetails `json:"details,omitempty"`
}

// Ok returns true if the ticket indicates a successful send.
func (t PushTicket) Ok() bool {
	return t.Status == "ok"
}

// PushReceipt is the delivery receipt for a previously sent notification.
type PushReceipt struct {
	Status  string           `json:"status"`
	Message string           `json:"message,omitempty"`
	Details *PushErrorDetails `json:"details,omitempty"`
}

// Ok returns true if the receipt indicates successful delivery.
func (r PushReceipt) Ok() bool {
	return r.Status == "ok"
}

// PushErrorDetails contains additional information about a push notification error.
type PushErrorDetails struct {
	Error         PushErrorCode `json:"error,omitempty"`
	ExpoPushToken string        `json:"expoPushToken,omitempty"`
}

var (
	tokenBracketRegex = regexp.MustCompile(`^Expo(?:nent)?PushToken\[.+]$`)
	tokenUUIDRegex    = regexp.MustCompile(`(?i)^[a-f\d]{8}-[a-f\d]{4}-[a-f\d]{4}-[a-f\d]{4}-[a-f\d]{12}$`)
)

// IsExpoPushToken reports whether the given string is a valid Expo push token.
// It accepts tokens in the formats ExponentPushToken[...], ExpoPushToken[...], or UUID.
func IsExpoPushToken(token string) bool {
	return tokenBracketRegex.MatchString(token) || tokenUUIDRegex.MatchString(token)
}
