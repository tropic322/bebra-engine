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
	case "loadProjectFile":
		handleLoadProjectFile(w, r)
	case "loadImage":
		handleLoadImage(w, r)
	case "uploadFile":
		handleUploadFile(w, r)
	default:
		http.Error(w, fmt.Sprintf(`{"error":"unknown method: %s"}`, method), http.StatusNotFound)
	}
}

// handleCreateProject — создание проекта в виде папки.
func handleCreateProject(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = fmt.Sprintf("project_%d", time.Now().Unix())
	}

	log.Printf("Создание проекта: %s", name)
	p := project.NewDefault(name)
	projectDir := filepath.Join(state.projectsDir, p.ID)
	if err := os.MkdirAll(projectDir, 0755); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusInternalServerError)
		return
	}
	resourcesDir := filepath.Join(projectDir, "resources")
	if err := os.MkdirAll(resourcesDir, 0755); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusInternalServerError)
		return
	}
	projectPath := filepath.Join(projectDir, p.ID+".json")
	if err := project.Save(p, projectPath); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusInternalServerError)
		return
	}
	log.Printf("Проект создан: %s", projectDir)

	state.projectList = loadProjectList(state.projectsDir)
	currentProjectPath = projectPath
	result := map[string]string{"path": projectPath, "id": p.ID, "name": p.Name}
	log.Printf("Returning project data: %v", result)
	json.NewEncoder(w).Encode(result)
}

