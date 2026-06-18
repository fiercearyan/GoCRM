// Package domain contains the Auth service's entities, value objects, and
// business invariants. It depends on the standard library only — no framework,
// database, or transport types leak in here (Clean Architecture core).
package domain

import (
	"regexp"
	"strings"
	"time"
)

// Audit holds the standard audit columns shared by every entity.
type Audit struct {
	CreatedAt time.Time
	UpdatedAt time.Time
	CreatedBy *string
	UpdatedBy *string
	DeletedAt *time.Time
}

// Organization is a tenant. All other auth data is scoped to it.
type Organization struct {
	ID       string
	Name     string
	Slug     string
	Plan     string
	IsActive bool
	Audit
}

var slugInvalid = regexp.MustCompile(`[^a-z0-9]+`)

// Slugify derives a URL-safe slug from a free-text name.
func Slugify(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	s = slugInvalid.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}
