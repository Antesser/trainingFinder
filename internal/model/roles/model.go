package roles

const (
	User  string = "user"
	Coach string = "coach"
	Admin string = "admin"
)

// role should be equal to db
var (
	Roles = map[string]string{
		"1": Admin,
		"2": Coach,
		"3": User,
	}
)

func GetRoleID(role string) (string, bool) {
	for k, v := range Roles {
		if v == role {

			return k, true
		}
	}

	return "", false
}

func IsCoach(input string) bool {
	return Roles[input] == Coach
}

func IsUser(input string) bool {
	return Roles[input] == User
}
