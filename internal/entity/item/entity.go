package item

import "time"

type ItemType string

const (
	ItemLogin  ItemType = "login"
	ItemText   ItemType = "text"
	ItemCard   ItemType = "card"
	ItemBinary ItemType = "binary"
)

//easyjson:json
type Item struct {
	ID        int64                  `json:"id"`
	UserID    int64                  `json:"-"`
	Type      ItemType               `json:"type"`
	Title     string                 `json:"title"`
	Meta      map[string]interface{} `json:"meta"`
	Data      map[string]interface{} `json:"data,omitempty"`
	FileID    *int64                 `json:"file_id,omitempty"`
	Revision  int64                  `json:"revision"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
	DeletedAt *time.Time             `json:"deleted_at,omitempty"`
}
