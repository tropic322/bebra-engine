package scene

// Project представляет сценарий (набор сцен).
type Project struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Version      string            `json:"version"`
	WindowWidth  int               `json:"windowWidth"`
	WindowHeight int               `json:"windowHeight"`
	Scenes       map[string]*Scene `json:"scenes"`
}

// Scene представляет сцену визуальной новеллы.
type Scene struct {
	ID           string            `json:"id"`
	Background   *Background       `json:"background,omitempty"`
	Nodes        map[string]*Node  `json:"nodes,omitempty"`
	WorkArea     WorkArea          `json:"workArea,omitempty"`
}

// WorkArea определяет рабочую область сцены.
type WorkArea struct {
	Width  int `json:"width"`
	Height int `json:"height"`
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
