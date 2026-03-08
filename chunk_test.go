package expo

import "testing"

func TestChunkPushNotifications_Empty(t *testing.T) {
	chunks := ChunkPushNotifications(nil)
	if len(chunks) != 0 {
		t.Errorf("expected 0 chunks, got %d", len(chunks))
	}
}

func TestChunkPushNotifications_UnderLimit(t *testing.T) {
	msgs := make([]PushMessage, 50)
	for i := range msgs {
		msgs[i] = PushMessage{To: []string{"token"}, Body: "hi"}
	}
	chunks := ChunkPushNotifications(msgs)
	if len(chunks) != 1 {
		t.Errorf("expected 1 chunk, got %d", len(chunks))
	}
	if len(chunks[0]) != 50 {
		t.Errorf("chunk has %d messages, want 50", len(chunks[0]))
	}
}

func TestChunkPushNotifications_AtLimit(t *testing.T) {
	msgs := make([]PushMessage, PushNotificationChunkLimit)
	for i := range msgs {
		msgs[i] = PushMessage{To: []string{"token"}, Body: "hi"}
	}
	chunks := ChunkPushNotifications(msgs)
	if len(chunks) != 1 {
		t.Errorf("expected 1 chunk, got %d", len(chunks))
	}
}

func TestChunkPushNotifications_OverLimit(t *testing.T) {
	msgs := make([]PushMessage, PushNotificationChunkLimit+1)
	for i := range msgs {
		msgs[i] = PushMessage{To: []string{"token"}, Body: "hi"}
	}
	chunks := ChunkPushNotifications(msgs)
	if len(chunks) != 2 {
		t.Errorf("expected 2 chunks, got %d", len(chunks))
	}
	if len(chunks[0]) != PushNotificationChunkLimit {
		t.Errorf("first chunk has %d, want %d", len(chunks[0]), PushNotificationChunkLimit)
	}
	if len(chunks[1]) != 1 {
		t.Errorf("second chunk has %d, want 1", len(chunks[1]))
	}
}

func TestChunkPushNotifications_MultiRecipientSplit(t *testing.T) {
	// One message with 150 recipients should split across two chunks.
	tokens := make([]string, 150)
	for i := range tokens {
		tokens[i] = "token"
	}
	msgs := []PushMessage{{To: tokens, Body: "hi"}}
	chunks := ChunkPushNotifications(msgs)
	if len(chunks) != 2 {
		t.Fatalf("expected 2 chunks, got %d", len(chunks))
	}

	total := 0
	for _, chunk := range chunks {
		for _, msg := range chunk {
			total += len(msg.To)
		}
	}
	if total != 150 {
		t.Errorf("total recipients = %d, want 150", total)
	}
	// First chunk should have exactly the limit.
	firstCount := 0
	for _, msg := range chunks[0] {
		firstCount += len(msg.To)
	}
	if firstCount != PushNotificationChunkLimit {
		t.Errorf("first chunk recipients = %d, want %d", firstCount, PushNotificationChunkLimit)
	}
}

func TestChunkPushNotifications_MixedRecipients(t *testing.T) {
	msgs := []PushMessage{
		{To: make([]string, 99), Body: "a"}, // 99 recipients
		{To: make([]string, 3), Body: "b"},  // 3 recipients, pushes over limit
	}
	for i := range msgs[0].To {
		msgs[0].To[i] = "token"
	}
	for i := range msgs[1].To {
		msgs[1].To[i] = "token"
	}

	chunks := ChunkPushNotifications(msgs)
	if len(chunks) != 2 {
		t.Fatalf("expected 2 chunks, got %d", len(chunks))
	}

	total := 0
	for _, chunk := range chunks {
		for _, msg := range chunk {
			total += len(msg.To)
		}
	}
	if total != 102 {
		t.Errorf("total recipients = %d, want 102", total)
	}
}

func TestChunkPushNotificationReceiptIDs_Empty(t *testing.T) {
	chunks := ChunkPushNotificationReceiptIDs(nil)
	if len(chunks) != 0 {
		t.Errorf("expected 0 chunks, got %d", len(chunks))
	}
}

func TestChunkPushNotificationReceiptIDs_UnderLimit(t *testing.T) {
	ids := make([]string, 100)
	chunks := ChunkPushNotificationReceiptIDs(ids)
	if len(chunks) != 1 {
		t.Errorf("expected 1 chunk, got %d", len(chunks))
	}
}

func TestChunkPushNotificationReceiptIDs_OverLimit(t *testing.T) {
	ids := make([]string, PushNotificationReceiptChunkLimit+1)
	chunks := ChunkPushNotificationReceiptIDs(ids)
	if len(chunks) != 2 {
		t.Errorf("expected 2 chunks, got %d", len(chunks))
	}
	if len(chunks[0]) != PushNotificationReceiptChunkLimit {
		t.Errorf("first chunk has %d, want %d", len(chunks[0]), PushNotificationReceiptChunkLimit)
	}
	if len(chunks[1]) != 1 {
		t.Errorf("second chunk has %d, want 1", len(chunks[1]))
	}
}
