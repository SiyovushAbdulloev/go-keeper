package item

import (
	ientity "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/item"
	ucase "github.com/SiyovushAbdulloev/gopher_keeper/internal/usecase/item"
)

//easyjson:json
type CreateItemRequest struct {
	Type   ientity.ItemType       `json:"type"`
	Title  string                 `json:"title"`
	Meta   map[string]interface{} `json:"meta"`
	Data   map[string]interface{} `json:"data,omitempty"`
	FileID *int64                 `json:"file_id,omitempty"`
}

//easyjson:json
type UpdateItemRequest struct {
	Title  string                 `json:"title"`
	Meta   map[string]interface{} `json:"meta"`
	Data   map[string]interface{} `json:"data,omitempty"`
	FileID *int64                 `json:"file_id,omitempty"`
}

func (r CreateItemRequest) ToInput() ucase.CreateInput {
	return ucase.CreateInput{
		Type:   r.Type,
		Title:  r.Title,
		Meta:   r.Meta,
		Data:   r.Data,
		FileID: r.FileID,
	}
}
func (r UpdateItemRequest) ToInput() ucase.UpdateInput {
	return ucase.UpdateInput{
		Title:  r.Title,
		Meta:   r.Meta,
		Data:   r.Data,
		FileID: r.FileID,
	}
}
