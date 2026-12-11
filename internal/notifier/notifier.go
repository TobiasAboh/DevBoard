package notifier

// Status indicates the outcome of the verified task.
type Status string

const (
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
	StatusInfo      Status = "info"
)

// Notification represents an alert dispatched when a task completes or fails.
type Notification struct {
	Title   string `json:"title"`
	Message string `json:"message"`
	Status  Status `json:"status"`
	TaskID  string `json:"taskId,omitempty"`
}
