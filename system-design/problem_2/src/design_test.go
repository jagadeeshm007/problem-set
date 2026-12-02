package design

import (
	"testing"

	"sysdesign/internal/lint"
)

func TestDesignStructure(t *testing.T) {
	lint.Check(t, "DESIGN.md", []lint.Topic{
		{"websocket"},
		{"connection", "gateway"},
		{"presence", "heartbeat"},
		{"sequence", "ordering", "order"},
		{"offline", "push notification", "fcm", "apns"},
		{"kafka", "pub/sub", "pubsub", "message queue"},
		{"fan-out", "fanout"},
		{"idempotent", "dedup", "client message id", "client_msg_id"},
	})
}
