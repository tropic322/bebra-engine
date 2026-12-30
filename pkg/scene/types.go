package scene

// Scene представляет сцену визуальной новеллы.
type Scene struct {
	ID         string               `json:"id"`
	Background *Background          `json:"background,omitempty"`
	Nodes      map[string]*Node     `json:"nodes,omitempty"`
}

// Background хранит информацию о фоновом изображении.
type Background struct {
	ImagePath string  `json:"imagePath"`
	Position  string  `json:"position"` // "center", "left", "right"
	Scale     float64 `json:"scale"`
}

// Node представляет узел сцены (диалог, переход и т.д.).
type Node struct {
	ID      string `json:"id"`
	Speaker string `json:"speaker,omitempty"`
	Text    string `json:"text,omitempty"`
	Next    string `json:"next,omitempty"`
}
