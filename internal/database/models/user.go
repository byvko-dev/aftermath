package models

import (
	"time"

	"github.com/cufee/aftermath/internal/database/gen/public/model"
	"github.com/cufee/aftermath/internal/permissions"
)

type User struct {
	ID string

	Permissions permissions.Permissions

	Uploads      []UserContent
	Connections  []UserConnection
	Restrictions []UserRestriction

	AutomodVerified bool
}

func (u User) HasPermission(values ...permissions.Permissions) bool {
	perms := u.Permissions
	for _, c := range u.Connections {
		perms = perms.Add(c.Permissions)
	}
	now := time.Now()
	for _, r := range u.Restrictions {
		if !r.ExpiresAt.After(now) {
			continue
		}
		switch r.Type {
		case RestrictionTypePartial:
			perms = perms.Remove(r.Restriction)
		default:
			return false
		}
	}
	return perms.Has(values...)
}

func (u User) Connection(kind ConnectionType, verified, selected *bool) (UserConnection, bool) {
	if len(u.Connections) < 1 {
		return UserConnection{}, false
	}

	for _, conn := range u.Connections {
		if ok := verified != nil; ok && (conn.Verified != *verified) {
			continue
		}
		if ok := selected != nil; ok && (conn.Selected != *selected) {
			continue
		}
		return conn, true
	}

	return UserConnection{}, false
}

func (u User) Content(kind UserContentType) (UserContent, bool) {
	for _, content := range u.Uploads {
		if content.Type == kind {
			return content, true
		}
	}
	return UserContent{}, false
}

func ToUser(record *model.User, connections []model.UserConnection, content []model.UserContent, restrictions []model.UserRestriction) User {
	user := User{
		ID:              record.ID,
		AutomodVerified: record.AutomodVerified,
		Permissions:     permissions.Parse(record.Permissions, permissions.Blank),
	}
	for _, c := range connections {
		user.Connections = append(user.Connections, ToUserConnection(&c))
	}
	for _, c := range content {
		user.Uploads = append(user.Uploads, ToUserContent(&c))
	}
	for _, r := range restrictions {
		user.Restrictions = append(user.Restrictions, ToUserRestriction(&r))
	}
	return user
}
