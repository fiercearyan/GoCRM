package domain

// Well-known system role names seeded for every deployment.
const (
	RoleOwner    = "owner"
	RoleAdmin    = "admin"
	RoleManager  = "manager"
	RoleSalesRep = "sales_rep"
	RoleReadOnly = "read_only"
)

// Role groups a set of permissions. A role with a nil OrganizationID is a
// system role shared across all tenants and is immutable by tenants.
type Role struct {
	ID             string
	OrganizationID *string // nil => system role
	Name           string
	Description    string
	IsSystem       bool
	Audit
}

// Permission is a global capability code in the form "<resource>:<action>",
// e.g. "lead:create".
type Permission struct {
	ID          string
	Code        string
	Description string
}
