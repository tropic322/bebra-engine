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
	w.Resize(fyne.NewSize(1400, 900))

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

	// Кнопка "Создать сценарий"
	createBtn := widget.NewButton("Создать сценарий", func() {
		log.Println("Нажата кнопка 'Создать сценарий'")
		// Создаём новый сценарий
		projectName := fmt.Sprintf("project_%d", time.Now().Unix())
		e.state.currentProject = project.NewDefault(projectName)
		e.state.currentProject.ScenePaths = []string{}

		// Сохраняем проект на диск
		projectPath := filepath.Join(projectsDir, projectName+".json")
		if err := project.Save(e.state.currentProject, projectPath); err != nil {
			log.Printf("Ошибка сохранения проекта: %v", err)
			dialog.ShowError(err, e.w)
			return
		}
		log.Printf("Сценарий создан и сохранён: %s", projectPath)

		// Показываем экран редактора
		e.showEditorScreen()
	})
	createBtn.Resize(fyne.NewSize(300, 50))

	// Кнопка "Загрузить сценарий"
	loadBtn := widget.NewButton("Загрузить сценарий", func() {
		log.Println("Нажата кнопка 'Загрузить сценарий'")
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
			log.Printf("Сценарий загружен: %s", p.Name)
			// Показываем экран редактора
			e.showEditorScreen()
		}, e.w).Show()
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
}

// showEditorScreen — показывает экран редактора сцен.
func (e *editor) showEditorScreen() {
	log.Println("Показан экран редактора сцен")

	state := e.state

	// --- Helper function ---
	var viewportArea *fyne.Container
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

		state.viewportImg = img
		state.currentScene.Background = &pkgscene.Background{
			ImagePath: path,
			Position:  "center",
			Scale:     1.0,
		}

		viewportImage := canvas.NewImageFromImage(img)
		viewportImage.FillMode = canvas.ImageFillOriginal
		viewportArea = container.NewMax(viewportImage)
		log.Printf("Изображение успешно загружено в viewport: %s", path)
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

	assetBrowser := container.NewVBox(
		loadAssetsBtn,
		widget.NewSeparator(),
		assetLabel,
		widget.NewLabel("Список изображений:"),
		container.NewMax(assetList),
	)

	// --- Viewport area ---
	viewportArea = container.NewMax(viewportPlaceholder)

	// --- Toolbar ---
	backBtn := widget.NewButton("← Меню", func() {
		log.Println("Возврат в главное меню")
		e.showMainMenu()
	})

	newSceneBtn := widget.NewButton("Новая сцена", func() {
		state.currentScene = scene.NewScene("new_scene")
		state.viewportImg = nil
		viewportArea = container.NewMax(viewportPlaceholder)
		log.Println("Создана новая сцена")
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

	saveBtn := widget.NewButton("Сохранить", func() {
		dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
			if err != nil {
				log.Printf("Ошибка открытия диалога сохранения: %v", err)
				return
			}
			if writer == nil {
				log.Println("Пользователь отменил сохранение")
				return
			}
			defer writer.Close()
			data, err := json.MarshalIndent(state.currentScene, "", "  ")
			if err != nil {
				log.Printf("Ошибка сериализации: %v", err)
				return
			}
			writer.Write(data)
			log.Printf("Сцена сохранена: %s", writer.URI().Path())
		}, e.w).Show()
	})

	loadBtn := widget.NewButton("Загрузить сцену", func() {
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
			data, err := os.ReadFile(filepath.FromSlash(reader.URI().Path()))
			if err != nil {
				log.Printf("Ошибка чтения: %v", err)
				return
			}
			var s pkgscene.Scene
			if err := json.Unmarshal(data, &s); err != nil {
				log.Printf("Ошибка парсинга JSON: %v", err)
				dialog.ShowError(err, e.w)
				return
			}
			state.currentScene = &s
			log.Println("Сцена загружена из JSON")

			// Если есть фон, показываем его
			if state.currentScene.Background != nil {
				imgData, err := os.ReadFile(state.currentScene.Background.ImagePath)
				if err == nil {
					img, _, err := image.Decode(bytes.NewReader(imgData))
					if err == nil {
						state.viewportImg = img
						viewportImage := canvas.NewImageFromImage(img)
						viewportImage.FillMode = canvas.ImageFillOriginal
						viewportArea = container.NewMax(viewportImage)
						log.Printf("Фон из сцены загружен: %s", state.currentScene.Background.ImagePath)
					}
				}
			}
		}, e.w).Show()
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

	// --- Toolbar bar ---
	toolbar := container.NewHBox(backBtn, newSceneBtn, addBackgroundBtn, saveBtn, loadBtn, previewBtn)

	// --- Layout ---
	content := container.NewBorder(
		toolbar,
		nil,
		assetBrowser,
		nil,
		viewportArea,
	)

	e.currentScreen = content
}
