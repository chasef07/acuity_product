package interaction

import (
	"testing"

	"github.com/chasef07/acuity_product/backend/internal/access"
)

func TestAudiencePermitsOnlyItsRoles(t *testing.T) {
	staff := access.Authorization{Membership: access.Membership{Role: access.RoleStaff}}
	admin := access.Authorization{Membership: access.Membership{Role: access.RoleAdmin}}
	operator := access.Authorization{PlatformOperator: true}
	for _, c := range []struct {
		name          string
		who           audience
		authorization access.Authorization
		want          bool
	}{
		{"staff reads staff scope", audienceStaff, staff, true},
		{"staff cannot read admin scope", audienceAdmin, staff, false},
		{"admin reads admin scope", audienceAdmin, admin, true},
		{"operator reads admin scope", audienceAdmin, operator, true},
		{"admin cannot read operator scope", audienceOperator, admin, false},
		{"operator reads operator scope", audienceOperator, operator, true},
	} {
		if got := c.who.permits(c.authorization); got != c.want {
			t.Errorf("%s = %t, want %t", c.name, got, c.want)
		}
	}
}
