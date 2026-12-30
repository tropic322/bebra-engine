/**
 * graph.js — Визуализация графов сцен через Cytoscape.js
 */

const GraphManager = {
    cy: null,
    initialized: false,

    init() {
        if (this.initialized && this.cy) {
            this.cy.resize();
            return;
        }

        const container = document.getElementById('sceneGraph');
        if (!container) return;

        this.cy = cytoscape({
            container: container,
            elements: [],
            style: [
                {
                    selector: 'node',
                    style: {
                        'background-color': '#89b4fa',
                        'label': 'data(label)',
                        'color': '#cdd6f4',
                        'text-valign': 'center',
                        'text-halign': 'center',
                        'text-outline-width': 2,
                        'text-outline-color': '#1e1e2e',
                        'width': 80,
                        'height': 40,
                        'shape': 'round-rectangle',
                        'font-size': '11px',
                    }
                },
                {
                    selector: 'node.selected',
                    style: {
                        'background-color': '#f9e2af',
                        'border-width': 3,
                        'border-color': '#f38ba8',
                    }
                },
                {
                    selector: 'node.active',
                    style: {
                        'background-color': '#a6e3a1',
                    }
                },
                {
                    selector: 'edge',
                    style: {
                        'width': 2,
                        'line-color': '#6c7086',
                        'target-arrow-color': '#6c7086',
                        'target-arrow-shape': 'triangle',
                        'curve-style': 'bezier',
                        'arrow-scale': 1.2,
                    }
                },
                {
                    selector: 'edge.highlighted',
                    style: {
                        'line-color': '#89b4fa',
                        'target-arrow-color': '#89b4fa',
                        'width': 3,
                    }
                },
            ],
            layout: {
                name: 'grid',
                padding: 20,
                rows: 1,
            },
            userZoomingEnabled: true,
            userPanningEnabled: true,
            boxSelectionEnabled: false,
            selectionType: 'single',
        });

        this.cy.on('tap', 'node', (evt) => {
            const node = evt.target;
            const sceneID = node.id();
            this.cy.nodes().removeClass('selected');
            node.addClass('selected');

            if (AppState.currentProject && AppState.currentProject.scenes) {
                AppState.currentSceneID = sceneID;
                AppState.currentScene = AppState.currentProject.scenes[sceneID];
            }

            if (SceneEditor) SceneEditor.updateInspector(AppState.currentScene);
        });

        this.cy.on('tap', (evt) => {
            if (evt.target === this.cy) {
                this.cy.nodes().removeClass('selected');
            }
        });

        this.cy.on('rightclick', 'node', (evt) => {
            evt.preventDefault();
            const node = evt.target;
            const sceneID = node.id();
            this.showContextMenu(sceneID, evt.renderedPosition);
        });

        this.initialized = true;
        this.refresh();
    },

    refresh() {
        if (!this.cy) return;

        const elements = [];

        if (AppState.currentProject && AppState.currentProject.scenes) {
            const scenes = AppState.currentProject.scenes;

            Object.keys(scenes).forEach((sceneID, index) => {
                const scene = scenes[sceneID];
                elements.push({
                    group: 'nodes',
                    data: { id: sceneID, label: sceneID }
                });

                if (scene.nodes) {
                    Object.keys(scene.nodes).forEach(nodeID => {
                        const node = scene.nodes[nodeID];
                        if (node.next) {
                            const edgeID = `${sceneID}_${nodeID}_${node.next}`;
                            elements.push({
                                group: 'edges',
                                data: {
                                    id: edgeID,
                                    source: sceneID,
                                    target: node.next,
                                    label: nodeID,
                                }
                            });
                        }
                    });
                }
            });
        }

        this.cy.elements().remove();
        this.cy.add(elements);

        const layout = this.cy.layout({
            name: 'grid',
            padding: 30,
            rows: Math.ceil(Math.sqrt(elements.filter(e => e.group === 'nodes').length)) || 1,
        });
        layout.run();
        this.cy.fit();
    },

    highlightNode(sceneID) {
        if (!this.cy) return;
        const node = this.cy.getElementById(sceneID);
        if (node.length > 0) {
            this.cy.nodes().removeClass('selected');
            node.addClass('selected');
            this.cy.center(node);
        }
    },

    showContextMenu(sceneID, position) {
        const oldMenu = document.getElementById('contextMenu');
        if (oldMenu) oldMenu.remove();

        const menu = document.createElement('div');
        menu.id = 'contextMenu';
        menu.style.position = 'fixed';
        menu.style.left = `${position.x}px`;
        menu.style.top = `${position.y}px`;
        menu.style.background = '#252537';
        menu.style.border = '1px solid #45475a';
        menu.style.borderRadius = '6px';
        menu.style.padding = '4px 0';
        menu.style.zIndex = '2000';
        menu.style.boxShadow = '0 4px 16px rgba(0,0,0,0.3)';

        const items = [
            { text: '\uD83D\uDDD1\uFE0F Удалить сцену', action: () => this.deleteScene(sceneID) },
            { text: '\uD83D\uDCCB Дублировать', action: () => this.duplicateScene(sceneID) },
        ];

        items.forEach(item => {
            const div = document.createElement('div');
            div.style.padding = '8px 16px';
            div.style.color = '#cdd6f4';
            div.style.fontSize = '13px';
            div.style.cursor = 'pointer';
            div.textContent = item.text;

            div.addEventListener('mouseenter', () => { div.style.background = '#32324a'; });
            div.addEventListener('mouseleave', () => { div.style.background = 'transparent'; });
            div.addEventListener('click', () => {
                item.action();
                menu.remove();
            });

            menu.appendChild(div);
        });

        document.body.appendChild(menu);

        setTimeout(() => {
            document.addEventListener('click', function handler(e) {
                if (!menu.contains(e.target)) {
                    menu.remove();
                    document.removeEventListener('click', handler);
                }
            });
        }, 0);
    },

    async deleteScene(sceneID) {
        if (!confirm(`Удалить сцену "${sceneID}"?`)) return;

        if (AppState.currentProject && AppState.currentProject.scenes) {
            delete AppState.currentProject.scenes[sceneID];
            AppState.currentProjectData = JSON.parse(JSON.stringify(AppState.currentProject));

            await API.post('saveProject', AppState.currentProjectData);

            this.refresh();
            SceneEditor.refreshSceneList();
            UI.showToast(`Сцена "${sceneID}" удалена`);
        }
    },

    async duplicateScene(sceneID) {
        if (!AppState.currentProject || !AppState.currentProject.scenes) return;

        const original = AppState.currentProject.scenes[sceneID];
        if (!original) return;

        const newID = `${sceneID}_copy`;
        const copy = JSON.parse(JSON.stringify(original));
        copy.id = newID;

        AppState.currentProject.scenes[newID] = copy;
        AppState.currentProjectData = JSON.parse(JSON.stringify(AppState.currentProject));

        await API.post('saveProject', AppState.currentProjectData);

        this.refresh();
        SceneEditor.refreshSceneList();
        UI.showToast(`Сцена "${sceneID}" дублирована`);
    },
};
