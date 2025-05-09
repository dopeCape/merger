package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Status string
type WebhookTrigger string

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
	Id             string   `gorm:"primarykey;unique" json:"id"`
	Payload        string   `gorm:"serializer:json"`
	Headers        []string `gorm:"serializer:json"`
	URL            string
	Retries        int
	LastStatusCode int
	MaxRetries     int
	LastErr        string
	CompletedAt    time.Time
	LastErrAt      time.Time
	Next           time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Queue          string `gorm:"index"`
	Status         Status `gorm:"index"`
	UserID         string `gorm:"index"`
	SuccessLog     string
	IsCron         bool
	CronExpression string `validate:"cron"`
	Executions     []Execution
	WebhookURL     string
	Webhook        WebhookTrigger
}

type Project struct {
	Id           string        `json:"id" gorm:"index"`
	Name         string        `json:"name"`
	UserId       string        `gorm:"index"`
	Environments []Environment `gorm:"foreignKey:ProjectId"`
}
type Queues struct{}
type Environment struct {
	Id        string    `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"not null"`
	ProjectId string    `json:"project_id" gorm:"not null;index"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Project   Project   `json:"-" gorm:"foreignKey:ProjectId;references:Id;constraint:OnDelete:CASCADE"`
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
type Execution struct{}
