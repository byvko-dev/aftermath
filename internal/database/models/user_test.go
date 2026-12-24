package models

import (
	"testing"
	"time"

	"github.com/cufee/aftermath/internal/permissions"
	"github.com/matryer/is"
)

func TestUserHasPermission(t *testing.T) {
	past, future := time.Now().Add(-time.Hour), time.Now().Add(time.Hour)

	t.Run("restrictions stop applying after they expire", func(t *testing.T) {
		is := is.New(t)
		user := User{Permissions: permissions.User}

		user.Restrictions = []UserRestriction{{Type: RestrictionTypePartial, Restriction: permissions.CreatePersonalContent, ExpiresAt: future}}
		is.True(!user.HasPermission(permissions.CreatePersonalContent))
		is.True(user.HasPermission(permissions.UseTextCommands))

		user.Restrictions[0].ExpiresAt = past
		is.True(user.HasPermission(permissions.CreatePersonalContent))

		user.Restrictions = []UserRestriction{{Type: RestrictionTypeComplete, ExpiresAt: future}}
		is.True(!user.HasPermission(permissions.UseTextCommands))

		user.Restrictions[0].ExpiresAt = past
		is.True(user.HasPermission(permissions.UseTextCommands))
	})

	t.Run("subscriptions stop granting permissions after they expire", func(t *testing.T) {
		is := is.New(t)
		user := User{Permissions: permissions.Blank, Subscriptions: []UserSubscription{{Permissions: permissions.UseRealTimeCommands, ExpiresAt: future}}}
		is.True(user.HasPermission(permissions.UseRealTimeCommands))

		user.Subscriptions[0].ExpiresAt = past
		is.True(!user.HasPermission(permissions.UseRealTimeCommands))
	})
}
