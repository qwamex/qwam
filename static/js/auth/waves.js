(() => {
    const canvas = document.getElementById('waves');
    if (!canvas) return;
    const ctx = canvas.getContext('2d');

    const TIME_SPEED = 0.0025;
    const LINE_SPEED = 0.25;
    const LINE_SPEED_K = 0.04;

    let W, H, DPR;
    const LINES = 28;
    const POINTS = 90;
    let t = 0;
    let rafId = null;

    const palette = [
        'rgba(13, 30, 76, 0.35)',
        'rgba(38, 65, 94, 0.30)',
        'rgba(131, 166, 206, 0.35)',
        'rgba(196, 140, 179, 0.30)',
    ];

    function resize() {
        DPR = Math.min(window.devicePixelRatio || 1, 2);
        W = canvas.clientWidth;
        H = canvas.clientHeight;
        canvas.width = W * DPR;
        canvas.height = H * DPR;
        ctx.setTransform(DPR, 0, 0, DPR, 0, 0);
    }

    function draw() {
        if (document.hidden) {
            rafId = requestAnimationFrame(draw);
            return;
        }

        ctx.clearRect(0, 0, W, H);
        t += TIME_SPEED;

        for (let l = 0; l < LINES; l++) {
            const baseY = H * (0.35 + (l / LINES) * 0.45);
            const amp = 22 + (l % 5) * 10;
            const speed = LINE_SPEED  + (l % 7) * LINE_SPEED_K;
            const phase = l * 0.6;

            ctx.beginPath();
            for (let i = 0; i <= POINTS; i++) {
                const x = (i / POINTS) * W;
                const y =
                    baseY +
                    Math.sin(i * 0.09 + t * speed * 2 + phase) * amp +
                    Math.sin(i * 0.21 - t * speed * 3 + phase * 1.7) * (amp * 0.35);

                if (i === 0) ctx.moveTo(x, y);
                else ctx.lineTo(x, y);
            }

            ctx.strokeStyle = palette[l % palette.length];
            ctx.lineWidth = 1;
            ctx.stroke();
        }

        rafId = requestAnimationFrame(draw);
    }

    function start() {
        if (rafId) cancelAnimationFrame(rafId);
        resize();
        draw();
    }

    window.addEventListener('resize', start);
    document.addEventListener('visibilitychange', () => {
        if (!document.hidden) start();
    });

    start();
})();