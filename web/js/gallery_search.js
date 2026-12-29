document.addEventListener('DOMContentLoaded', () => {
    const input = document.getElementById('gallery-search');
    const grid = document.getElementById('gallery-grid');
    const empty = document.getElementById('gallery-empty');
    const clear = document.getElementById('gallery-clear');
    if (!input || !grid) return;

    const cards = Array.from(grid.querySelectorAll('[data-search]'));
    const normalize = (value) =>
        value
            .normalize('NFD')
            .replace(/[\u0300-\u036f]/g, '')
            .toLowerCase()
            .trim();

    const apply = () => {
        const terms = normalize(input.value).split(/\s+/).filter(Boolean);
        let visible = 0;

        cards.forEach((card) => {
            const haystack = normalize(card.dataset.search || '');
            const match = terms.every((term) => haystack.includes(term));
            card.style.display = match ? '' : 'none';
            if (match) visible++;
        });

        if (empty) {
            empty.style.display = visible === 0 ? '' : 'none';
        }
    };

    input.addEventListener('input', apply);
    if (clear) {
        clear.addEventListener('click', () => {
            input.value = '';
            input.focus();
            apply();
        });
    }

    apply();
});
