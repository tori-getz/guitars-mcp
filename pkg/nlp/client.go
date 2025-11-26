package nlp

// Client описывает абстрактный LLM‑клиент.
type Client interface {
	GenerateTargetTone(prompt string, ctx PresetContext) (TargetToneDescription, error)
}

// StubClient — минимальная заглушка, не делающая реальных запросов.
type StubClient struct{}

func NewStubClient() *StubClient {
	return &StubClient{}
}

func (c *StubClient) GenerateTargetTone(prompt string, ctx PresetContext) (TargetToneDescription, error) {
	// Пока просто возвращаем пустую структуру; сюда позже можно подвязать реальный LLM.
	return TargetToneDescription{}, nil
}


