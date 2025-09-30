package sync

import "time"

type PullQuery struct {
	Since string `form:"since"` // RFC3339
}

type PushRequest struct {
	Ops []struct {
		ID              *int64         `json:"id,omitempty"`
		Type            string         `json:"type,omitempty"`
		Title           string         `json:"title,omitempty"`
		Meta            map[string]any `json:"meta,omitempty"`
		Data            map[string]any `json:"data,omitempty"`
		FileID          *int64         `json:"file_id,omitempty"`
		Deleted         bool           `json:"deleted,omitempty"`
		ClientUpdatedAt *time.Time     `json:"client_updated_at,omitempty"`
	} `json:"ops"`
}
