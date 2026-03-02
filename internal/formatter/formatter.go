package formatter

// ResponseFormatter определяет контракт для форматирования ответа.
type ResponseFormatter interface {
	Format(data map[string]interface{}) ([]byte, error)
	ContentType() string
}
