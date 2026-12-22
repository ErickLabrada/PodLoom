package common

import (
	"path"
	"strings"
)

// ToAvatarUrl is the API path of a user's picture, or "" without one. It
// needs a signed-in user; v changes with the picture.
func ToAvatarUrl(userID, key string) string {
	if key == "" {
		return ""
	}
	name := path.Base(key)
	return "/users/" + userID + "/avatar?v=" + strings.TrimSuffix(name, path.Ext(name))
}
