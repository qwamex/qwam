(() => {
    const btn = document.getElementById('logout-btn');
    if (!btn) return;

    btn.addEventListener('click', async () => {
        btn.disabled = true;
        btn.textContent = 'Выход...';
        try {
            const res = await fetch('/logout', {
                method: 'POST',
                headers: { 'X-Requested-With': 'XMLHttpRequest' },
                credentials: 'same-origin',
            });
            if (res.ok) {
                window.location.href = '/login';
                return;
            }
        } catch {}
        btn.disabled = false;
        btn.textContent = 'Выйти';
        alert('Не удалось выйти. Попробуйте снова');
    });
})();