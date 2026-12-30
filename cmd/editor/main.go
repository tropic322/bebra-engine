package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"

	"bebra-engine-go/internal/project"
	"bebra-engine-go/internal/scene"
	pkgscene "bebra-engine-go/pkg/scene"
)

// editorState хранит текущее состояние редактора.
type editorState struct {
	currentProject *pkgscene.Project
	currentScene   *pkgscene.Scene
	viewportImg    image.Image
	assetPaths     []string
}

type editor struct {
	a             fyne.App
	w             fyne.Window
	state         *editorState
	logFile       *os.File
	currentScreen fyne.CanvasObject
}

func main() {
	a := app.NewWithID("bebra-engine-go-editor")
	w := a.NewWindow("Bebravnov Editor")
	w.Resize(fyne.NewSize(1600, 1000))

	e := &editor{
		a: a,
		w: w,
		state: &editorState{
			currentScene: scene.NewScene("default"),
		},
	}

	// Setup file logging
	logDir := filepath.Join(filepath.Dir(os.Args[0]), "log")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		fmt.Printf("Ошибка создания папки log: %v\n", err)
	}
	logFile, err := os.OpenFile(filepath.Join(logDir, fmt.Sprintf("editor_%s.log", time.Now().Format("2006-01-02_15-04-05"))), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err == nil {
		mw := io.MultiWriter(os.Stdout, logFile)
		log.SetOutput(mw)
		log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
		log.Println("=== Editor started ===")
		e.logFile = logFile
	} else {
		fmt.Printf("Ошибка создания лог-файла: %v\n", err)
	}

	// Show main menu
	e.showMainMenu()

	w.SetContent(e.currentScreen)
	w.ShowAndRun()

	if e.logFile != nil {
		e.logFile.Close()
	}
	log.Println("=== Editor closed ===")
}

// showMainMenu — показывает стартовое меню.
func (e *editor) showMainMenu() {
	log.Println("Показано главное меню")

	// Папка для проектов
	projectsDir := filepath.Join(filepath.Dir(os.Args[0]), "projects")
	if err := os.MkdirAll(projectsDir, 0755); err != nil {
		log.Printf("Ошибка создания папки projects: %v", err)
	}

	// Кнопка "Создать проект"
	createBtn := widget.NewButton("Создать проект", func() {
		log.Println("Нажата кнопка 'Создать проект'")
		// Создаём новый сценарий
		projectName := fmt.Sprintf("project_%d", time.Now().Unix())
		e.state.currentProject = project.NewDefault(projectName)

		// Сохраняем проект на диск
		projectPath := filepath.Join(projectsDir, projectName+".json")
		if err := project.Save(e.state.currentProject, projectPath); err != nil {
			log.Printf("Ошибка сохранения проекта: %v", err)
			dialog.ShowError(err, e.w)
			return
		}
		log.Printf("Проект создан и сохранён: %s", projectPath)

		// Показываем экран редактора
		e.showEditorScreen()
	})
	createBtn.Resize(fyne.NewSize(300, 50))

	// Кнопка "Загрузить проект"
	loadBtn := widget.NewButton("Загрузить проект", func() {
		log.Println("Нажата кнопка 'Загрузить проект'")

		// Папка для проектов
		projectsDir := filepath.Join(filepath.Dir(os.Args[0]), "projects")

		fd := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil {
				log.Printf("Ошибка открытия диалога: %v", err)
				return
			}
			if reader == nil {
				log.Println("Пользователь отменил выбор файла")
				return
			}
			defer reader.Close()
			data, err := os.ReadFile(filepath.FromSlash(reader.URI().Path()))
			if err != nil {
				log.Printf("Ошибка чтения: %v", err)
				return
			}
			var p pkgscene.Project
			if err := json.Unmarshal(data, &p); err != nil {
				log.Printf("Ошибка парсинга JSON: %v", err)
				dialog.ShowError(err, e.w)
				return
			}
			e.state.currentProject = &p
			log.Printf("Проект загружен: %s", p.Name)

			// Если есть сцены, загружаем первую
			if len(p.Scenes) > 0 {
				var firstSceneID string
				for id := range p.Scenes {
					firstSceneID = id
					break
				}
				e.state.currentScene = p.Scenes[firstSceneID]
				log.Printf("Загружена сцена: %s", firstSceneID)

				// Если у сцены есть фон, загружаем его
				if e.state.currentScene.Background != nil && e.state.currentScene.Background.ImagePath != "" {
					imgData, err := os.ReadFile(e.state.currentScene.Background.ImagePath)
					if err == nil {
						img, _, err := image.Decode(bytes.NewReader(imgData))
						if err == nil {
							e.state.viewportImg = img
							log.Printf("Фон сцены загружен: %s", e.state.currentScene.Background.ImagePath)
						}
					} else {
						log.Printf("Файл фона не найден: %s", e.state.currentScene.Background.ImagePath)
					}
				}
			}

			// Показываем экран редактора
			e.showEditorScreen()
		}, e.w)
		if lister, err := storage.ListerForURI(storage.NewFileURI(projectsDir)); err == nil {
			fd.SetLocation(lister)
		}
		fd.Show()
	})
	loadBtn.Resize(fyne.NewSize(300, 50))

	// Кнопка "Выйти"
	quitBtn := widget.NewButton("Выйти", func() {
		log.Println("Нажата кнопка 'Выйти'")
		e.a.Quit()
	})
	quitBtn.Resize(fyne.NewSize(300, 50))

	// Заголовок
	title := widget.NewLabel("Bebravnov Editor\nВизуальный редактор сцен")
	title.Alignment = fyne.TextAlignCenter
	title.Wrapping = fyne.TextWrapWord

	// Центрируем кнопки
	buttonBox := container.NewVBox(
		container.NewCenter(createBtn),
		container.NewCenter(loadBtn),
		container.NewCenter(quitBtn),
	)

	// Основной контент
	content := container.NewVBox(
		container.NewCenter(title),
		container.NewCenter(buttonBox),
	)

	e.currentScreen = content
	e.w.SetContent(content)
}

