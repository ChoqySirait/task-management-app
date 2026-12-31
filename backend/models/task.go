package models

import "time"

const (
	StatusTodo       = "todo"
	StatusInProgress = "in_progress"
	StatusDone       = "done"
)

type Task struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	AssigneeID  uint      `gorm:"not null" json:"assignee_id"`
	Assignee    User      `gorm:"foreignKey:AssigneeID;references:ID" json:"assignee"`
	Title       string    `gorm:"type:varchar(150);not null" json:"title"`
	Description *string   `gorm:"type:text" json:"description"`
	Status      string    `gorm:"type:varchar(20);not null;default:'todo';check:status IN ('todo', 'in_progress', 'done')" json:"status"`
	Deadline    time.Time `gorm:"type:date;not null" json:"deadline"`
	CreatedAt   time.Time `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt   time.Time `gorm:"type:timestamptz;not null;default:now()" json:"updated_at"`
}

func IsValidStatus(status string) bool {
	switch status {
	case StatusTodo, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}
