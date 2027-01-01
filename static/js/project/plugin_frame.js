(() => {
    const shell = document.getElementById('plugin-shell');
    const frame = document.getElementById('plugin-frame');
    const initEl = document.getElementById('plugin-init');
    const notifications = document.getElementById('plugin-notifications');
    if (!shell || !frame) return;

    const pluginKey = shell.dataset.pluginKey;
    const slug = shell.dataset.slug || (window.location.pathname.split('/')[2] || '');

    let initialPayload = null;
    if (initEl) {
        try {
            initialPayload = JSON.parse(initEl.textContent || '{}');
        } catch {
            initialPayload = null;
        }
    }

    let initSent = false;
    let saveQueue = Promise.resolve();

    function postToPlugin(msg) {
        if (!frame.contentWindow) return;
        frame.contentWindow.postMessage(msg, '*');
    }

    function api(path, options = {}) {
        const url = `/api/project/${encodeURIComponent(slug)}/plugin/${encodeURIComponent(pluginKey)}${path}`;
        return fetch(url, {
            credentials: 'same-origin',
            headers: Object.assign(
                { 'X-Requested-With': 'XMLHttpRequest', 'Content-Type': 'application/json' },
                options.headers || {}
            ),
            ...options,
        }).then(async (res) => {
            let data = null;
            try { data = await res.json(); } catch { }
            if (!res.ok) {
                const err = new Error((data && data.message) || `HTTP ${res.status}`);
                err.status = res.status;
                err.data = data;
                throw err;
            }
            return data;
        });
    }

    function sharedApi(entity, options = {}) {
        const url = `/api/project/${encodeURIComponent(slug)}/shared/${encodeURIComponent(entity)}`;
        return fetch(url, {
            credentials: 'same-origin',
            headers: Object.assign(
                { 'X-Requested-With': 'XMLHttpRequest', 'Content-Type': 'application/json' },
                options.headers || {}
            ),
            ...options,
        }).then(async (res) => {
            let data = null;
            try { data = await res.json(); } catch { }
            if (!res.ok) {
                const err = new Error((data && data.message) || `HTTP ${res.status}`);
                err.status = res.status;
                err.data = data;
                throw err;
            }
            return data;
        });
    }

    function notify(level, text) {
        if (!notifications) return;
        const el = document.createElement('div');
        el.className = `plugin-notification plugin-notification--${level || 'info'}`;
        el.textContent = text;
        notifications.appendChild(el);
        setTimeout(() => {
            el.classList.add('is-leaving');
            setTimeout(() => el.remove(), 250);
        }, 4000);
    }

    function applyResize(height) {
        if (typeof height !== 'number' || height < 0) return;
        frame.style.height = `${Math.max(200, Math.min(height, 20000))}px`;
    }

    function sendInitOnce() {
        if (initSent) return;
        initSent = true;
        postToPlugin(initialPayload || { type: 'init', pluginKey, blob: {}, shared: {} });
    }

    function enqueueSave(task) {
        saveQueue = saveQueue.then(() => task()).catch(err => {
            console.error("Save error:", err);
            notify('error', 'Ошибка сохранения');
        });
    }

    async function handleChange(msg) {
        enqueueSave(async () => {
            const res = await api('/blob', {
                method: 'POST',
                body: JSON.stringify({ blob: msg.blob ?? {} }),
            });
            if (msg.requestId) {
                postToPlugin({ type: 'change-ack', requestId: msg.requestId, blobHash: res.blobHash });
            }
        });
    }

    async function handleStatus(msg) {
        enqueueSave(async () => {
            await api('/status', {
                method: 'POST',
                body: JSON.stringify({
                    status: msg.status,
                    context: msg.context || '',
                }),
            });
        });
    }

    async function handleSharedWrite(msg) {
        if (!msg.entity) return;
        enqueueSave(async () => {
            await sharedApi(msg.entity, {
                method: 'POST',
                body: JSON.stringify({ data: msg.data ?? [] }),
            });
            if (msg.requestId) {
                postToPlugin({ type: 'shared-write-ack', requestId: msg.requestId, entity: msg.entity });
            }
        });
    }

    async function handleReset(msg) {
        try {
            await api('/reset', { method: 'POST', body: '{}' });
            initSent = false;
            const fresh = await api('/init');
            initialPayload = fresh;
            initSent = true;
            postToPlugin(fresh);
            if (msg.requestId) {
                postToPlugin({ type: 'reset-ack', requestId: msg.requestId });
            }
        } catch (e) {
            postToPlugin({ type: 'error', message: e.message || 'Не удалось сбросить', recoverable: true });
        }
    }

    function onMessage(event) {
        if (!frame.contentWindow || event.source !== frame.contentWindow) return;
        const msg = event.data;
        if (!msg || typeof msg !== 'object' || typeof msg.type !== 'string') return;
        switch (msg.type) {
            case 'ready':
                sendInitOnce();
                break;
            case 'change':
                handleChange(msg);
                break;
            case 'status':
                handleStatus(msg);
                break;
            case 'shared-write':
                handleSharedWrite(msg);
                break;
            case 'reset':
                handleReset(msg);
                break;
            case 'resize':
                applyResize(msg.height);
                break;
            case 'notify':
                notify(msg.level, msg.text);
                break;
            case 'error':
                notify('error', msg.message || 'Ошибка плагина');
                break;
            case 'validation-error':
                notify('warn', (msg.errors || []).map((e) => `${e.path}: ${e.message}`).join('; ') || 'Ошибка валидации');
                break;
            case 'theme-change':
                postToPlugin({
                    type: 'theme-change',
                    theme: initialPayload && initialPayload.theme ? initialPayload.theme : {},
                    locale: initialPayload && initialPayload.locale ? initialPayload.locale : 'ru',
                });
                break;
            default:
                break;
        }
    }

    window.addEventListener('message', onMessage);
    frame.addEventListener('load', () => {
        if (!initSent) sendInitOnce();
    });
    window.addEventListener('beforeunload', () => {
        window.removeEventListener('message', onMessage);
    });
})();