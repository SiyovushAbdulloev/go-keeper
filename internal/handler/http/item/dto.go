// Package item содержит DTO для HTTP-слоя работы с элементами (items).
// Эти структуры используются для приёма/валидации JSON-запросов и
// преобразуются в входные модели usecase.
package item

import (
	ientity "github.com/SiyovushAbdulloev/gopher_keeper/internal/entity/item"
	ucase "github.com/SiyovushAbdulloev/gopher_keeper/internal/usecase/item"
)

// CreateItemRequest — тело запроса на создание элемента (/api/items, POST).
// Поля Meta/Data — произвольные объекты; для binary-элементов требуется FileID.
//
//easyjson:json
type CreateItemRequest struct {
	Type   ientity.ItemType       `json:"type"`              // login | text | card | binary
	Title  string                 `json:"title"`             // заголовок элемента
	Meta   map[string]interface{} `json:"meta"`              // произвольные метаданные
	Data   map[string]interface{} `json:"data,omitempty"`    // содержимое (login/text/card)
	FileID *int64                 `json:"file_id,omitempty"` // id файла (для binary)
}

// UpdateItemRequest — тело запроса на обновление элемента (/api/items/:id, PUT).
// Тип элемента не меняется; обновляются заголовок/метаданные/данные/ссылка на файл.
//
//easyjson:json
type UpdateItemRequest struct {
	Title  string                 `json:"title"`             // новый заголовок
	Meta   map[string]interface{} `json:"meta"`              // новые метаданные
	Data   map[string]interface{} `json:"data,omitempty"`    // новое содержимое
	FileID *int64                 `json:"file_id,omitempty"` // новый файл (для binary)
}

// ToInput конвертирует CreateItemRequest в входную модель usecase.CreateInput.
func (r CreateItemRequest) ToInput() ucase.CreateInput {
	return ucase.CreateInput{
		Type:   r.Type,
		Title:  r.Title,
		Meta:   r.Meta,
		Data:   r.Data,
		FileID: r.FileID,
	}
}

// ToInput конвертирует UpdateItemRequest в входную модель usecase.UpdateInput.
func (r UpdateItemRequest) ToInput() ucase.UpdateInput {
	return ucase.UpdateInput{
		Title:  r.Title,
		Meta:   r.Meta,
		Data:   r.Data,
		FileID: r.FileID,
	}
}
