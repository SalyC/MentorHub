package notification

import (
	"encoding/json"
	"testing"
)

func TestSubmissionGradedEventAndNotificationText(t *testing.T) {
	const payload = `{"submission_id":"submission-123","score":18,"feedback":"Отличная работа"}`

	var event SubmissionGradedEvent
	if err := json.Unmarshal([]byte(payload), &event); err != nil {
		t.Fatalf("unmarshal graded event: %v", err)
	}
	if event.SubmissionID != "submission-123" || event.Score != 18 || event.Feedback != "Отличная работа" {
		t.Fatalf("event = %#v, want decoded Kafka event values", event)
	}

	got := formatGradedNotification(event)
	want := "Ваша работа оценена!\nБалл: 18\nКомментарий: Отличная работа"
	if got != want {
		t.Fatalf("formatGradedNotification() = %q, want %q", got, want)
	}
}
