# Контекст проекта Bebravnov — Визуальный редактор + плеер для визуальных новелл на Go

## 📌 Общие сведения

**Цель:** Создать движок для визуальных новелл с визуальным редактором сцен и плеером для воспроизведения.

**Технологии:**
- **Язык:** Go
- **Редактор:** Fyne (визуальный UI, drag-and-drop)
- **Плеер:** Ebitengine (2D рендеринг + аудио)
- **Формат данных:** JSON

**Создатель:** Пользователь без знаний Go (собирает сцены в редакторе)
**Потребитель:** Игрок (получает только плеер + ресурсы)

---

## 🏗 Архитектура проекта

```
bebravnov/
├── cmd/
│   ├── editor/               # ВИЗУАЛЬНЫЙ РЕДАКТОР (drag-and-drop)
│   │   └── main.go
│   └── player/               # ПРОИГРЫВАТЕЛЬ (запуск сцен)
│       └── main.go
│
├── internal/
│   ├── engine/               # ОБЩЕЕ ядро
│   │   ├── app.go            # главный цикл
│   │   ├── screen.go         # система экранов
│   │   └── input.go          # единая система ввода
│   │
│   ├── scene/                # система сценариев
│   │   ├── parser.go         # парсер JSON
│   │   ├── scene.go          # структура сцены
│   │   └── runner.go         # выполнение сцены
│   │
│   ├── state/                # система переменных
│   │   └── variables.go
│   │
│   ├── save/                 # система сохранений
│   │   ├── manager.go
│   │   ├── slot.go
│   │   └── serializer.go
│   │
│   ├── localization/         # локализация
│   │   ├── locale.go
│   │   ├── translator.go
│   │   └── locales/
│   │       ├── en.json
│   │       └── ru.json
│   │
│   ├── resource/             # загрузка ресурсов
│   │   ├── loader.go
│   │   ├── sprite.go
│   │   ├── background.go
│   │   └── audio.go
│   │
│   └── editor/               # ЛОГИКА РЕДАКТОРА
│       ├── project.go
│       ├── inspector.go
│       ├── hierarchy.go
│       ├── toolbar.go
│       ├── asset_browser.go
│       └── undo_redo.go
│
├── pkg/                      # публичный API
│   └── scene/
│       ├── types.go          # Scene, Node, Character, Choice
│       └── serializer.go     # JSON сериализация
│
├── assets/                   # ресурсы для демо
│   ├── bg/
│   ├── sprites/
│   ├── music/
│   ├── sfx/
│   └── scenes/
│
├── go.mod
└── README.md
```

---

## 📦 Структура дистрибутива

### Редактор (для создателя)
```
editor/
├── editor.exe                # запускаемый файл
└── resources/
    ├── fonts/                # шрифты по умолчанию
    ├── themes/               # темы UI
    └── default_scenes/       # шаблоны
```

### Плеер (для разработчика)
```
player/
├── start.exe                 # запускаемый файл
└── resources/
    ├── fonts/
    ├── bg/
    ├── sprites/
    ├── music/
    ├── sfx/
    └── scenes/
```

### Готовая игра (дистрибутив — result/)
```
result/
├── start.exe                 # плеер для игрока
├── resources/
│   ├── fonts/
│   ├── bg/
│   ├── sprites/
│   ├── music/
│   ├── sfx/
│   └── scenes/
└── saves/                    # сохранения (создаются автоматически)
    ├── autosave.json
    └── slot_1.json ... slot_5.json
```

**Правила:**
- Игрок получает **только** папку `result/` — не знает про editor
- В `main/` только `.exe` и `resources/`
- После экспорта из редактора: `result/start.exe` + `result/resources/`

---

## 📄 Форматы данных

### Формат проекта (project.json)
```json
{
  "project": "my_visual_novel",
  "version": "1.0",
  "settings": {
    "windowWidth": 1280,
    "windowHeight": 720,
    "defaultFont": "resources/fonts/default.ttf",
    "defaultFontSize": 24
  },
  "scenes": ["scenes/chapter_1.json", "scenes/chapter_2.json"],
  "assets": {
    "backgrounds": ["resources/bg/classroom.png"],
    "characters": [
      {
        "id": "hero",
        "sprite": "resources/sprites/hero.png",
        "emojis": {
          "happy": "resources/sprites/hero_happy.png"
        }
      },
      {
        "id": "girl",
        "sprite": "resources/sprites/girl.png"
      }
    ],
    "music": ["resources/music/chill.mp3"],
    "sfx": ["resources/sfx/click.wav"]
  }
}
```