// showEditorScreen — показывает экран редактора сцен.
func (e *editor) showEditorScreen() {
	log.Println("Показан экран редактора сцен")

	state := e.state

	// --- Helper function ---
	var viewportArea *fyne.Container
	var updateContent func()
	viewportPlaceholder := widget.NewLabel("Viewport — нажмите 'Добавить фон' или кликните по изображению слева")
	viewportPlaceholder.Alignment = fyne.TextAlignCenter
	viewportPlaceholder.Wrapping = fyne.TextWrapWord

	loadImageIntoViewport := func(path string) {
		log.Printf("Загрузка изображения в viewport: %s", path)
		data, err := os.ReadFile(path)
		if err != nil {
			log.Printf("Ошибка чтения файла: %v", err)
			return
		}

		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			log.Printf("Ошибка декодирования изображения: %v", err)
			return
		}

		// Определяем размер рабочей области (всегда 1024x576)
		state.viewportImg = img
		state.currentScene.Background = &pkgscene.Background{
			ImagePath: path,
			Position:  "center",
			Scale:     1.0,
		}

		// Создаём изображение с ограниченным размером
		viewportImage := canvas.NewImageFromImage(img)
		viewportImage.FillMode = canvas.ImageFillStretch
		viewportImage.SetMinSize(fyne.NewSize(1024, 576))
		viewportArea = container.NewMax(viewportImage)
		log.Printf("Изображение успешно загружено в viewport: %s", path)

		// Обновляем контент
		updateContent()
	}

	// --- Asset Browser (левая панель) ---
	assetLabel := widget.NewLabel("Нет изображений\nНажмите 'Загрузить'")

	loadAssetsBtn := widget.NewButton("Загрузить изображения", func() {
		dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil {
				log.Printf("Ошибка открытия диалога: %v", err)
				return
			}
			if reader == nil {
				log.Println("Пользователь отменил выбор файла")
				return
			}
			defer reader.Close()
			uri := reader.URI()
			state.assetPaths = append(state.assetPaths, uri.Path())
			assetLabel.SetText("Загружено изображений: " + string(rune(len(state.assetPaths)+48)))
			assetLabel.Refresh()
			log.Printf("Изображение добавлено в список: %s", uri.Path())
		}, e.w).Show()
	})

	// Список загруженных изображений
	assetList := widget.NewList(
		func() int { return len(state.assetPaths) },
		func() fyne.CanvasObject {
			return widget.NewLabel("placeholder")
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if label, ok := obj.(*widget.Label); ok {
				label.Text = filepath.Base(state.assetPaths[id])
				label.Refresh()
			}
		},
	)
	assetList.OnSelected = func(id widget.ListItemID) {
		if id < len(state.assetPaths) {
			loadImageIntoViewport(state.assetPaths[id])
		}
	}

	// Список сцен проекта
	sceneListLabel := widget.NewLabel("Сцены в проекте:")
	sceneList := widget.NewList(
		func() int {
			if state.currentProject == nil {
				return 0
			}
			return len(state.currentProject.Scenes)
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("placeholder")
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if label, ok := obj.(*widget.Label); ok {
				var sceneName string
				var idx int
				for name := range state.currentProject.Scenes {
					if idx == int(id) {
						sceneName = name
						break
					}
					idx++
				}
				label.Text = sceneName
				label.Refresh()
			}
		},
	)
	// Устанавливаем размер списка
	sceneList.Resize(fyne.NewSize(250, 400))
	sceneList.OnSelected = func(listID widget.ListItemID) {
		if state.currentProject == nil {
			return
		}
		// Получаем ID сцены по индексу
		var sceneID string
		var idx int
		for id := range state.currentProject.Scenes {
			if idx == int(listID) {
				sceneID = id
				break
			}
			idx++
		}
		if sceneID == "" {
			return
		}
		// Устанавливаем текущую сцену
		state.currentScene = state.currentProject.Scenes[sceneID]
		log.Printf("Выбрана сцена: %s", sceneID)

		// Загружаем фон сцены
		if state.currentScene.Background != nil && state.currentScene.Background.ImagePath != "" {
			loadImageIntoViewport(state.currentScene.Background.ImagePath)
		} else {
			state.viewportImg = nil
			viewportArea = container.NewMax(viewportPlaceholder)
			updateContent()
		}
	}

	// Создаём контейнеры для списков с явным размером
	assetListContainer := container.NewScroll(assetList)
	assetListContainer.Resize(fyne.NewSize(300, 150))

	sceneListContainer := container.NewScroll(sceneList)
	sceneListContainer.Resize(fyne.NewSize(300, 200))

	assetBrowser := container.NewVBox(
		loadAssetsBtn,
		widget.NewSeparator(),
		assetLabel,
		widget.NewLabel("Список изображений:"),
		assetListContainer,
		widget.NewSeparator(),
		sceneListLabel,
		sceneListContainer,
	)

	// --- Viewport area ---
	viewportArea = container.NewMax(viewportPlaceholder)

	// --- Toolbar ---
	backBtn := widget.NewButton("← Меню", func() {
		log.Println("Возврат в главное меню")
		e.showMainMenu()
	})

	newSceneBtn := widget.NewButton("Создать сцену", func() {
		if state.currentProject == nil {
			log.Println("Сначала создайте или загрузите сценарий")
			return
		}
		// Создаём новую сцену и добавляем в проект
		sceneID := fmt.Sprintf("scene_%d", len(state.currentProject.Scenes)+1)
		newScene := scene.NewScene(sceneID)
		state.currentProject.Scenes[sceneID] = newScene
		state.currentScene = newScene
		state.viewportImg = nil
		// Сбрасываем viewport к placeholder
		viewportArea = container.NewMax(viewportPlaceholder)
		log.Printf("Сцена создана и добавлена в проект: %s", sceneID)

		// Обновляем список сцен и контент
		sceneList.Refresh()
		updateContent()
	})

	addBackgroundBtn := widget.NewButton("Добавить фон", func() {
		dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil {
				log.Printf("Ошибка открытия диалога: %v", err)
				return
			}
			if reader == nil {
				log.Println("Пользователь отменил выбор файла")
				return
			}
			defer reader.Close()
			uri := reader.URI()
			ext := filepath.Ext(uri.Path())
			allowedExts := map[string]bool{
				".png": true, ".jpg": true, ".jpeg": true,
				".bmp": true, ".webp": true,
			}
			if !allowedExts[ext] {
				log.Printf("Неподдерживаемый формат: %s", ext)
				dialog.ShowError(fmt.Errorf("Неподдерживаемый формат файла. Используйте PNG, JPG, BMP, WEBP"), e.w)
				return
			}

			loadImageIntoViewport(uri.Path())
		}, e.w).Show()
	})

	saveBtn := widget.NewButton("Сохранить проект", func() {
		if state.currentProject == nil {
			log.Println("Нет активного проекта")
			return
		}
		// Сохраняем текущую сцену в проект
		if state.currentScene != nil {
			// Обновляем фон в текущей сцене
			if state.viewportImg != nil && state.currentScene.Background != nil {
				state.currentScene.Background.ImagePath = state.currentScene.Background.ImagePath
			}
		}

		// Находим проект на диске
		projectsDir := filepath.Join(filepath.Dir(os.Args[0]), "projects")
		projectPath := filepath.Join(projectsDir, state.currentProject.ID+".json")

		if err := project.Save(state.currentProject, projectPath); err != nil {
			log.Printf("Ошибка сохранения проекта: %v", err)
			dialog.ShowError(err, e.w)
			return
		}
		log.Printf("Проект сохранён: %s (%d сцен)", projectPath, len(state.currentProject.Scenes))
	})

	previewBtn := widget.NewButton("Предпросмотр", func() {
		if state.viewportImg == nil {
			log.Println("Нет изображения для предпросмотра")
			return
		}
		previewWin := e.a.NewWindow("Предпросмотр")
		previewImg := canvas.NewImageFromImage(state.viewportImg)
		previewImg.FillMode = canvas.ImageFillOriginal
		previewWin.SetContent(container.NewCenter(previewImg))
		previewWin.Resize(fyne.NewSize(1280, 720))
		previewWin.Show()
		log.Println("Открыто окно предпросмотра")
	})

	// --- Функция для обновления контента ---
	updateContent = func() {
		toolbar := container.NewHBox(backBtn, newSceneBtn, addBackgroundBtn, saveBtn, previewBtn)
		content := container.NewBorder(
			toolbar,
			nil,
			assetBrowser,
			nil,
			viewportArea,
		)
		e.currentScreen = content
		e.w.SetContent(content)
	}

	// Инициализируем контент
	updateContent()
}
