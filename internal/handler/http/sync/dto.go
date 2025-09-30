// Package sync содержит DTO-структуры HTTP-слоя для операций синхронизации:
// параметры запроса pull и тело запроса push.
package sync

import "time"

// PullQuery описывает query-параметры для GET /api/sync/pull.
// Поле Since — момент времени в формате RFC3339 (UTC), начиная с которого
// сервер должен вернуть дельту изменений. Если не указан, используется epoch.
type PullQuery struct {
	Since string `form:"since"` // RFC3339
}

// PushRequest описывает тело POST /api/sync/push.
// Поле Ops — набор клиентских операций, применяемых на сервере.
// Для update/delete требуется передавать client_updated_at (сервер сравнивает
// его с текущим updated_at для оптимистичной блокировки).
type PushRequest struct {
	Ops []struct {
		ID              *int64         `json:"id,omitempty"`                // nil/0 => create; иначе update/delete
		Type            string         `json:"type,omitempty"`              // требуется для create: login|text|card|binary
		Title           string         `json:"title,omitempty"`             // заголовок (create/update)
		Meta            map[string]any `json:"meta,omitempty"`              // метаданные (create/update)
		Data            map[string]any `json:"data,omitempty"`              // содержимое (create/update)
		FileID          *int64         `json:"file_id,omitempty"`           // для binary (create/update)
		Deleted         bool           `json:"deleted,omitempty"`           // если true — операция delete
		ClientUpdatedAt *time.Time     `json:"client_updated_at,omitempty"` // требуется для update/delete (RFC3339, UTC)
	} `json:"ops"`
}