### Формат сцены (scene.json)
```json
{
  "id": "chapter_1",
  "background": "resources/bg/classroom.png",
  "music": "resources/music/chill.mp3",
  "characters": {
    "hero": { "sprite": "resources/sprites/hero.png", "defaultPos": "center" },
    "girl": { "sprite": "resources/sprites/girl.png", "defaultPos": "right" }
  },
  "nodes": {
    "start": {
      "speaker": "hero",
      "text": "dialogue.hero.greeting",
      "next": "node_2"
    },
    "node_2": {
      "speaker": "girl",
      "text": "dialogue.girl.greeting",
      "choices": [
        {
          "text": "dialogue.choice.curious",
          "next": "node_3a",
          "set": { "curious": true },
          "if": {}
        },
        {
          "text": "dialogue.choice.leave",
          "next": "node_3b",
          "set": {},
          "if": {}
        }
      ]
    },
    "node_3a": {
      "speaker": "hero",
      "text": "dialogue.hero.curious",
      "next": "end"
    },
    "node_3b": {
      "speaker": "girl",
      "text": "dialogue.girl.stay",
      "next": "start"
    },
    "end": {
      "speaker": "",
      "text": "",
      "transition": { "type": "fade", "target": "main_menu" }
    }
  }
}
```

### Формат сохранения (autosave.json / slot_N.json)
```json
{
  "slot": 1,
  "type": "manual",
  "date": "2026-12-29T15:30:00Z",
  "scene": "chapter_1",
  "node": "node_2",
  "variables": {
    "curious": true
  },
  "history": ["start", "node_2"]
}
```

### Формат локализации (ru.json / en.json)
```json
{
  "dialogue": {
    "hero": {
      "greeting": "Привет! Это моя история.",
      "curious": "Расскажи мне об этом месте."
    },
    "girl": {
      "greeting": "Привет! Рада тебя видеть.",
      "stay": "Подожди! У меня есть предложение."
    },
    "choice": {
      "curious": "Что здесь происходит?",
      "leave": "Мне нужно идти."
    }
  },
  "ui": {
    "new_game": "Новая игра",
    "load_game": "Загрузить",
    "save": "Сохранить",
    "load": "Загрузить",
    "quit": "Выйти",
    "pause": "Пауза",
    "resume": "Продолжить",
    "save_slot": "Слот {N}",
    "autosave": "Автосохранение"
  }
}
```

---

## 🎯 Ключевые компоненты

### 1. Редактор (Editor) — Fyne UI

**Интерфейс:**
- **Toolbar** (сверху): новая сцена, сохранить, предпросмотр, экспорт
- **Hierarchy** (слева): дерево нод сцены
- **Viewport** (центр): превью сцены в реальном времени
- **Inspector** (справа): панель свойств выбранного элемента
- **Asset Browser** (ниже): браузер ресурсов с превью

**Функции:**
- Drag & drop из Asset Browser на Viewport
- Перетаскивание элементов мышью на Viewport
- Настройка позиций (left/center/right)
- Настройка условий для кнопок (`variable == value`, `variable > number`)
- Undo/Redo (Ctrl+Z / Ctrl+Y)
- Экспорт в `result/` (копирует player.exe + resources + scenes)

### 2. Плеер (Player) — Ebitengine

**Экраны:**
- `MainMenu` → `GameScreen` → `PauseScreen`
- Stack-based система
- Fade-переходы между экранами

**UI компоненты:**
- **Button**: hover state, click
- **TextBox**: typewriter-эффект, автоскролл
- **Choice**: вертикальные кнопки выбора
- **CharacterSprite**: отображение + эмоции

**Система сохранений:**
- **Автосейв**: после каждого выбора / перехода на новую ноду → `saves/autosave.json`
- **Ручные слоты**: 5 слотов → `saves/slot_1.json` ... `saves/slot_5.json`
- Метаданные: дата, время, название сцены, прогресс
- Загрузка из меню паузы

**Локализация:**
- Файлы: `locales/en.json`, `locales/ru.json`
- Ключи в сценах: `dialogue.hero.greeting`
- Переключение языка в настройках
- UTF-8 поддержка

---

## 📋 Этапы реализации (статус)

### ⏳ Phase 1: Фундамент (общие типы + JSON сериализация)
- [ ] Инициализация Go-модуля
- [ ] Типы сцен: `Scene`, `Node`, `Character`, `Choice` (pkg/scene/types.go)
- [ ] JSON сериализация/десериализация (pkg/scene/serializer.go)
- [ ] Система переменных (internal/state/variables.go)
- [ ] Структура проекта (internal/editor/project.go)

**2026-12-29:** Организация и планирование. Код не пишем.

### ⏳ Phase 2: Локализация и сохранения
- [ ] Система локализации (locales, i18n ключи)
- [ ] Загрузка языковых файлов (en.json, ru.json)
- [ ] Функция `t("key")` для перевода
- [ ] Менеджер сохранений (автосейв + слоты)
- [ ] Сериализация сохранений в JSON
- [ ] Автосейв после каждого выбора
- [ ] Ручные слоты (5 слотов с метаданными)

