package scene

import (
	"encoding/json"
	"os"

	"bebra-engine-go/pkg/scene"
)

// Save записывает сцену в JSON-файл.
func Save(s *scene.Scene, path string) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// Load читает сцену из JSON-файла.
func Load(path string) (*scene.Scene, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s scene.Scene
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// NewScene создаёт новую пустую сцену.
func NewScene(id string) *scene.Scene {
	return &scene.Scene{
		ID:    id,
		Nodes: make(map[string]*scene.Node),
	}
}
