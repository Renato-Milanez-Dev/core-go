package bases

import (
	"time"

	"RDM.Core/pkg/vo"
)

type BaseEntity struct {
	id        vo.ID
	createdAt time.Time
	updatedAt time.Time
}

func NewBaseEntity() BaseEntity {
	now := time.Now()
	return BaseEntity{
		id:        vo.NewID(),
		createdAt: now,
		updatedAt: now,
	}
}

func (b *BaseEntity) ID() vo.ID {
	return b.id
}

func (b *BaseEntity) CreatedAt() time.Time {
	return b.createdAt
}

func (b *BaseEntity) UpdatedAt() time.Time {
	return b.updatedAt
}

func (b *BaseEntity) SetUpdate() {
	b.updatedAt = time.Now()
}
