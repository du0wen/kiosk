package service_test

import (
	"testing"

	"github.com/du0wen/kiosk/internal/server/auth"
	"github.com/du0wen/kiosk/internal/server/service"
)

func strPtr(s string) *string { return &s }
func boolPtr(b bool) *bool   { return &b }

func TestValidateMemberUpdate(t *testing.T) {
	tests := []struct {
		name       string
		callerID   string
		targetUID  string
		targetRole string
		in         service.MemberUpdateInput
		wantStatus int
	}{
		{
			name:       "empty input rejected",
			callerID:   "u1",
			targetUID:  "u2",
			targetRole: string(auth.RoleMember),
			in:         service.MemberUpdateInput{},
			wantStatus: 400,
		},
		{
			name:       "invalid role rejected",
			callerID:   "u1",
			targetUID:  "u2",
			targetRole: string(auth.RoleMember),
			in:         service.MemberUpdateInput{Role: strPtr("owner")},
			wantStatus: 400,
		},
		{
			name:       "cannot modify owner",
			callerID:   "u1",
			targetUID:  "u2",
			targetRole: string(auth.RoleOwner),
			in:         service.MemberUpdateInput{Disabled: boolPtr(true)},
			wantStatus: 403,
		},
		{
			name:       "cannot modify self",
			callerID:   "u1",
			targetUID:  "u1",
			targetRole: string(auth.RoleAdmin),
			in:         service.MemberUpdateInput{Disabled: boolPtr(true)},
			wantStatus: 400,
		},
		{
			name:       "valid role update",
			callerID:   "u1",
			targetUID:  "u2",
			targetRole: string(auth.RoleMember),
			in:         service.MemberUpdateInput{Role: strPtr("admin")},
			wantStatus: 0,
		},
		{
			name:       "valid disable update",
			callerID:   "u1",
			targetUID:  "u2",
			targetRole: string(auth.RoleAdmin),
			in:         service.MemberUpdateInput{Disabled: boolPtr(true)},
			wantStatus: 0,
		},
		{
			name:       "valid combined update",
			callerID:   "u1",
			targetUID:  "u2",
			targetRole: string(auth.RoleAdmin),
			in:         service.MemberUpdateInput{Role: strPtr("member"), Disabled: boolPtr(false)},
			wantStatus: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := service.ValidateMemberUpdate(tc.callerID, tc.targetUID, tc.targetRole, tc.in)
			if tc.wantStatus == 0 {
				if err != nil {
					t.Fatalf("expected nil error, got %+v", err)
				}
				return
			}
			if err == nil || err.Status != tc.wantStatus {
				t.Fatalf("expected status %d, got %+v", tc.wantStatus, err)
			}
		})
	}
}