### ⏳ Phase 3: Визуальный редактор (Editor)
- [ ] Инициализация Fyne UI (окно, меню, layout)
- [ ] Asset Browser — загрузка файлов, миниатюры, drag & drop
- [ ] Hierarchy — дерево нод сцены, перетаскивание, удаление
- [ ] Viewport — превью сцены в реальном времени
- [ ] Inspector — панель свойств (текст, позиции, условия)
- [ ] Toolbar — новая сцена, сохранить, предпросмотр
- [ ] Undo/Redo — история действий (Ctrl+Z / Ctrl+Y)
- [ ] Экспорт проекта в JSON
- [ ] Экспорт в result/ (player.exe + resources + scenes)

### ⏳ Phase 4: Плеер (Player) — базовый
- [ ] Инициализация Ebitengine (окно, игровой цикл)
- [ ] Система экранов (stack-based)
- [ ] Main Menu (новая игра, загрузить, выход)
- [ ] Загрузка сцены из JSON
- [ ] TextBox (typewriter-эффект)
- [ ] Отображение персонажей (спрайты, позиции)
- [ ] Локализация в UI (переключение языков)

### ⏳ Phase 5: Плеер — диалоги и выборы
- [ ] Обработка нод сцены (диалоги, переходы)
- [ ] Кнопки выбора (choices) с hover-эффектом
- [ ] Условия для выборов (`if`)
- [ ] Установка переменных (`set`)
- [ ] Фоны (backgrounds, fade transitions)
- [ ] Автосейв после выбора
- [ ] Ручные сохранения/загрузки (слоты)

### ⏳ Phase 6: Плеер — ресурсы и полировка
- [ ] Загрузка спрайтов персонажей
- [ ] Позиционирование (left/center/right)
- [ ] Анимации переходов (fade in/out)
- [ ] Музыка и SFX (ebiten/audio)
- [ ] Сохранение/загрузка статов в JSON

### ⏳ Phase 7: Сборка и дистрибутив
- [ ] Build-скрипты для editor и player
- [ ] Экспорт в result/ (автокопирование файлов)
- [ ] Структура дистрибутива: start.exe + resources/

### ⏳ Phase 8: Демо и документация
- [ ] Демо-сцена с 2 персонажами и ветвлением
- [ ] Demo-проект (assets + scenes)
- [ ] README: как создать сцену в редакторе, как запустить плеер
- [ ] README: формат JSON (для продвинутых)
- [ ] README: локализация и добавление языков

### ⏳ Phase 9: Дополнительно (по желанию)
- [ ] Автосохранение в редакторе
- [ ] Валидация сцен (проверка несуществующих нод)
- [ ] Импорт изображений (batch drag & drop)
- [ ] Поддержка анимированных спрайтов (spritesheets)
- [ ] Система достижений/ачивок

---

## 🚫 Правила проекта

1. **Структура вывода:** в `main/` только `.exe` и `resources/`
2. **Игрок не знает про editor:** получает только `result/`
3. **JSON — универсальный формат:** редактор пишет, плеер читает
4. **Локализация:** все тексты в сценах — ключи, перевод в `locales/`
5. **Сохранения:** автосейв + 5 слотов, всё в JSON
6. **Кроссплатформенность:** Fyne и Ebitengine работают на Windows/macOS/Linux

---

## 🔧 Библиотеки

```
github.com/hajimehoshi/ebiten/v2  # 2D движок (только player)
gopkg.in/yaml.v3                   # парсер (опционально)
fyne.io/fyne/v2                   # UI фреймворк (только editor)
```

---

## 📝 Инструкции для других агентов

**Порядок разработки:**
1. Сначала общие модули (`pkg/scene`, `internal/state`)
2. Потом редактор (`cmd/editor`)
3. Потом плеер (`cmd/player`)
4. Сборка и экспорт (`result/`)

**Важно:**
- Не трогать `result/` — это выходная папка
- Не трогать `editor/` и `player/` — это дистрибутивы
- Код писать только в `cmd/`, `internal/`, `pkg/`
- Все ресурсы в `resources/`
- Все сцены в `scenes/`

**Статус:**
- Файл `CONTEXT.md` — этот документ (обновлять при изменениях)
- Файл `plan.md` — детальная архитектура
- Сегодня (2026-12-29): только организация, код не пишем

---

## 📅 История решений

**2026-12-29:**
- Выбран Ebitengine для плеера (2D рендеринг + аудио)
- Выбран Fyne для редактора (визуальный UI, drag-and-drop)
- JSON как универсальный формат обмена
- Локализация через ключи в JSON файлах
- Сохранения: автосейв + 5 ручных слотов
- Структура: editor/ + player/ + result/
