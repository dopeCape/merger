package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Status string
type WebhookTrigger string

type TaskType string

const (
	Success  Status = "success"
	Failed   Status = "failed"
	Pending  Status = "pending"
	Archived Status = "archived"
	Active   Status = "active"

	OnFailure WebhookTrigger = "onFailure"
	OnSuccess WebhookTrigger = "onSuccess"
	Both      WebhookTrigger = "both"
	None      WebhookTrigger = "none"

	Cron     TaskType = "cron"
	Schedule TaskType = "Schedule"
	Delay    TaskType = "delay"
	Instant  TaskType = "instant"
)

type User struct {
	Id        string    `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name"`
	Password  string    `json:"password"`
	Email     string    `json:"email" gorm:"uniqueIndex"`
	CreatedAt time.Time `json:"createAt"`
	Salt      string    `json:"salt"`

	Projects []Project `json:"projects" gorm:"foreignKey:UserId"`
	APIKeys  []APIKey  `json:"api_keys" gorm:"foreignKey:UserId"`
}
type APIKey struct {
	Id         string     `json:"id" gorm:"primaryKey;type:varchar(255)"`
	Name       string     `json:"name" gorm:"not null"`
	KeyHash    string     `json:"-" gorm:"column:key_hash;uniqueIndex;not null"`
	KeyPrefix  string     `json:"key_prefix" gorm:"column:key_prefix;not null"`
	UserId     string     `json:"user_id" gorm:"not null;index"`
	LastUsedAt *time.Time `json:"last_used_at" gorm:"index"`
	ExpiresAt  *time.Time `json:"expires_at" gorm:"index"`
	RevokedAt  *time.Time `json:"revoked_at" gorm:"index"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	User User `json:"-" gorm:"foreignKey:UserId;references:Id;constraint:OnDelete:CASCADE"`
}

func (a *APIKey) BeforeCreate(tx *gorm.DB) error {
	if a.Id == "" {
		a.Id = uuid.New().String()
	}
	return nil
}

type CreateAPIKeyInput struct {
	Name          string                 `json:"name" validate:"required"`
	Permissions   map[string]interface{} `json:"permissions"`
	ExpiresInDays int                    `json:"expires_in_days"`
}

type APIKeyResponse struct {
	Id         string     `json:"id"`
	Name       string     `json:"name"`
	KeyPrefix  string     `json:"key_prefix"`
	FullKey    string     `json:"full_key,omitempty"`
	ExpiresAt  *time.Time `json:"expires_at"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
}

type Task struct {
	Id             string      `gorm:"primarykey;unique" json:"id"`
	Payload        string      `gorm:"serializer:json" json:"payload"`
	Headers        []string    `gorm:"serializer:json" json:"headers"`
	URL            string      `json:"url"`
	Type           TaskType    `json:"type"`
	ScheduledAt    time.Time   `json:"scheduled_at"`
	Delayed        time.Time   `json:"delayed_until"`
	Retries        int         `json:"retries"`
	Name           string      `json:"name"`
	InternalId     string      `json:"internal_id"`
	LastStatusCode int         `json:"last_status_code"`
	MaxRetries     int         `json:"max_retries"`
	Timeout        int         `json:"timeout"`
	LastErr        string      `json:"last_error"`
	CompletedAt    time.Time   `json:"completed_at"`
	LastErrAt      time.Time   `json:"last_error_at"`
	Next           time.Time   `json:"next_execution"`
	UpdatedAt      time.Time   `json:"updated_at"`
	QueueId        string      `gorm:"index" json:"queue_id"`
	Status         Status      `gorm:"index" json:"status"`
	CreatedBy      string      `gorm:"index" json:"created_by"`
	SuccessLog     string      `json:"success_log"`
	CronExpression string      `validate:"cron" json:"cron_expression"`
	Executions     []Execution `gorm:"serializer:json" json:"executions"`

	WebhookURL string         `json:"webhook_url"`
	Webhook    WebhookTrigger `json:"webhook_trigger"`
}

type Project struct {
	Id           string        `json:"id" gorm:"primaryKey"` // Changed from index to primaryKey
	Name         string        `json:"name"`
	UserId       string        `gorm:"index"`
	Environments []Environment `gorm:"foreignKey:ProjectId"`
}
type Environment struct {
	Id        string    `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"not null"`
	ProjectId string    `json:"project_id" gorm:"not null;index"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Project   Project   `json:"-" gorm:"foreignKey:ProjectId;references:Id;constraint:OnDelete:CASCADE"`
	Queues    []Queue   `json:"-" gorm:"foreignKey:EnvironmentId;references:Id;constraint:OnDelete:CASCADE"`
}

func (Environment) TableName() string {
	return "environments"
}

type CreateEnvironmentInput struct {
	Name      string `json:"name" validate:"required"`
	ProjectId string `json:"project_id" validate:"required"`
}

type UpdateEnvironmentInput struct {
	Name *string `json:"name"`
	Id   string  `json:"id" validate:"required"`
}
type Execution struct {
	Id          string    `gorm:"primaryKey" json:"id"`
	TaskId      string    `gorm:"index" json:"task_id"`
	Status      Status    `json:"status"`
	StatusCode  int       `json:"status_code"`
	Error       string    `json:"error"`
	SuccessLog  string    `json:"success_log"`
	RanAt       time.Time `json:"ran_at"`
	CompletedAt time.Time `json:"completed_at"`
	Duration    int64     `json:"duration"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Task Task `json:"-" gorm:"foreignKey:TaskId;references:Id"`
}

func (e *Execution) BeforeCreate(tx *gorm.DB) error {
	if e.Id == "" {
		e.Id = uuid.New().String()
	}
	return nil
}

type Queue struct {
	Id            string    `json:"id" gorm:"primaryKey"`
	Name          string    `json:"name"`
	Priority      int       `json:"priority"`
	Concurrency   int       `json:"concurrency"`
	EnvironmentId string    `json:"environment_id" gorm:"index"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Tasks       []Task      `json:"tasks,omitempty" gorm:"foreignKey:QueueId;references:Id;constraint:OnDelete:CASCADE"`
	Environment Environment `json:"-" gorm:"foreignKey:EnvironmentId;references:Id;constraint:OnDelete:CASCADE"`
}
