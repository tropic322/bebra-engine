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

	"bebra-engine-go/internal/scene"
	pkgscene "bebra-engine-go/pkg/scene"
)

// editorState хранит текущее состояние редактора.
type editorState struct {
	currentScene *pkgscene.Scene
	viewportImg  image.Image
	assetPaths   []string
}

func main() {
	a := app.NewWithID("bebra-engine-go-editor")
	w := a.NewWindow("Bebravnov Editor")
	w.Resize(fyne.NewSize(1400, 900))

	state := &editorState{
		currentScene: scene.NewScene("default"),
	}

	// --- Setup file logging ---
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
	} else {
		fmt.Printf("Ошибка создания лог-файла: %v\n", err)
	}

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
			// Проверяем, не отменил ли пользователь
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
		}, w).Show()
	})

	// Список загруженных изображений с возможностью кликнуть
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
				dialog.ShowError(fmt.Errorf("Неподдерживаемый формат файла. Используйте PNG, JPG, BMP, WEBP"), w)
				return
			}

			loadImageIntoViewport(uri.Path())
		}, w).Show()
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
		}, w).Show()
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
				dialog.ShowError(err, w)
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
		}, w).Show()
	})

	previewBtn := widget.NewButton("Предпросмотр", func() {
		if state.viewportImg == nil {
			log.Println("Нет изображения для предпросмотра")
			return
		}
		previewWin := a.NewWindow("Предпросмотр")
		previewImg := canvas.NewImageFromImage(state.viewportImg)
		previewImg.FillMode = canvas.ImageFillOriginal
		previewWin.SetContent(container.NewCenter(previewImg))
		previewWin.Resize(fyne.NewSize(1280, 720))
		previewWin.Show()
		log.Println("Открыто окно предпросмотра")
	})

	// --- Toolbar bar ---
	toolbar := container.NewHBox(newSceneBtn, addBackgroundBtn, saveBtn, loadBtn, previewBtn)

	// --- Layout ---
	content := container.NewBorder(
		toolbar,
		nil,
		assetBrowser,
		nil,
		viewportArea,
	)

	w.SetContent(content)
	w.ShowAndRun()

	log.Println("=== Editor closed ===")
}
