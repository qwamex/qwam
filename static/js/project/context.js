(() => {
    const form = document.getElementById('ctx-form');
    if (!form) return;

    const slug = form.dataset.slug;
    const section = form.dataset.section;
    const alertBox = document.getElementById('ctx-alert');
    const submitBtn = form.querySelector('.auth-btn');

    function clearErrors() {
        alertBox.textContent = '';
        alertBox.className = 'auth-alert';
        form.querySelectorAll('.auth-field__error').forEach((el) => (el.textContent = ''));
        form.querySelectorAll('textarea').forEach((el) => el.classList.remove('is-invalid'));
    }

    function showError(message, field) {
        alertBox.textContent = message;
        alertBox.className = 'auth-alert auth-alert--error';
        if (field) {
            const input = form.querySelector(`[name="${field}"]`);
            const errEl = form.querySelector(`[data-error-for="${field}"]`);
            if (input) input.classList.add('is-invalid');
            if (errEl) errEl.textContent = message;
        }
    }

    form.addEventListener('submit', async (e) => {
        e.preventDefault();
        clearErrors();
        submitBtn.disabled = true;
        submitBtn.textContent = 'Сохранение...';

        try {
            const fields = form.querySelectorAll('textarea');
            let firstError = null;
            for (const ta of fields) {
                const body = new URLSearchParams({ context: ta.value });
                const res = await fetch(`/project/${encodeURIComponent(slug)}/context/${encodeURIComponent(section)}/${encodeURIComponent(ta.name)}`, {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/x-www-form-urlencoded;charset=UTF-8',
                        'X-Requested-With': 'XMLHttpRequest',
                    },
                    body,
                    credentials: 'same-origin',
                });
                let data;
                try { data = await res.json(); } catch { throw new Error('bad json'); }
                if (!res.ok || !data.ok) {
                    showError(data.message || 'Не удалось сохранить', data.field);
                    firstError = data.field || ta.name;
                    break;
                }
            }
            if (!firstError) {
                alertBox.textContent = 'Сохранено';
                alertBox.className = 'auth-alert auth-alert--success';
            }
        } catch {
            showError('Не удалось связаться с сервером');
        } finally {
            submitBtn.disabled = false;
            submitBtn.textContent = 'Сохранить';
        }
    });
})();