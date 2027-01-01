/**
 * main.js — HTTP API клиент для редактора
 * Общаеться с Go-бэкендом через HTTP API
 */

// ===== Состояние приложения =====
const AppState = {
    currentProject: null,
    currentProjectData: null,
    currentScene: null,
    currentSceneID: null,
    selectedSceneIndex: -1,
    apiBase: 'http://localhost:8765/api',
};

// ===== HTTP API Client =====
const API = {
    /**
     * GET запрос
     */
    async get(endpoint, params = {}) {
        const url = new URL(`${AppState.apiBase}/${endpoint}`);
        Object.entries(params).forEach(([key, value]) => {
            url.searchParams.append(key, value);
        });

        try {
            const response = await fetch(url.toString());
            if (!response.ok) {
                const text = await response.text();
                console.error(`API GET ${endpoint} error:`, response.status, text);
                try {
                    const json = JSON.parse(text);
                    throw new Error(json.error || `HTTP ${response.status}`);
                } catch {
                    throw new Error(`HTTP ${response.status}: ${text}`);
                }
            }
            const text = await response.text();
            if (!text) return null;
            try {
                return JSON.parse(text);
            } catch {
                return text;
            }
        } catch (err) {
            console.error(`API GET ${endpoint} failed:`, err);
            throw err;
        }
    },

    /**
     * POST запрос
     */
    async post(endpoint, data) {
        try {
            const response = await fetch(`${AppState.apiBase}/${endpoint}`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(data),
            });
            if (!response.ok) {
                const text = await response.text();
                console.error(`API POST ${endpoint} error:`, response.status, text);
                try {
                    const json = JSON.parse(text);
                    throw new Error(json.error || `HTTP ${response.status}`);
                } catch {
                    throw new Error(`HTTP ${response.status}: ${text}`);
                }
            }
            const text = await response.text();
            if (!text) return null;
            try {
                return JSON.parse(text);
            } catch {
                return text;
            }
        } catch (err) {
            console.error(`API POST ${endpoint} failed:`, err);
            throw err;
        }
    },

    /** Открыть диалог выбора файлов (через скрытый input) и загрузить на сервер */
    async openFileDialog(options = {}) {
        return new Promise((resolve) => {
            const input = document.createElement('input');
            input.type = 'file';
            input.multiple = options.multiple || false;

            // Конвертируем фильтры в accept атрибут
            const accept = (options.filters || ['png', 'jpg', 'jpeg', 'bmp', 'webp'])
                .map(f => '.' + f)
                .join(',');
            input.accept = accept;

            input.onchange = async () => {
                const files = Array.from(input.files);
                if (files.length === 0) {
                    resolve([]);
                    input.remove();
                    return;
                }

                try {
                    const paths = [];
                    for (const file of files) {
                        const formData = new FormData();
                        formData.append('file', file, file.name);

                        const response = await fetch(`${AppState.apiBase}/uploadFile`, {
                            method: 'POST',
                            body: formData,
                        });

                        if (!response.ok) {
                            const text = await response.text();
                            throw new Error(text);
                        }

                        const result = await response.json();
                        paths.push(result.path);
                    }
                    resolve(paths);
                } catch (err) {
                    console.error('Upload failed:', err);
                    alert('Ошибка загрузки файлов: ' + err.message);
                    resolve([]);
                }
                input.remove();
            };

            input.oncancel = () => {
                resolve([]);
                input.remove();
            };

            input.click();
        });
    },

    /** Открыть диалог выбора проекта (.json) — читает файл через браузер */
    openProjectDialog() {
        return new Promise((resolve) => {
            const input = document.createElement('input');
            input.type = 'file';
            input.accept = '.json';

            input.onchange = () => {
                const files = Array.from(input.files);
                if (files.length === 0) {
                    resolve([]);
                    input.remove();
                    return;
                }

                const file = files[0];
                const reader = new FileReader();
                reader.onload = (e) => {
                    // Отправляем содержимое файла на сервер
                    API.post('loadProjectFile', { content: e.target.result })
                        .then((result) => {
                            if (result && result.error) {
                                alert('Ошибка: ' + result.error);
                                resolve([]);
                            } else {
                                // Загружаем проект по пути
                                API.get('loadProject', { path: result.path })
                                    .then((project) => {
                                        if (project && project.error) {
                                            alert('Ошибка: ' + project.error);
                                            resolve([]);
                                        } else {
                                            AppState.currentProjectData = project;
                                            AppState.currentProject = project;
                                            UI.showToast(`Проект "${project.name}" загружен`);
                                            App.showEditor();
                                            resolve([]);
                                        }
                                    })
                                    .catch((err) => {
                                        console.error('Load project failed:', err);
                                        alert('Ошибка загрузки проекта: ' + err.message);
                                        resolve([]);
                                    });
                            }
                        })
                        .catch((err) => {
                            console.error('Load project file failed:', err);
                            alert('Ошибка загрузки проекта: ' + err.message);
                            resolve([]);
                        });
                };
                reader.readAsText(file);
                input.remove();
            };

            input.oncancel = () => {
                resolve([]);
                input.remove();
            };

            input.click();
        });
    },

    /** Открыть диалог сохранения файла (через Blob download) */
    async saveFileDialog(options = {}) {
        // Браузер не может сохранять произвольные файлы, только через download
        const name = prompt('Введите имя файла:', options.defaultName || 'project.json');
        if (!name) return null;
        return name;
    },
};

