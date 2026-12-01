package features

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	userdomain "github.com/imaginacolombia/cms/internal/core/domain/user"
	"github.com/imaginacolombia/cms/internal/core/ports/outbound"
)

// Collections a booking site/app may read without authenticating (the public
// catalog + availability needed to render a booking widget).
var appointmentsPublicRead = []string{
	"appointments_services",
	"appointments_staff",
	"appointments_schedules",
	"appointments_holidays",
}

// SeedAppointmentsRBAC provisions roles for the Appointments plugin:
//
//   - "Public": read-only access to the booking catalog + availability, so an
//     unauthenticated storefront can show services, staff and open slots.
//   - "Appointments Client": the default role for the appointments_customers auth
//     collection — clients read the catalog/availability, book appointments, and
//     read/manage ONLY their own appointments (customer_id = $CURRENT_USER).
//
// Guest (unauthenticated) creation of appointments is intentionally NOT granted
// by default; book via an authenticated client or an API token policy. Payments
// are written by the server-side payment flow, so no role gets direct write.
//
// Safe to call repeatedly (idempotent).
func SeedAppointmentsRBAC(
	ctx context.Context,
	tenantID uuid.UUID,
	roleRepo outbound.RoleRepository,
	permRepo outbound.PermissionRepository,
	collRepo outbound.CollectionRepository,
) error {
	if roleRepo == nil || permRepo == nil {
		return nil
	}

	publicRole, err := ensureRole(ctx, tenantID, "Public", "Unauthenticated access", roleRepo)
	if err != nil {
		return fmt.Errorf("appointments rbac: %w", err)
	}
	clientRole, err := ensureRole(ctx, tenantID, "Appointments Client", "Self-booking client", roleRepo)
	if err != nil {
		return fmt.Errorf("appointments rbac: %w", err)
	}

	// Public + clients can read the booking catalog and availability.
	for _, role := range []*userdomain.Role{publicRole, clientRole} {
		for _, coll := range appointmentsPublicRead {
			if err := upsertPermission(ctx, tenantID, role.ID, coll, userdomain.ActionRead, nil, nil, permRepo); err != nil {
				return fmt.Errorf("appointments rbac: read %s: %w", coll, err)
			}
		}
	}

	// Clients may create appointments and manage only their own.
	if err := upsertPermission(ctx, tenantID, clientRole.ID, "appointments_appointments", userdomain.ActionCreate, nil, nil, permRepo); err != nil {
		return fmt.Errorf("appointments rbac: client create: %w", err)
	}
	ownAppointments := map[string]any{"customer_id": map[string]any{"_eq": "$CURRENT_USER"}}
	for _, action := range []userdomain.Action{userdomain.ActionRead, userdomain.ActionUpdate} {
		if err := upsertPermission(ctx, tenantID, clientRole.ID, "appointments_appointments", action, nil, ownAppointments, permRepo); err != nil {
			return fmt.Errorf("appointments rbac: client appointments %s: %w", action, err)
		}
	}

	if collRepo != nil {
		if err := setAuthDefaultRole(ctx, tenantID, "appointments_customers", clientRole.Name, collRepo); err != nil {
			return fmt.Errorf("appointments rbac: %w", err)
		}
	}
	return nil
}
