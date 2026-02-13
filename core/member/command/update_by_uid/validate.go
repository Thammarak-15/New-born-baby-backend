package update

import (
	helperPassword "new-born-baby-backend/helpers/password"
	"strings"
)

func Validate(request RequestModel) (map[string]interface{}, error) {
	setData := map[string]interface{}{}
	if request.Username != "" {
		setData["username"] = request.Username
	}
	if request.Password != "" {
		hashPassword, _ := helperPassword.HashPassword(request.Password)
		setData["password"] = hashPassword
	}
	if request.FirstName != "" {
		setData["first_name"] = request.FirstName
	}
	if request.LastName != "" {
		setData["last_name"] = request.LastName
	}
	if request.Email != "" {
		setData["email"] = request.Email
	}
	if request.Phone != "" {
		setData["phone"] = request.Phone
	}
	if request.RoleId != "" {
		setData["role_id"] = request.RoleId
	}
	if request.IsActive != "" {
		isActive := false
		if strings.ToLower(strings.TrimSpace(request.IsActive)) == "y" {
			isActive = true
		}

		setData["is_active"] = isActive
	}
	if request.IsOneId != "" {
		isOneId := false
		if strings.ToLower(strings.TrimSpace(request.IsOneId)) == "y" {
			isOneId = true
		}

		setData["is_one_id"] = isOneId
	}

	return setData, nil
}
