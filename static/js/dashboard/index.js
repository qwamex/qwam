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
    if (!modal || !openBtn) return;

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
})();