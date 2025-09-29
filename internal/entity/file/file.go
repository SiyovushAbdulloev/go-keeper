package file

import "time"

//easyjson:json
type File struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"-"`
	Name      string    `json:"name"`
	Size      int64     `json:"size"`
	SHA256    []byte    `json:"sha256"`
	Content   []byte    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}
