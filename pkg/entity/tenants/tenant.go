package tenants

import (
	"errors"

	"RDM.Core/pkg/entity/bases"
)

type Tenant struct {
	bases.BaseEntity
	name     string
	isActive bool
}

func NewTenant(name string) (*Tenant, error) {
	if name == "" {
		return nil, errors.New("nome do tenant é obrigatório")
	}

	tenant := &Tenant{
		BaseEntity: bases.NewBaseEntity(),
		name:       name,
		isActive:   true,
	}

	return tenant, nil
}

func (t *Tenant) Name() string {
	return t.name
}

func (t *Tenant) IsActive() bool {
	return t.isActive
}

func (t *Tenant) UpdateName(newName string) error {
	if newName == "" {
		return errors.New("nome não pode ser vazio")
	}
	t.name = newName
	t.SetUpdate()
	return nil
}
func (t *Tenant) Deactivate() {
	if t.isActive {
		t.isActive = false
		t.SetUpdate()
	}
}

func (t *Tenant) Activate() {
	if !t.isActive {
		t.isActive = true
		t.SetUpdate()
	}
}
