const board = document.querySelector('.board');
const tip = board.querySelector('.tip'), card = board.querySelector('.card');

function show(el) {
    card.querySelector('h2').textContent = el.dataset.title || 'Untitled';
    card.querySelector('p').textContent = el.dataset.note;
    const a = card.querySelector('a');
    a.hidden = !el.dataset.link;
    a.href = el.dataset.link || '#';
    card.hidden = false;
}

board.querySelectorAll('.s').forEach(el => {
    el.addEventListener('mousemove', e => {
        const r = board.getBoundingClientRect();
        tip.textContent = el.dataset.title;
        tip.hidden = !el.dataset.title;
        tip.style.left = (e.clientX - r.left + 12) + 'px';
        tip.style.top = (e.clientY - r.top + 12) + 'px';
    });
    el.addEventListener('mouseleave', () => tip.hidden = true);
    el.addEventListener('click', () => show(el));
    el.addEventListener('keydown', e => {
        if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); show(el); }
    });
});
card.querySelector('button').onclick = () => card.hidden = true;
document.addEventListener('keydown', e => { if (e.key === 'Escape') card.hidden = true; });