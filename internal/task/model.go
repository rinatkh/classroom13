// Package task содержит модель задачи и её правила.
package task

import "time"

// Task — сущность в предметной области управления задачами.
// DDD (Domain-Driven Design) — проектирование на основе предметной области.
// В разговоре и в коде используем один язык. «Завершить задачу» означает
// перевести Done из false в true. После переименования ID остаётся прежним.
// Две задачи с одинаковым Title и разными ID — разные сущности.
//
// Здесь нет JSON-тегов, HTTP status или типов инфраструктуры. Внешний HTTP-контракт
// описан отдельными DTO, а способ хранения скрыт за Repository.
type Task struct {
	ID        int64
	OwnerID   int64
	Title     string
	Done      bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// CreateInput описывает данные, которые нужны бизнес-сценарию создания.
type CreateInput struct {
	Title string
}

// UpdateInput описывает частичное изменение Task.
// nil означает, что поле не прислали и его не нужно менять.
type UpdateInput struct {
	Title *string
	Done  *bool
}

// ValidateCompletion проверяет правило одной задачи без внешних зависимостей.
// Значение Done уже известно сущности. Для проверки общего лимита, напротив,
// сценарию нужны сведения о других задачах из Repository.
func (t Task) ValidateCompletion() error {
	if t.Done {
		return ErrAlreadyComplete
	}
	return nil
}
