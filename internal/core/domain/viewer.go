package domain

type Viewer struct {
	UserID int
	Role   Role
}

func NewViewer(userID int, role Role) Viewer {
	return Viewer{
		UserID: userID,
		Role:   role,
	}
}

func (v Viewer) IsAnonymous() bool {
	return v.UserID <= 0
}
