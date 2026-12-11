package notifier

import (
	"testing"
)

func TestNotificationCreation(t *testing.T) {
	n := Notification{
		Title:   "Task Completed",
		Message: "All verification tests passed successfully!",
		Status:  StatusCompleted,
		TaskID:  "task-123",
	}

	if n.Title != "Task Completed" {
		t.Fatalf("expected title 'Task Completed', got '%s'", n.Title)
	}
	if n.Status != StatusCompleted {
		t.Fatalf("expected status completed, got '%s'", n.Status)
	}
}

func TestSendNotification(t *testing.T) {
	n := Notification{
		Title:   "Devboard Test",
		Message: "Testing desktop notification delivery",
		Status:  StatusCompleted,
	}
	// Verify that Send runs without panic
	_ = Send(n)
}
