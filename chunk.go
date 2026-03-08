package expo

// ChunkPushNotifications splits messages into chunks that respect the
// PushNotificationChunkLimit. Messages with multiple recipients may be split
// across chunks so that no single chunk exceeds the limit.
func ChunkPushNotifications(messages []PushMessage) [][]PushMessage {
	var chunks [][]PushMessage
	var chunk []PushMessage
	count := 0

	for _, msg := range messages {
		recipients := msg.To
		if len(recipients) == 0 {
			if count >= PushNotificationChunkLimit {
				chunks = append(chunks, chunk)
				chunk = nil
				count = 0
			}
			chunk = append(chunk, msg)
			count++
			continue
		}

		for len(recipients) > 0 {
			room := PushNotificationChunkLimit - count
			if room <= 0 {
				chunks = append(chunks, chunk)
				chunk = nil
				count = 0
				room = PushNotificationChunkLimit
			}

			take := len(recipients)
			if take > room {
				take = room
			}

			split := msg
			split.To = recipients[:take]
			chunk = append(chunk, split)
			count += take
			recipients = recipients[take:]
		}
	}

	if len(chunk) > 0 {
		chunks = append(chunks, chunk)
	}
	return chunks
}

// ChunkPushNotificationReceiptIDs splits receipt IDs into chunks of at most
// PushNotificationReceiptChunkLimit.
func ChunkPushNotificationReceiptIDs(ids []string) [][]string {
	var chunks [][]string
	for i := 0; i < len(ids); i += PushNotificationReceiptChunkLimit {
		end := i + PushNotificationReceiptChunkLimit
		if end > len(ids) {
			end = len(ids)
		}
		chunks = append(chunks, ids[i:end])
	}
	return chunks
}
