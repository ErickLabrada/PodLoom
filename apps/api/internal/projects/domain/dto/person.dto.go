package projects

// What teammates see of a user. CanManage: holds projects:manage.
type PersonDto struct {
	ID                string
	Username          string
	Names             string
	LastNames         string
	ProfilePictureKey string
	ProfilePictureUrl string
	CanManage         bool
}
