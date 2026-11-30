package auth

type Role string

const (
	RoleOwner  Role = "owner"
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
)

type Permission string

const (
	PermPageEdit          Permission = "page.edit"
	PermPageSetVisibility Permission = "page.setVisibility"
	PermPageDelete        Permission = "page.delete"
	PermOrgUpdate         Permission = "org.update"
	PermOrgTransfer       Permission = "org.transfer"
	PermOrgDelete         Permission = "org.delete"
	PermMemberInvite      Permission = "member.invite"
	PermMemberManage      Permission = "member.manage"
)

type Caller struct {
	UserID         string
	UserEmail      string
	UserName       string
	OrganizationID string
	Role           Role
	Scopes         []string
	SessionID      string
	TokenID        string
	IsSystemAdmin  bool
}

func Can(role Role, perm Permission, isResourceOwner bool) bool {
	switch perm {
	case PermPageEdit:
		return role == RoleOwner || role == RoleAdmin || role == RoleMember
	case PermPageSetVisibility, PermPageDelete:
		if role == RoleOwner || role == RoleAdmin {
			return true
		}
		return role == RoleMember && isResourceOwner
	case PermOrgUpdate, PermMemberInvite, PermMemberManage:
		return role == RoleOwner || role == RoleAdmin
	case PermOrgTransfer, PermOrgDelete:
		return role == RoleOwner
	default:
		return false
	}
}
