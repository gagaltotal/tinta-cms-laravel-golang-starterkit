// Package actions holds the operations that more than one handler performs.
package actions

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Activity describes one entry of the activity log.
type Activity struct {
	Action      string
	Description string
	SubjectType string
	SubjectID   int64
	// UserID is the actor. It defaults to the signed-in user.
	UserID *int64
}

// Record writes an activity log entry. A failure to log never fails the
// request, so errors are dropped on purpose.
func Record(r *web.Request, a Activity) {
	entry := models.ActivityLog{
		Action:      limit(a.Action, 100),
		Description: limit(a.Description, 255),
		IP:          limit(r.IP(), 45),
		UserID:      a.UserID,
	}
	if entry.UserID == nil {
		if user := models.CurrentUser(r); user != nil {
			entry.UserID = &user.ID
		}
	}
	if a.SubjectType != "" {
		entry.SubjectType = &a.SubjectType
		if a.SubjectID != 0 {
			entry.SubjectID = &a.SubjectID
		}
	}
	if agent := r.UserAgent(); agent != "" {
		entry.UserAgent = new(limit(agent, 255))
	}

	_ = model.Create(r, &entry)
}

func limit(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}

	return string(runes[:n])
}
