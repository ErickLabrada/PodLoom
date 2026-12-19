package users

type UserPageDto struct {
	Users  []UserDto
	Total  int
	Limit  int
	Offset int
}