// handleLoadProject — загрузка проекта из json.
func handleLoadProject(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	if path == "" {
		http.Error(w, `{"error":"missing path"}`, http.StatusBadRequest)
		return
	}

	// Проверяем наличие папки resources рядом с json
	projectDir := filepath.Dir(path)
	resourcesDir := filepath.Join(projectDir, "resources")
	if _, err := os.Stat(resourcesDir); os.IsNotExist(err) {
		http.Error(w, `{"error":"папка resources не найдена"}`, http.StatusBadRequest)
		return
	}

	log.Printf("Загрузка проекта: %s", path)
	p, err := project.Load(path)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusInternalServerError)
		return
	}
	log.Printf("Проект загружен: %s (%d сцен)", projectDir, len(p.Scenes))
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

	projectPath := currentProjectPath
	if err := project.Save(&p, projectPath); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusInternalServerError)
		return
	}
	log.Printf("Проект сохранён: %s (%d сцен)", projectPath, len(p.Scenes))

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

	if err := project.Save(&p, currentProjectPath); err != nil {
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

// handleLoadProjectFile — загружает проект из содержимого файла (от браузера).
func handleLoadProjectFile(w http.ResponseWriter, r *http.Request) {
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
		Content string `json:"content"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusBadRequest)
		return
	}

	if req.Content == "" {
		http.Error(w, `{"error":"missing content"}`, http.StatusBadRequest)
		return
	}

	// Парсим JSON проекта
	var p scene.Project
	if err := json.Unmarshal([]byte(req.Content), &p); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusBadRequest)
		return
	}

	// Проверяем, существует ли уже проект с таким ID
	projectDir := filepath.Join(state.projectsDir, p.ID)
	projectPath := filepath.Join(projectDir, p.ID+".json")

	// Если проект уже существует, используем существующую папку
	if _, err := os.Stat(projectDir); err == nil {
		// Проект существует, загружаем из существующей папки
		projectPath = filepath.Join(projectDir, p.ID+".json")
	} else {
		// Создаём новую папку проекта
		if err := os.MkdirAll(projectDir, 0755); err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusInternalServerError)
			return
		}
		resourcesDir := filepath.Join(projectDir, "resources")
		if err := os.MkdirAll(resourcesDir, 0755); err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusInternalServerError)
			return
		}
		// Сохраняем проект
		if err := project.Save(&p, projectPath); err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusInternalServerError)
			return
		}
	}

	log.Printf("Проект загружен из файла: %s", projectDir)
	currentProjectPath = projectPath

	// Возвращаем путь к проекту
	json.NewEncoder(w).Encode(map[string]string{"path": projectPath})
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

// openFileDialogWindows — открывает диалог выбора файлов через VBS.
func openFileDialogWindows(title string, filters []string, multiple bool) ([]string, bool, error) {
	// Создаём временный VBS скрипт
	vbsPath := filepath.Join(os.TempDir(), "browse_file.vbs")
	defer os.Remove(vbsPath)

	// Формируем фильтр
	filterStr := ""
	for _, ext := range filters {
		filterStr += fmt.Sprintf("%s files, *.%s|", strings.ToUpper(ext), ext)
	}
	filterStr += "Все файлы|*.*"

	vbsContent := fmt.Sprintf(`
		Dim objDialog
		Set objDialog = CreateObject("MSComDlg.CommonDialog")
		objDialog.Filter = "%s"
		objDialog.InitialDir = "C:\\"
		objDialog.DialogTitle = "%s"
		If %s Then
			objDialog.Flags = &H200
		End If
		result = objDialog.ShowOpen()
		If result Then
			If %s Then
				files = Split(objDialog.FileTitle, ",")
				For i = 0 To UBound(files)
					If files(i) <> "" Then
						WScript.Echo objDialog.FilePath & "," & files(i)
					End If
				Next
			Else
				WScript.Echo objDialog.FilePath & "," & objDialog.FileTitle
			End If
		End If
	`,
		strings.ReplaceAll(filterStr, `"`, `""`),
		strings.ReplaceAll(title, `"`, `""`),
		fmt.Sprintf("%t", multiple),
		fmt.Sprintf("%t", multiple),
	)

	if err := os.WriteFile(vbsPath, []byte(vbsContent), 0644); err != nil {
		return []string{}, false, err
	}

	cmd := exec.Command("cscript", "//Nologo", vbsPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("openFileDialogWindows error: %v, output: %s", err, string(output))
		return []string{}, false, nil
	}

	result := strings.TrimSpace(string(output))
	if result == "" {
		return []string{}, true, nil
	}

	if multiple {
		lines := strings.Split(result, "\n")
		var cleanPaths []string
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line != "" {
				// Разбираем "path,filename"
				lastComma := strings.LastIndex(line, ",")
				if lastComma > 0 {
					pathPart := line[:lastComma]
					namePart := line[lastComma+1:]
					cleanPaths = append(cleanPaths, filepath.Join(pathPart, namePart))
				}
			}
		}
		return cleanPaths, false, nil
	}

	// Разбираем "path,filename"
	lastComma := strings.LastIndex(result, ",")
	if lastComma > 0 {
		pathPart := result[:lastComma]
		namePart := result[lastComma+1:]
		return []string{filepath.Join(pathPart, namePart)}, false, nil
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

// handleUploadFile — копирует файл в resources/ проекта.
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

	// Папка resources в проекте
	projectDir := filepath.Dir(currentProjectPath)
	resourcesDir := filepath.Join(projectDir, "resources")
	if err := os.MkdirAll(resourcesDir, 0755); err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusInternalServerError)
		return
	}

	// Определяем имя файла
	safeName := sanitizeFilename(header.Filename)
	destPath := filepath.Join(resourcesDir, safeName)

	// Проверяем, есть ли уже файл с таким именем
	if _, err := os.Stat(destPath); err == nil {
		// Файл существует, генерируем уникальное имя с timestamp
		timestamp := time.Now().Unix()
		ext := filepath.Ext(safeName)
		base := strings.TrimSuffix(safeName, ext)
		uniqueName := fmt.Sprintf("%s_%d%s", base, timestamp, ext)
		destPath = filepath.Join(resourcesDir, uniqueName)
		log.Printf("Файл с таким именем уже существует, используем: %s", uniqueName)
	}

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

	// Возвращаем относительный путь
	relativePath := filepath.Join("resources", filepath.Base(destPath))
	log.Printf("Файл загружен: %s -> %s (относительный: %s)", header.Filename, destPath, relativePath)
	json.NewEncoder(w).Encode(map[string]string{"path": relativePath})
}

// sanitizeFilename — убирает опасные символы из имени файла.
func sanitizeFilename(name string) string {
	name = filepath.Base(name)
	name = strings.ReplaceAll(name, "\\", "_")
	name = strings.ReplaceAll(name, "/", "_")
	name = strings.ReplaceAll(name, ":", "_")
	return name
}

// handleLoadImage — загружает изображение из resources/ и возвращает data URL.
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

	// req.Path — относительный путь (например "resources/bg.png")
	// Преобразуем в абсолютный путь относительно текущей папки проекта
	projectDir := filepath.Dir(currentProjectPath)
	absPath := filepath.Join(projectDir, req.Path)

	data, err := os.ReadFile(absPath)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"%s"}`, html.EscapeString(err.Error())), http.StatusInternalServerError)
		return
	}

	// Определяем MIME тип
	ext := strings.ToLower(filepath.Ext(absPath))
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
