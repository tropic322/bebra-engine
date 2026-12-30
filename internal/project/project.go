package project

import (
	"encoding/json"
	"os"
	"path/filepath"

	"bebra-engine-go/pkg/scene"
)

// Save записывает проект в JSON-файл.
func Save(p *scene.Project, path string) error {
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// Load читает проект из JSON-файла.
func Load(path string) (*scene.Project, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var p scene.Project
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// ListAvailable возвращает список доступных проектов из папки.
func ListAvailable(folder string) ([]string, error) {
	data, err := os.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	var projects []string
	for _, entry := range data {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			projects = append(projects, entry.Name())
		}
	}
	return projects, nil
}

// NewDefault создаёт проект по умолчанию.
func NewDefault(name string) *scene.Project {
	return &scene.Project{
		ID:           "proj_" + name,
		Name:         name,
		Version:      "1.0",
		WindowWidth:  1280,
		WindowHeight: 720,
		Scenes:       make(map[string]*scene.Scene),
	}
}

// NewScene создаёт новую сцену с рабочей областью.
func NewScene(id string) *scene.Scene {
	return &scene.Scene{
		ID: id,
		Nodes: make(map[string]*scene.Node),
		WorkArea: scene.WorkArea{
			Width:  1024,
			Height: 576,
		},
	}
}