// ===== UI Helpers =====
const UI = {
    showScreen(screenID) {
        document.querySelectorAll('.screen').forEach(s => s.classList.remove('active'));
        const screen = document.getElementById(screenID);
        if (screen) screen.classList.add('active');
    },

    showModal(options) {
        const overlay = document.getElementById('modalOverlay');
        const title = document.getElementById('modalTitle');
        const body = document.getElementById('modalBody');
        const footer = document.getElementById('modalFooter');

        if (title) title.textContent = options.title || '';
        if (body) body.innerHTML = options.body || '';
        if (footer) {
            footer.innerHTML = '';
            if (options.buttons) {
                options.buttons.forEach(btn => {
                    const button = document.createElement('button');
                    button.className = `btn ${btn.class || 'btn-secondary'}`;
                    button.textContent = btn.text;
                    button.addEventListener('click', () => {
                        this.hideModal();
                        if (btn.action) btn.action();
                    });
                    footer.appendChild(button);
                });
            }
        }
        overlay.style.display = 'flex';
    },

    hideModal() {
        document.getElementById('modalOverlay').style.display = 'none';
    },

    showToast(message, type = 'info') {
        console.log(`[${type}] ${message}`);
    },

    createSceneItem(sceneID, index) {
        const div = document.createElement('div');
        div.className = 'scene-item';
        div.dataset.index = index;

        const icon = document.createElement('span');
        icon.className = 'icon';
        icon.textContent = '📄';

        const name = document.createElement('span');
        name.textContent = sceneID;

        div.appendChild(icon);
        div.appendChild(name);

        div.addEventListener('click', async () => {
            document.querySelectorAll('.scene-item').forEach(s => s.classList.remove('selected'));
            div.classList.add('selected');
            AppState.selectedSceneIndex = index;
            await UI.selectScene(sceneID);
        });

        return div;
    },

    async loadImageIntoViewport(path) {
        console.log('loadImageIntoViewport:', path);
        const img = document.getElementById('viewportImage');
        const placeholder = document.getElementById('viewportPlaceholder');

        if (!img || !path) {
            if (img) img.style.display = 'none';
            if (placeholder) placeholder.style.display = 'block';
            return;
        }

        try {
            const result = await API.post('loadImage', { path: path });
            console.log('Image loaded, dataURL length:', result?.dataURL?.length);
            if (result && result.dataURL) {
                img.src = result.dataURL;
                img.style.display = 'block';
                if (placeholder) placeholder.style.display = 'none';
            } else {
                console.error('No dataURL in response:', result);
                alert('Ошибка загрузки изображения');
            }
        } catch (err) {
            console.error('Failed to load image:', err);
            alert('Ошибка загрузки изображения: ' + err.message);
        }
    },

    async selectScene(sceneID) {
        AppState.currentSceneID = sceneID;
        if (AppState.currentProject && AppState.currentProject.scenes) {
            AppState.currentScene = AppState.currentProject.scenes[sceneID];
        }

        // Включаем кнопку "Добавить фон" когда сцена выбрана
        const btnAddBg = document.getElementById('btnAddBackground');
        if (btnAddBg) {
            btnAddBg.disabled = false;
        }

        // Загружаем фон сцены в viewport
        if (AppState.currentScene && AppState.currentScene.background && AppState.currentScene.background.imagePath) {
            console.log('Loading scene background:', AppState.currentScene.background.imagePath);
            await UI.loadImageIntoViewport(AppState.currentScene.background.imagePath);
        } else {
            console.log('No background for scene:', sceneID);
            const img = document.getElementById('viewportImage');
            const placeholder = document.getElementById('viewportPlaceholder');
            if (img) img.style.display = 'none';
            if (placeholder) placeholder.style.display = 'block';
        }

        if (SceneEditor) SceneEditor.updateInspector(AppState.currentScene);
    },
};

// ===== Инициализация =====
console.log('DOM loading...');

