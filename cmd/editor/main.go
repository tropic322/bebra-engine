package main

import (
	"encoding/base64"
	"embed"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"bebra-engine-go/internal/project"
	"bebra-engine-go/pkg/scene"
)

// currentProjectPath — путь к текущему проекту (для upload).
var currentProjectPath string

//go:embed web/index.html web/css/style.css web/js/main.js web/js/graph.js web/js/scene.js web/js/project.js
var webFS embed.FS

// FileDialogRequest запрос на открытие файлового диалога.
type FileDialogRequest struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Filters  []string `json:"filters,omitempty"`
	Multiple bool     `json:"multiple,omitempty"`
}

// FileDialogResponse ответ с выбранными путями.
type FileDialogResponse struct {
	ID        string   `json:"id"`
	Paths     []string `json:"paths"`
	Cancelled bool     `json:"cancelled"`
}

// AppState — глобальное состояние приложения.
type AppState struct {
	mu            sync.RWMutex
	projectsDir   string
	projectList   []map[string]string
}

var state = &AppState{}

func main() {
	// Setup logging
	logDir := filepath.Join(filepath.Dir(os.Args[0]), "log")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		fmt.Printf("Ошибка создания папки log: %v\n", err)
	}
	logFileName := fmt.Sprintf("editor_%s.log", time.Now().Format("2006-01-02_15-04-05"))
	logFile, err := os.OpenFile(filepath.Join(logDir, logFileName), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err == nil {
		mw := io.MultiWriter(os.Stdout, logFile)
		log.SetOutput(mw)
		log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	}
	log.Println("=== WebView Editor started ===")

	// Создаём папку projects
	projectsDir := filepath.Join(filepath.Dir(os.Args[0]), "projects")
	if err := os.MkdirAll(projectsDir, 0755); err != nil {
		log.Printf("Ошибка создания папки projects: %v", err)
	}
	state.projectsDir = projectsDir

	// Создаём папку dist и копируем веб-файлы
	// Используем папку рядом с исполняемым файлом
	exeDir := filepath.Dir(os.Args[0])
	distDir := filepath.Join(exeDir, "web", "dist")
	if err := os.MkdirAll(distDir, 0755); err != nil {
		log.Printf("Ошибка создания папки dist: %v", err)
	}
	if err := extractEmbeddedFiles(distDir); err != nil {
		log.Printf("Ошибка извлечения веб-файлов: %v", err)
	}

	// Загружаем список проектов
	state.projectList = loadProjectList(projectsDir)

	// Настраиваем HTTP маршруты
	mux := http.NewServeMux()

	// Статические файлы
	distAbs := distDir // уже абсолютный путь через exeDir
	mux.Handle("/", http.FileServer(http.Dir(distAbs)))

	// API endpoints
	mux.HandleFunc("/api/", handleAPI)

	addr := ":8765"
	server := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	go func() {
		log.Printf("Server listening on http://localhost%s", addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("Ошибка сервера: %v", err)
		}
	}()

	// Небольшая задержка чтобы сервер запустился
	go func() {
		time.Sleep(500 * time.Millisecond)
		log.Println("Открываем браузер...")
		exec.Command("cmd", "/c", "start", fmt.Sprintf("http://localhost%s", addr)).Run()
	}()

	log.Println("=== Editor ready ===")
	log.Println("Press Ctrl+C to stop")

	// Ждём Ctrl+C
	select {}
}

// extractEmbeddedFiles копирует файлы из embed.FS в директорию.
func extractEmbeddedFiles(destDir string) error {
	cssData, err := webFS.ReadFile("web/css/style.css")
	if err == nil {
		outPath := filepath.Join(destDir, "css", "style.css")
		os.MkdirAll(filepath.Dir(outPath), 0755)
		os.WriteFile(outPath, cssData, 0644)
	}

	jsFiles := []string{"main.js", "graph.js", "scene.js", "project.js"}
	for _, jsFile := range jsFiles {
		data, err := webFS.ReadFile("web/js/" + jsFile)
		if err == nil {
			outPath := filepath.Join(destDir, "js", jsFile)
			os.MkdirAll(filepath.Dir(outPath), 0755)
			os.WriteFile(outPath, data, 0644)
		}
	}

	htmlData, err := webFS.ReadFile("web/index.html")
	if err == nil {
		outPath := filepath.Join(destDir, "index.html")
		os.WriteFile(outPath, htmlData, 0644)
	}

	return nil
}

