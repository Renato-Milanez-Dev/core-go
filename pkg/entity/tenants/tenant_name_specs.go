package tenants

import "strings"

type TenantNameRequiredSpec struct{}

func (s *TenantNameRequiredSpec) IsSatisfiedBy(t *Tenant) bool {
	return strings.TrimSpace(t.name) != ""
}

func (s *TenantNameRequiredSpec) ErrorMessage() string {
	return "tenant name is required"
}