document.addEventListener('DOMContentLoaded', () => {
    console.log('Editor UI initialized - DOM loaded');
    console.log('btnCreateProject:', document.getElementById('btnCreateProject'));
    console.log('btnLoadProject:', document.getElementById('btnLoadProject'));

    // Главное меню — Создать проект
    const btnCreateProject = document.getElementById('btnCreateProject');
    if (btnCreateProject) {
        btnCreateProject.addEventListener('click', async () => {
            console.log('btnCreateProject clicked');
            const name = prompt('Введите название проекта:');
            if (!name) return;

            try {
                console.log('Creating project:', name);
                const result = await API.get('createProject', { name: name });
                console.log('Project created:', result);
                if (result && result.error) {
                    alert('Ошибка: ' + result.error);
                    return;
                }
                AppState.currentProjectData = result;
                AppState.currentProject = result;
                UI.showToast(`Проект "${name}" создан`);
                App.showEditor();
            } catch (err) {
                console.error('Create project failed:', err);
                alert('Ошибка создания проекта: ' + err.message);
            }
        });
    } else {
        console.error('btnCreateProject not found!');
    }

    // Главное меню — Загрузить проект
    const btnLoadProject = document.getElementById('btnLoadProject');
    if (btnLoadProject) {
        btnLoadProject.addEventListener('click', async () => {
            console.log('btnLoadProject clicked');
            try {
                const paths = await API.openProjectDialog();
                if (paths.length === 0) return;

                const result = await API.get('loadProject', { path: paths[0] });
                if (result && result.error) {
                    alert('Ошибка: ' + result.error);
                    return;
                }

                AppState.currentProjectData = result;
                AppState.currentProject = result;

                UI.showToast(`Проект "${result.name}" загружен`);
                App.showEditor();
            } catch (err) {
                console.error('Load project failed:', err);
                alert('Ошибка загрузки проекта: ' + err.message);
            }
        });
    } else {
        console.error('btnLoadProject not found!');
    }

    // Главное меню — Выйти
    const btnQuit = document.getElementById('btnQuit');
    if (btnQuit) {
        btnQuit.addEventListener('click', () => {
            if (confirm('Закрыть редактор?')) {
                window.close();
            }
        });
    }

    // Editor — Toolbar
    const btnBack = document.getElementById('btnBack');
    if (btnBack) {
        btnBack.addEventListener('click', () => {
            console.log('btnBack clicked');
            // Сбрасываем выбор сцены и блокируем кнопку
            AppState.currentSceneID = null;
            const btnAddBg = document.getElementById('btnAddBackground');
            if (btnAddBg) btnAddBg.disabled = true;
            UI.showScreen('mainMenu');
        });
    }

    const btnNewScene = document.getElementById('btnNewScene');
    if (btnNewScene) {
        btnNewScene.addEventListener('click', async () => {
            console.log('btnNewScene clicked');
            if (!AppState.currentProjectData) {
                alert('Сначала создайте или загрузите проект');
                return;
            }
            await SceneEditor.createScene();
        });
    }

    const btnAddBackground = document.getElementById('btnAddBackground');
    if (btnAddBackground) {
        btnAddBackground.addEventListener('click', async () => {
            console.log('btnAddBackground clicked');
            if (!AppState.currentSceneID) {
                alert('Сначала выберите сцену');
                return;
            }
            const paths = await API.openFileDialog({
                title: 'Выберите фоновое изображение',
                filters: ['png', 'jpg', 'jpeg', 'bmp', 'webp'],
            });

            if (paths.length > 0) {
                UI.loadImageIntoViewport(paths[0]);

                // Сохраняем фон в текущую сцену
                if (AppState.currentProject && AppState.currentProject.scenes) {
                    const scene = AppState.currentProject.scenes[AppState.currentSceneID];
                    if (scene) {
                        scene.background = {
                            imagePath: paths[0],
                            position: 'center',
                            scale: 1.0,
                        };
                        AppState.currentProjectData = JSON.parse(JSON.stringify(AppState.currentProject));
                        console.log('Фон сохранён в сцену:', AppState.currentSceneID, scene.background);
                    }
                }
            }
        });
    }

    const btnSaveProject = document.getElementById('btnSaveProject');
    if (btnSaveProject) {
        btnSaveProject.addEventListener('click', async () => {
            console.log('btnSaveProject clicked');
            await ProjectManager.saveProject();
        });
    }

    // Modal close
    const btnCloseModal = document.getElementById('btnCloseModal');
    if (btnCloseModal) {
        btnCloseModal.addEventListener('click', () => {
            UI.hideModal();
        });
    }

    const modalOverlay = document.getElementById('modalOverlay');
    if (modalOverlay) {
        modalOverlay.addEventListener('click', (e) => {
            if (e.target === e.currentTarget) {
                UI.hideModal();
            }
        });
    }
});

// ===== App Namespace =====
const App = {
    showEditor() {
        UI.showScreen('editorScreen');
        SceneEditor.refreshSceneList();

        // Загружаем первую сцену если есть
        if (AppState.currentProject && AppState.currentProject.scenes) {
            const sceneIDs = Object.keys(AppState.currentProject.scenes);
            if (sceneIDs.length > 0) {
                UI.selectScene(sceneIDs[0]);
            }
        }


    },
};