// handleAPI — обработчик API запросов.
func handleAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	log.Printf("API: %s %s", r.Method, r.URL.Path)

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/")
	parts := strings.Split(path, "/")

	if len(parts) < 1 {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}

	method := parts[0]
	switch method {
	case "createProject":
		handleCreateProject(w, r)
	case "loadProject":
		handleLoadProject(w, r)
	case "saveProject":
		handleSaveProject(w, r)
	case "getProjectList":
		handleGetProjectList(w, r)
	case "getScenes":
		handleGetScenes(w, r)
	case "createScene":
		handleCreateScene(w, r)
	case "saveScene":
		handleSaveScene(w, r)
	case "openFileDialog":
		handleOpenFileDialog(w, r)
	case "saveFileDialog":
		handleSaveFileDialog(w, r)
	case "openExplorer":
		handleOpenExplorer(w, r)
	case "loadImage":
		handleLoadImage(w, r)
	case "uploadFile":
		handleUploadFile(w, r)
	default:
		http.Error(w, fmt.Sprintf(`{"error":"unknown method: %s"}`, method), http.StatusNotFound)
	}
}

// handleCreateProject — создание проекта.
func handleCreateProject(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = fmt.Sprintf("project_%d", time.Now().Unix())
	}

	log.Printf("Создание проекта: %s", name)
	p := project.NewDefault(name)
	projectPath := filepath.Join(state.projectsDir, p.ID+".json")
	if err := project.Save(p, projectPath); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusInternalServerError)
		return
	}
	log.Printf("Проект создан: %s", projectPath)

	state.projectList = loadProjectList(state.projectsDir)
	currentProjectPath = projectPath
	result := map[string]string{"path": projectPath, "id": p.ID, "name": p.Name}
	log.Printf("Returning project data: %v", result)
	json.NewEncoder(w).Encode(result)
}

// handleLoadProject — загрузка проекта.
func handleLoadProject(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	if path == "" {
		http.Error(w, `{"error":"missing path"}`, http.StatusBadRequest)
		return
	}

	log.Printf("Загрузка проекта: %s", path)
	p, err := project.Load(path)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusInternalServerError)
		return
	}
	log.Printf("Проект загружен: %s (%d сцен)", p.ID, len(p.Scenes))
	currentProjectPath = path
	log.Printf("Returning project data: %+v", p)
	json.NewEncoder(w).Encode(p)
}

// handleSaveProject — сохранение проекта.
func handleSaveProject(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, `{"error":"failed to read body"}`, http.StatusBadRequest)
		return
	}

	var p scene.Project
	if err := json.Unmarshal(body, &p); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusBadRequest)
		return
	}

	projectPath := filepath.Join(state.projectsDir, p.ID+".json")
	if err := project.Save(&p, projectPath); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusInternalServerError)
		return
	}
	log.Printf("Проект сохранён: %s (%d сцен)", projectPath, len(p.Scenes))
	currentProjectPath = projectPath

	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

// handleGetProjectList — получение списка проектов.
func handleGetProjectList(w http.ResponseWriter, r *http.Request) {
	state.mu.RLock()
	list := state.projectList
	state.mu.RUnlock()

	log.Printf("Returning project list: %d projects", len(list))
	json.NewEncoder(w).Encode(list)
}

// handleGetScenes — получение сцен проекта.
func handleGetScenes(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	var p scene.Project
	if err := json.Unmarshal(body, &p); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusBadRequest)
		return
	}
	log.Printf("Returning scenes for project %s: %d scenes", p.ID, len(p.Scenes))
	json.NewEncoder(w).Encode(p.Scenes)
}

// handleCreateScene — создание сцены.
func handleCreateScene(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, `{"error":"failed to read body"}`, http.StatusBadRequest)
		return
	}

	var input struct {
		ProjectData string `json:"projectData"`
		SceneID     string `json:"sceneID"`
	}
	if err := json.Unmarshal(body, &input); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusBadRequest)
		return
	}

	var p scene.Project
	if err := json.Unmarshal([]byte(input.ProjectData), &p); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusBadRequest)
		return
	}

	// Инициализируем map если nil
	if p.Scenes == nil {
		p.Scenes = make(map[string]*scene.Scene)
	}

	s := &scene.Scene{
		ID:       input.SceneID,
		Nodes:    make(map[string]*scene.Node),
		WorkArea: scene.WorkArea{Width: 1024, Height: 576},
	}
	p.Scenes[input.SceneID] = s

	log.Printf("Scene created: %s in project %s", input.SceneID, p.ID)
	json.NewEncoder(w).Encode(p)
}

