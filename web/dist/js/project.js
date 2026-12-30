/**
 * project.js — Управление проектами
 */

const ProjectManager = {
    async saveProject() {
        if (!AppState.currentProjectData) {
            alert('Нет активного проекта');
            return;
        }

        try {
            const result = await API.post('saveProject', AppState.currentProjectData);
            if (result && result.error) {
                alert('Ошибка сохранения: ' + result.error);
                return;
            }

            UI.showToast('Проект сохранён');
        } catch (err) {
            alert('Ошибка сохранения: ' + err.message);
        }
    },

    async exportProject() {
        if (!AppState.currentProjectData) return;

        const path = await API.saveFileDialog({
            title: 'Экспорт проекта',
            filters: ['json'],
        });

        if (!path) return;

        try {
            const result = await API.post('saveProject', AppState.currentProjectData);
            if (result && result.error) {
                alert('Ошибка: ' + result.error);
                return;
            }

            UI.showToast(`Проект экспортирован в ${path}`);
        } catch (err) {
            alert('Ошибка экспорта: ' + err.message);
        }
    },
};
