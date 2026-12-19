package users

// Password is the generated one, in plain text. It is returned once and
// never stored or logged.
type CreatedUserDto struct {
	User     UserDto
	Password string
}
