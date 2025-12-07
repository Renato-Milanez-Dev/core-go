package bases

import (
	"time"
)

type AuditInfo struct {
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewAuditInfo() AuditInfo {
	now := time.Now().UTC()
	return AuditInfo{
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func (a AuditInfo) MarkUpdated() AuditInfo {
	a.UpdatedAt = time.Now().UTC()
	return a
}

func LoadAuditInfo(created time.Time, updated time.Time) AuditInfo {
	return AuditInfo{
		CreatedAt: created.UTC(),
		UpdatedAt: updated.UTC(),
	}
}