// handleSaveScene — сохранение сцены.
func handleSaveScene(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, `{"error":"failed to read body"}`, http.StatusBadRequest)
		return
	}

	var p scene.Project
	if err := json.Unmarshal(body, &p); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusBadRequest)
		return
	}

	projectPath := filepath.Join(state.projectsDir, p.ID+".json")
	if err := project.Save(&p, projectPath); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

// handleOpenExplorer — открывает проводник в папке projects.
func handleOpenExplorer(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, `{"error":"failed to read body"}`, http.StatusBadRequest)
		return
	}

	var req struct {
		Folder string `json:"folder"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusBadRequest)
		return
	}

	// Формируем полный путь к папке
	var folderPath string
	if req.Folder == "projects" {
		folderPath = state.projectsDir
	} else {
		folderPath = req.Folder
	}

	// Открываем проводник
	cmd := exec.Command("explorer.exe", folderPath)
	if err := cmd.Start(); err != nil {
		log.Printf("Ошибка открытия проводника: %v", err)
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusInternalServerError)
		return
	}

	log.Printf("Открыт проводник: %s", folderPath)
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

// handleOpenFileDialog — открытие диалога выбора файлов.
func handleOpenFileDialog(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, `{"error":"failed to read body"}`, http.StatusBadRequest)
		return
	}

	var fileReq FileDialogRequest
	if err := json.Unmarshal(body, &fileReq); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusBadRequest)
		return
	}

	var filters []string
	if len(fileReq.Filters) > 0 {
		filters = fileReq.Filters
	} else {
		filters = []string{"png", "jpg", "jpeg", "bmp", "webp"}
	}

	paths, cancelled, err := openFileDialogWindows(fileReq.Title, filters, fileReq.Multiple)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusInternalServerError)
		return
	}

	resp := FileDialogResponse{
		ID:        fileReq.ID,
		Cancelled: cancelled,
		Paths:     paths,
	}
	log.Printf("FileDialog response: cancelled=%v paths=%v", resp.Cancelled, resp.Paths)
	json.NewEncoder(w).Encode(resp)
}

// handleSaveFileDialog — открытие диалога сохранения.
func handleSaveFileDialog(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, `{"error":"failed to read body"}`, http.StatusBadRequest)
		return
	}

	var fileReq FileDialogRequest
	if err := json.Unmarshal(body, &fileReq); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusBadRequest)
		return
	}

	var filters []string
	if len(fileReq.Filters) > 0 {
		filters = fileReq.Filters
	} else {
		filters = []string{"json"}
	}

	path, cancelled, err := saveFileDialogWindows(fileReq.Title, filters)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusInternalServerError)
		return
	}

	resp := FileDialogResponse{
		ID:        fileReq.ID,
		Cancelled: cancelled,
		Paths:     []string{},
	}
	if !cancelled && path != "" {
		resp.Paths = []string{path}
	}
	log.Printf("SaveFileDialog response: cancelled=%v paths=%v", resp.Cancelled, resp.Paths)
	json.NewEncoder(w).Encode(resp)
}

// loadProjectList — загружает список проектов.
func loadProjectList(folder string) []map[string]string {
	entries, _ := os.ReadDir(folder)
	var projects []map[string]string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			name := strings.TrimSuffix(e.Name(), ".json")
			projects = append(projects, map[string]string{"name": name, "file": e.Name()})
		}
	}
	return projects
}

// openFileDialogWindows — открывает диалог выбора файлов через PowerShell.
func openFileDialogWindows(title string, filters []string, multiple bool) ([]string, bool, error) {
	filterParts := make([]string, 0, len(filters))
	for _, ext := range filters {
		filterParts = append(filterParts, fmt.Sprintf("%s files|*.%s", strings.ToUpper(ext), ext))
	}
	filterParts = append(filterParts, "All files|*.*")
	filterStr := strings.Join(filterParts, ";")

	psScript := fmt.Sprintf(`
		Add-Type -AssemblyName System.Windows.Forms
		$fd = New-Object System.Windows.Forms.OpenFileDialog
		$fd.Title = "%s"
		$fd.Filter = "%s"
		$fd.Multiselect = %s
		$result = $fd.ShowDialog()
		if ($result -eq "OK") {
			if ($fd.Multiselect) { $fd.FileNames -join "|" } else { $fd.FileName }
		}
	`,
		strings.ReplaceAll(title, `"`, `""`),
		strings.ReplaceAll(filterStr, `"`, `""`),
		strings.ToLower(fmt.Sprintf("%t", multiple)),
	)

	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", psScript)
	output, err := cmd.Output()
	if err != nil {
		return []string{}, false, nil
	}

	result := strings.TrimSpace(string(output))
	if result == "" {
		return []string{}, true, nil
	}

	if multiple {
		paths := strings.Split(result, "|")
		var cleanPaths []string
		for _, p := range paths {
			p = strings.TrimSpace(p)
			if p != "" {
				cleanPaths = append(cleanPaths, p)
			}
		}
		return cleanPaths, false, nil
	}

	return []string{result}, false, nil
}

