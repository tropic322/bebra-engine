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
    assetPaths: [],
    selectedAssetIndex: -1,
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

    /** Открыть диалог выбора файлов (через PowerShell) */
    async openFileDialog(options = {}) {
        const req = {
            id: 'req_' + Date.now(),
            title: options.title || 'Выберите файл',
            filters: options.filters || ['png', 'jpg', 'jpeg', 'bmp', 'webp'],
            multiple: options.multiple || false,
        };
        const result = await this.post('openFileDialog', req);
        if (result && result.cancelled) return [];
        return result ? result.paths : [];
    },

    /** Открыть диалог сохранения файла */
    async saveFileDialog(options = {}) {
        const req = {
            id: 'req_' + Date.now(),
            title: options.title || 'Сохранить файл',
            filters: options.filters || ['json'],
        };
        const result = await this.post('saveFileDialog', req);
        if (result && result.cancelled) return null;
        return result && result.paths.length > 0 ? result.paths[0] : null;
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

    createAssetItem(path, index) {
        const div = document.createElement('div');
        div.className = 'asset-item';
        div.dataset.index = index;

        const icon = document.createElement('span');
        icon.className = 'icon';
        icon.textContent = '🖼️';

        const name = document.createElement('span');
        name.textContent = path.split('\\').pop().split('/').pop();

        div.appendChild(icon);
        div.appendChild(name);

        div.addEventListener('click', () => {
            document.querySelectorAll('.asset-item').forEach(a => a.classList.remove('selected'));
            div.classList.add('selected');
            AppState.selectedAssetIndex = index;
            UI.loadImageIntoViewport(path);
        });

        return div;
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

        div.addEventListener('click', () => {
            document.querySelectorAll('.scene-item').forEach(s => s.classList.remove('selected'));
            div.classList.add('selected');
            AppState.selectedSceneIndex = index;
            UI.selectScene(sceneID);
        });

        return div;
    },

    loadImageIntoViewport(path) {
        const img = document.getElementById('viewportImage');
        const placeholder = document.getElementById('viewportPlaceholder');

        if (img && path) {
            img.src = path;
            img.style.display = 'block';
            if (placeholder) placeholder.style.display = 'none';
        } else {
            if (img) img.style.display = 'none';
            if (placeholder) placeholder.style.display = 'block';
        }
    },

    selectScene(sceneID) {
        AppState.currentSceneID = sceneID;
        if (AppState.currentProject && AppState.currentProject.scenes) {
            AppState.currentScene = AppState.currentProject.scenes[sceneID];
        }

        if (SceneEditor) SceneEditor.updateInspector(AppState.currentScene);
        if (GraphManager) GraphManager.highlightNode(sceneID);
    },
};

// ===== Инициализация =====
document.addEventListener('DOMContentLoaded', () => {
    console.log('Editor UI initialized');

    // Главное меню — Создать проект
    document.getElementById('btnCreateProject').addEventListener('click', async () => {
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

    // Главное меню — Загрузить проект
    document.getElementById('btnLoadProject').addEventListener('click', async () => {
        console.log('btnLoadProject clicked');
        try {
            const paths = await API.openFileDialog({
                title: 'Выберите проект',
                filters: ['json'],
            });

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

    // Главное меню — Выйти
    document.getElementById('btnQuit').addEventListener('click', () => {
        if (confirm('Закрыть редактор?')) {
            window.close();
        }
    });

    // Editor — Toolbar
    document.getElementById('btnBack').addEventListener('click', () => {
        console.log('btnBack clicked');
        UI.showScreen('mainMenu');
    });

    document.getElementById('btnNewScene').addEventListener('click', async () => {
        console.log('btnNewScene clicked');
        if (!AppState.currentProjectData) {
            alert('Сначала создайте или загрузите проект');
            return;
        }
        await SceneEditor.createScene();
    });

    document.getElementById('btnAddBackground').addEventListener('click', async () => {
        console.log('btnAddBackground clicked');
        const paths = await API.openFileDialog({
            title: 'Выберите фоновое изображение',
            filters: ['png', 'jpg', 'jpeg', 'bmp', 'webp'],
        });

        if (paths.length > 0) {
            AppState.assetPaths.push(paths[0]);
            SceneEditor.refreshAssetList();
            UI.loadImageIntoViewport(paths[0]);
        }
    });

    document.getElementById('btnSaveProject').addEventListener('click', async () => {
        console.log('btnSaveProject clicked');
        await ProjectManager.saveProject();
    });

    document.getElementById('btnPreview').addEventListener('click', () => {
        console.log('btnPreview clicked');
        UI.showToast('Предпросмотр: используйте загруженное изображение');
    });

    // Asset browser — Загрузить изображения
    document.getElementById('btnLoadAssets').addEventListener('click', async () => {
        console.log('btnLoadAssets clicked');
        const paths = await API.openFileDialog({
            title: 'Выберите изображения',
            filters: ['png', 'jpg', 'jpeg', 'bmp', 'webp'],
            multiple: true,
        });

        paths.forEach(p => {
            if (!AppState.assetPaths.includes(p)) {
                AppState.assetPaths.push(p);
            }
        });

        SceneEditor.refreshAssetList();
    });

    // Modal close
    document.getElementById('btnCloseModal').addEventListener('click', () => {
        UI.hideModal();
    });

    document.getElementById('modalOverlay').addEventListener('click', (e) => {
        if (e.target === e.currentTarget) {
            UI.hideModal();
        }
    });
});

// ===== App Namespace =====
const App = {
    showEditor() {
        UI.showScreen('editorScreen');
        SceneEditor.refreshSceneList();
        SceneEditor.refreshAssetList();
        GraphManager.init();
    },
};
