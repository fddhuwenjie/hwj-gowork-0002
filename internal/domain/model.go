package domain

import "time"

// CoreBox 表示一个岩芯箱及其连续深度区间。
type CoreBox struct {
	ID          string    `json:"id"`
	StartDepth  float64   `json:"start_depth"`
	EndDepth    float64   `json:"end_depth"`
	CreatedAt   time.Time `json:"created_at"`
}

// SampleApplication 表示一个取样申请。
type SampleApplication struct {
	ID          string     `json:"id"`
	BoxID       string     `json:"box_id"`
	StartDepth  float64    `json:"start_depth"`
	EndDepth    float64    `json:"end_depth"`
	Status      string     `json:"status"` // pending, approved
	CreatedAt   time.Time  `json:"created_at"`
	ApprovedAt  *time.Time `json:"approved_at,omitempty"`
}

// IssuedRecord 表示一条已发放的样品记录。
type IssuedRecord struct {
	ID             string    `json:"id"`
	ApplicationID  string    `json:"application_id"`
	BoxID          string    `json:"box_id"`
	StartDepth     float64   `json:"start_depth"`
	EndDepth       float64   `json:"end_depth"`
	TotalLength    float64   `json:"total_length"`
	ReturnedLength float64   `json:"returned_length"`
	CreatedAt      time.Time `json:"created_at"`
}

// Interval 表示一个深度区间。
type Interval struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

const (
	StatusPending  = "pending"
	StatusApproved = "approved"
)
