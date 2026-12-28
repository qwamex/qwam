(() => {
    const form = document.getElementById('login-form') || document.getElementById('register-form');
    if (!form) return;

    const alertBox = document.getElementById('form-alert');
    const submitBtn = form.querySelector('.auth-btn');
    const isRegister = form.id === 'register-form';

    function clearErrors() {
        alertBox.textContent = '';
        alertBox.className = 'auth-alert';
        form.querySelectorAll('.auth-field__error').forEach((el) => (el.textContent = ''));
        form.querySelectorAll('.auth-field__input').forEach((el) => el.classList.remove('is-invalid'));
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
        const firstInvalid = form.querySelector('.is-invalid') || form.querySelector('input');
        if (firstInvalid) firstInvalid.focus();
    }

    function setLoading(loading) {
        submitBtn.disabled = loading;
        submitBtn.textContent = loading
            ? (isRegister ? 'Создание...' : 'Вход...')
            : (isRegister ? 'Создать аккаунт' : 'Войти');
    }

    form.addEventListener('submit', async (e) => {
        e.preventDefault();
        clearErrors();

        const username = form.username.value.trim();
        const password = form.password.value;

        if (!username) {
            showError('Введите имя пользователя', 'username');
            return;
        }
        if (!password) {
            showError('Введите пароль', 'password');
            return;
        }
        if (isRegister && password.length < 6) {
            showError('Пароль должен содержать минимум 6 символов', 'password');
            return;
        }

        setLoading(true);

        try {
            const body = new URLSearchParams({ username, password });
            const res = await fetch(form.action, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/x-www-form-urlencoded;charset=UTF-8',
                    'X-Requested-With': 'XMLHttpRequest',
                },
                body,
                credentials: 'same-origin',
            });

            let data;
            try {
                data = await res.json();
            } catch {
                throw new Error('Некорректный ответ сервера');
            }

            if (!res.ok || !data.ok) {
                showError(data.message || 'Что-то пошло не так. Попробуйте снова', data.field);
                return;
            }

            if (isRegister) {
                alertBox.textContent = data.message || 'Аккаунт создан';
                alertBox.className = 'auth-alert auth-alert--success';
                setTimeout(() => {
                    window.location.href = '/login';
                }, 1500);
            } else {
                window.location.href = '/dashboard';
            }
        } catch (err) {
            showError('Не удалось связаться с сервером. Проверьте соединение');
        } finally {
            setLoading(false);
        }
    });
})();