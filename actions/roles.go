package actions

import (
	"context"
	"slices"

	"go.laravel.com/model"

	"app/models"
	"app/policies"
)

// GrantError is returned when an actor may not give or take a role.
type GrantError struct {
	Role string
}

// Error implements error.
func (e *GrantError) Error() string {
	return "Anda tidak dapat memberikan atau mencabut peran " + e.Role + "."
}

// SyncUserRoles gives the target exactly the requested roles. Every role that
// is added or removed must be one the actor may grant, so nobody can raise
// their own privileges or take over a higher account. The target's roles must
// be loaded.
func SyncUserRoles(ctx context.Context, actor, target *models.User, requested []int64) error {
	roles, err := model.Query[models.Role]().With("permissions").Get(ctx)
	if err != nil {
		return err
	}

	current := make([]int64, 0, len(target.Roles))
	for _, role := range target.Roles {
		current = append(current, role.ID)
	}

	final := make([]int64, 0, len(requested))
	for _, role := range roles {
		wanted := slices.Contains(requested, role.ID)
		held := slices.Contains(current, role.ID)
		if wanted != held && !policies.CanGrantRole(actor, role) {
			return &GrantError{Role: role.Name}
		}
		if wanted {
			final = append(final, role.ID)
		}
	}

	_, err = model.Sync(ctx, target, "roles", final)

	return err
}