// saveFileDialogWindows — открывает диалог сохранения.
func saveFileDialogWindows(title string, filters []string) (string, bool, error) {
	filterParts := make([]string, 0, len(filters))
	for _, ext := range filters {
		filterParts = append(filterParts, fmt.Sprintf("%s files|*.%s", strings.ToUpper(ext), ext))
	}
	filterParts = append(filterParts, "All files|*.*")
	filterStr := strings.Join(filterParts, ";")

	psScript := fmt.Sprintf(`
		Add-Type -AssemblyName System.Windows.Forms
		$fd = New-Object System.Windows.Forms.SaveFileDialog
		$fd.Title = "%s"
		$fd.Filter = "%s"
		$result = $fd.ShowDialog()
		if ($result -eq "OK") { $fd.FileName }
	`,
		strings.ReplaceAll(title, `"`, `""`),
		strings.ReplaceAll(filterStr, `"`, `""`),
	)

	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", psScript)
	output, err := cmd.Output()
	if err != nil {
		return "", false, nil
	}

	result := strings.TrimSpace(string(output))
	if result == "" {
		return "", true, nil
	}

	return result, false, nil
}

// handleUploadFile — загружает файл на сервер.
func handleUploadFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	if currentProjectPath == "" {
		http.Error(w, `{"error":"no project loaded"}`, http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Создаём папку assets в проекте
	projectDir := filepath.Dir(currentProjectPath)
	assetsDir := filepath.Join(projectDir, "assets")
	if err := os.MkdirAll(assetsDir, 0755); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusInternalServerError)
		return
	}

	// Сохраняем файл
	safeName := sanitizeFilename(header.Filename)
	destPath := filepath.Join(assetsDir, safeName)

	dest, err := os.Create(destPath)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusInternalServerError)
		return
	}
	defer dest.Close()

	if _, err := io.Copy(dest, file); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusInternalServerError)
		return
	}

	log.Printf("Файл загружен: %s -> %s", header.Filename, destPath)
	json.NewEncoder(w).Encode(map[string]string{"path": destPath})
}

// sanitizeFilename — убирает опасные символы из имени файла.
func sanitizeFilename(name string) string {
	name = filepath.Base(name)
	name = strings.ReplaceAll(name, "\\", "_")
	name = strings.ReplaceAll(name, "/", "_")
	name = strings.ReplaceAll(name, ":", "_")
	return name
}

// handleLoadImage — загружает изображение и возвращает data URL.
func handleLoadImage(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, `{"error":"failed to read body"}`, http.StatusBadRequest)
		return
	}

	var req struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusBadRequest)
		return
	}

	if req.Path == "" {
		http.Error(w, `{"error":"missing path"}`, http.StatusBadRequest)
		return
	}

	data, err := os.ReadFile(req.Path)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusInternalServerError)
		return
	}

	// Определяем MIME тип
	ext := strings.ToLower(filepath.Ext(req.Path))
	mimeType := mime.TypeByExtension(ext)
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	encoded := base64.StdEncoding.EncodeToString(data)
	dataURL := fmt.Sprintf("data:%s;base64,%s", mimeType, encoded)

	result := map[string]string{
		"dataURL": dataURL,
		"path":    req.Path,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
