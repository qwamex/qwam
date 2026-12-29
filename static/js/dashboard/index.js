(() => {
    const headline = document.getElementById('random-headline');
    if (headline) {
        const phrases = [
            'Чем займёмся сегодня?',
            'С чего хотите начать?',
            'На что лежит душа?',
            'Какие планы на сегодня?',
            'Куда направим энергию?',
            'Что создадим сегодня?',
            'С чего начнём, герой?',
            'Какая идея ждёт воплощения?',
        ];
        headline.textContent = phrases[Math.floor(Math.random() * phrases.length)];
    }

    const modal = document.getElementById('menu-modal');
    const openBtn = document.getElementById('menu-btn');
    const closeBtn = document.getElementById('modal-close');
    if (modal && openBtn) {
        const openModal = () => {
            modal.hidden = false;
            document.body.style.overflow = 'hidden';
        };
        const closeModal = () => {
            modal.hidden = true;
            document.body.style.overflow = '';
        };
        openBtn.addEventListener('click', openModal);
        if (closeBtn) closeBtn.addEventListener('click', closeModal);
        modal.addEventListener('click', (e) => {
            if (e.target === modal) closeModal();
        });
        document.addEventListener('keydown', (e) => {
            if (e.key === 'Escape' && !modal.hidden) closeModal();
        });
    }

    const translitMap = {
        'а': 'a', 'б': 'b', 'в': 'v', 'г': 'g', 'д': 'd', 'е': 'e', 'ё': 'e',
        'ж': 'zh', 'з': 'z', 'и': 'i', 'й': 'y', 'к': 'k', 'л': 'l', 'м': 'm',
        'н': 'n', 'о': 'o', 'п': 'p', 'р': 'r', 'с': 's', 'т': 't', 'у': 'u',
        'ф': 'f', 'х': 'h', 'ц': 'ts', 'ч': 'ch', 'ш': 'sh', 'щ': 'sch',
        'ъ': '', 'ы': 'y', 'ь': '', 'э': 'e', 'ю': 'yu', 'я': 'ya',
    };

    function slugify(str) {
        let out = '';
        let prevDash = false;
        for (const ch of str.toLowerCase().trim()) {
            if ((ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9')) {
                out += ch;
                prevDash = false;
            } else if (translitMap[ch] !== undefined) {
                const tr = translitMap[ch];
                if (tr) {
                    out += tr;
                    prevDash = false;
                }
            } else if (!prevDash && out.length > 0) {
                out += '-';
                prevDash = true;
            }
        }
        return out.replace(/^-+|-+$/g, '');
    }

    const slugRe = /^[a-z0-9]+(?:-[a-z0-9]+)*$/;

    const createBtn = document.getElementById('create-project-btn');
    const createModal = document.getElementById('create-project-modal');
    const createClose = document.getElementById('create-project-close');
    const createForm = document.getElementById('create-project-form');
    const createAlert = document.getElementById('project-form-alert');
    const nameInput = createForm ? createForm.querySelector('[name="name"]') : null;
    const slugHint = document.getElementById('slug-hint');

    let slugTimer = null;
    let slugRequestId = 0;
    let slugAvailable = true;
    let currentSlug = '';

    function setSlugHint(text, state) {
        if (!slugHint) return;
        slugHint.textContent = text;
        slugHint.className = 'project-slug-hint' + (state ? ' ' + state : '');
    }

    async function checkSlug(slug) {
        const reqId = ++slugRequestId;
        currentSlug = slug;
        if (!slug) {
            setSlugHint('', '');
            slugAvailable = true;
            return;
        }
        if (!slugRe.test(slug)) {
            setSlugHint('Slug: ' + slug + ' — некорректный', 'is-bad');
            slugAvailable = false;
            return;
        }
        setSlugHint('Slug: ' + slug + ' — проверка…', '');
        try {
            const res = await fetch(`/api/slug/check?slug=${encodeURIComponent(slug)}`, {
                headers: { 'X-Requested-With': 'XMLHttpRequest' },
                credentials: 'same-origin',
            });
            const data = await res.json();
            if (reqId !== slugRequestId) return;
            if (data.ok && data.available === true) {
                setSlugHint('Slug: ' + slug + ' — свободен', 'is-ok');
                slugAvailable = true;
            } else {
                setSlugHint('Slug: ' + slug + ' — уже занят', 'is-bad');
                slugAvailable = false;
            }
        } catch {
            if (reqId !== slugRequestId) return;
            setSlugHint('Slug: ' + slug + ' — не удалось проверить', 'is-bad');
            slugAvailable = false;
        }
    }

    function scheduleSlugCheck(slug) {
        if (slugTimer) clearTimeout(slugTimer);
        slugTimer = setTimeout(() => checkSlug(slug), 350);
    }

    function resetCreateForm() {
        if (!createForm) return;
        createForm.reset();
        createForm.querySelectorAll('.auth-field__error').forEach((el) => (el.textContent = ''));
        createForm.querySelectorAll('.auth-field__input').forEach((el) => el.classList.remove('is-invalid'));
        if (createAlert) {
            createAlert.textContent = '';
            createAlert.className = 'auth-alert';
        }
        setSlugHint('', '');
        slugAvailable = true;
        currentSlug = '';
        slugRequestId++;
    }

    function openCreateModal() {
        resetCreateForm();
        createModal.hidden = false;
        document.body.style.overflow = 'hidden';
        setTimeout(() => nameInput && nameInput.focus(), 50);
    }

    function closeCreateModal() {
        createModal.hidden = true;
        document.body.style.overflow = '';
    }

    if (createBtn && createModal && createForm) {
        createBtn.addEventListener('click', openCreateModal);
        if (createClose) createClose.addEventListener('click', closeCreateModal);

        createModal.addEventListener('click', (e) => {
            if (e.target === createModal) closeCreateModal();
        });

        document.addEventListener('keydown', (e) => {
            if (e.key === 'Escape' && !createModal.hidden) closeCreateModal();
        });

        if (nameInput) {
            nameInput.addEventListener('input', () => {
                const slug = slugify(nameInput.value);
                scheduleSlugCheck(slug);
            });
        }

        createForm.addEventListener('submit', async (e) => {
            e.preventDefault();
            createAlert.textContent = '';
            createAlert.className = 'auth-alert';
            createForm.querySelectorAll('.auth-field__error').forEach((el) => (el.textContent = ''));
            createForm.querySelectorAll('.auth-field__input').forEach((el) => el.classList.remove('is-invalid'));

            const name = createForm.name.value.trim();
            if (!name) {
                createAlert.textContent = 'Введите название проекта';
                createAlert.className = 'auth-alert auth-alert--error';
                nameInput.classList.add('is-invalid');
                nameInput.focus();
                return;
            }
            const slug = slugify(name);
            if (!slug) {
                createAlert.textContent = 'Название должно содержать буквы или цифры';
                createAlert.className = 'auth-alert auth-alert--error';
                nameInput.classList.add('is-invalid');
                nameInput.focus();
                return;
            }
            if (!slugAvailable || slug !== currentSlug) {
                await checkSlug(slug);
                if (!slugAvailable) {
                    createAlert.textContent = 'Slug занят или некорректен';
                    createAlert.className = 'auth-alert auth-alert--error';
                    return;
                }
            }

            const submitBtn = createForm.querySelector('.auth-btn');
            submitBtn.disabled = true;
            submitBtn.textContent = 'Создание...';

            try {
                const body = new URLSearchParams({
                    name,
                    description: createForm.description.value,
                    type: createForm.type.value,
                    visibility: createForm.visibility.value,
                });
                const res = await fetch('/projects', {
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
                    createAlert.textContent = data.message || 'Не удалось создать проект';
                    createAlert.className = 'auth-alert auth-alert--error';
                    if (data.field) {
                        const inp = createForm.querySelector(`[name="${data.field}"]`);
                        if (inp) inp.classList.add('is-invalid');
                    }
                    return;
                }

                createAlert.textContent = data.message || 'Проект создан';
                createAlert.className = 'auth-alert auth-alert--success';
                setTimeout(() => {
                    closeCreateModal();
                    window.location.reload();
                }, 900);
            } catch {
                createAlert.textContent = 'Не удалось связаться с сервером';
                createAlert.className = 'auth-alert auth-alert--error';
            } finally {
                submitBtn.disabled = false;
                submitBtn.textContent = 'Создать проект';
            }
        });
    }

    const projectsList = document.getElementById('projects-list');
    if (projectsList) {
        fetch('/api/projects', {
            headers: { 'X-Requested-With': 'XMLHttpRequest' },
            credentials: 'same-origin',
        })
            .then((r) => r.json())
            .then((data) => {
                projectsList.innerHTML = '';
                if (!data.ok || !Array.isArray(data.projects) || data.projects.length === 0) {
                    const empty = document.createElement('div');
                    empty.className = 'project-stub project-stub--empty';
                    empty.textContent = 'Пока нет проектов';
                    projectsList.appendChild(empty);
                    return;
                }
                data.projects.forEach((p) => {
                    const el = document.createElement('a');
                    el.className = 'project-stub';
                    el.href = `/projects/${encodeURIComponent(p.slug)}`;
                    el.title = p.name;
                    const name = document.createElement('span');
                    name.className = 'project-stub__name';
                    name.textContent = p.name;
                    el.appendChild(name);
                    projectsList.appendChild(el);
                });
            })
            .catch(() => {
                projectsList.innerHTML = '';
                const err = document.createElement('div');
                err.className = 'project-stub project-stub--empty';
                err.textContent = 'Не удалось загрузить проекты';
                projectsList.appendChild(err);
            });
    }
})();