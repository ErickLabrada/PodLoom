package users

// ActorID is the caller, filled by the handler from the access token.
type DeleteUserRequest struct {
	ID      string
	ActorID string
}
