package internal

import (
	"time"
)

type Link struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	Code      string     `gorm:"uniqueIndex;size:16" json:"code"`
	Target    string     `json:"target"`
	Clicks    int64      `json:"clicks"`
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
}

type Click struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	LinkID    uint      `gorm:"index" json:"linkId"`
	CreatedAt time.Time `json:"createdAt"`
	IPHash    string    `gorm:"size:64" json:"-"`
	UserAgent string    `gorm:"size:255" json:"-"`
	Referrer  string    `gorm:"size:255" json:"-"`
}
