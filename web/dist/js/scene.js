/**
 * scene.js — Управление сценами
 */

const SceneEditor = {
    refreshSceneList() {
        const container = document.getElementById('sceneList');
        if (!container) return;

        container.innerHTML = '';

        if (!AppState.currentProject || !AppState.currentProject.scenes) {
            container.innerHTML = '<p class="empty-state">Нет сцен</p>';
            return;
        }

        const scenes = AppState.currentProject.scenes;
        const sceneIDs = Object.keys(scenes);

        if (sceneIDs.length === 0) {
            container.innerHTML = '<p class="empty-state">Нет сцен</p>';
            return;
        }

        sceneIDs.forEach((sceneID, index) => {
            const item = UI.createSceneItem(sceneID, index);
            container.appendChild(item);
        });
    },

    refreshAssetList() {
        const container = document.getElementById('assetList');
        if (!container) return;

        container.innerHTML = '';

        if (AppState.assetPaths.length === 0) {
            container.innerHTML = '<p class="empty-state">Нет изображений</p>';
            return;
        }

        AppState.assetPaths.forEach((path, index) => {
            const item = UI.createAssetItem(path, index);
            container.appendChild(item);
        });
    },

    async createScene() {
        if (!AppState.currentProjectData) {
            alert('Сначала создайте или загрузите проект');
            return;
        }

        const sceneID = `scene_${Date.now()}`;

        try {
            const result = await API.post('createScene', {
                projectData: JSON.stringify(AppState.currentProjectData),
                sceneID: sceneID,
            });

            if (result && result.error) {
                alert('Ошибка: ' + result.error);
                return;
            }

            AppState.currentProjectData = result;
            AppState.currentProject = result;

            this.refreshSceneList();
            GraphManager.refresh();
            UI.selectScene(sceneID);
            UI.showToast(`Сцена "${sceneID}" создана`);
        } catch (err) {
            alert('Ошибка создания сцены: ' + err.message);
        }
    },

    updateInspector(scene) {
        const inspectorBody = document.getElementById('inspectorBody');
        if (!inspectorBody) return;

        if (!scene) {
            inspectorBody.innerHTML = '<p class="empty-state">Выберите элемент для просмотра свойств</p>';
            return;
        }

        let html = `
            <div class="inspector-field">
                <label>ID сцены</label>
                <input type="text" value="${scene.id || ''}" readonly>
            </div>
            <div class="inspector-field">
                <label>Рабочая область</label>
                <div style="display: flex; gap: 0.5rem;">
                    <input type="number" value="${scene.workArea?.width || 1024}" placeholder="Ширина" style="flex: 1;">
                    <input type="number" value="${scene.workArea?.height || 576}" placeholder="Высота" style="flex: 1;">
                </div>
            </div>
        `;

        if (scene.background) {
            html += `
                <div class="inspector-field">
                    <label>Фон</label>
                    <input type="text" value="${scene.background.imagePath || ''}" readonly>
                </div>
                <div class="inspector-field">
                    <label>Позиция</label>
                    <select>
                        <option value="center" ${scene.background.position === 'center' ? 'selected' : ''}>Центр</option>
                        <option value="left" ${scene.background.position === 'left' ? 'selected' : ''}>Лево</option>
                        <option value="right" ${scene.background.position === 'right' ? 'selected' : ''}>Право</option>
                    </select>
                </div>
                <div class="inspector-field">
                    <label>Масштаб</label>
                    <input type="number" value="${scene.background.scale || 1.0}" step="0.1" min="0.1" max="3">
                </div>
            `;
        } else {
            html += `
                <div class="inspector-field">
                    <label>Фон</label>
                    <p style="color: var(--text-muted); font-size: 0.85rem;">Не установлен</p>
                </div>
            `;
        }

        if (scene.nodes && Object.keys(scene.nodes).length > 0) {
            html += `<div style="margin-top: 1rem;"><label style="font-size: 0.75rem; font-weight: 600; text-transform: uppercase; color: var(--text-secondary);">Узлы сцены</label>`;

            Object.keys(scene.nodes).forEach(nodeID => {
                const node = scene.nodes[nodeID];
                html += `
                    <div class="node-preview">
                        <div class="node-preview-header">
                            <span class="node-preview-id">${nodeID}</span>
                        </div>
                        ${node.speaker ? `<div style="font-size: 0.8rem; color: var(--accent);">${node.speaker}</div>` : ''}
                        ${node.text ? `<div class="node-preview-text">${node.text.substring(0, 50)}${node.text.length > 50 ? '...' : ''}</div>` : ''}
                        ${node.next ? `<div style="font-size: 0.75rem; color: var(--text-muted); margin-top: 0.25rem;">→ ${node.next}</div>` : ''}
                    </div>
                `;
            });

            html += '</div>';
        }

        inspectorBody.innerHTML = html;
    },

    selectScene(sceneID) {
        UI.selectScene(sceneID);
    },
};
