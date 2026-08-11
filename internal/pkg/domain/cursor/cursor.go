package cursor

// DefaultLimit - лимит записей на странице по умолчанию.
const DefaultLimit int32 = 10

// MaxLimit -
const MaxLimit int32 = 100

// Cursor - объект курсорной пагинации.
// Структура является расширяемой: при необходимости можно добавлять новые поля
// (например, сортировку, фильтры, временные метки), не меняя сигнатуры методов.
type Cursor struct {
	lastSeenID int64
	limit      int32
}

// Make - конструктор курсора.
func Make(lastSeenID int64, limit int32) Cursor {
	if limit <= 0 {
		limit = DefaultLimit
	}
	return Cursor{
		lastSeenID: lastSeenID,
		limit:      limit,
	}
}

// LastSeenID - идентификатор последнего полученного элемента.
// Используется для выборки следующих записей (WHERE id > lastSeenID).
func (c Cursor) LastSeenID() int64 {
	return c.lastSeenID
}

// Limit - максимальное количество записей на странице.
func (c Cursor) Limit() int32 {
	return c.limit
}
