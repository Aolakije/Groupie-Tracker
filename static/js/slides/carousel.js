import { $container, $track, $preview, $progress } from './elements.js';

let artists = [];
let current = 0; // real index (0..n-1)
let pos = 1;     // track index (1..n) because of the leading clone
let timer = null;

function setTrackTransition(on) {
    $track().style.transition = on ? 'transform 600ms cubic-bezier(.4,0,.2,1)' : 'none';
}

function applyTransform() {
    $track().style.transform = `translateX(-${pos * 100}%)`;
}

function updateProgress() {
    const n = artists.length || 1;
    $progress().style.width = `${((current + 1) / n) * 100}%`;
}

function updatePreviewClasses() {
    const n = artists.length;
    const nodes = $preview().querySelectorAll('.preview-slide');
    nodes.forEach((node, i) => {
        node.classList.remove('prev', 'active', 'next', 'hidden');
        const prevI = (current - 1 + n) % n;
        const nextI = (current + 1) % n;
        if (i === prevI) node.classList.add('prev');
        else if (i === current) node.classList.add('active');
        else if (i === nextI) node.classList.add('next');
        else node.classList.add('hidden');
    });
}

function syncRadio() {
    const radio = document.getElementById(`slide${current+1}`);
    if (radio && !radio.checked) radio.checked = true;
}

function goTo(i) {
    if (!artists.length) return;
    const n = artists.length;
    const target = (i + n) % n;

    if (target === (current + 1) % n) { next(); return; }
    if (target === (current - 1 + n) % n) { prev(); return; }

    current = target;
    pos = target + 1;
    setTrackTransition(false);
    applyTransform();
    void $track().offsetWidth;
    setTrackTransition(true);

    updateProgress();
    updatePreviewClasses();
    syncRadio();
    restartAuto();
}

function next() {
    const n = artists.length; if (!n) return;
    pos += 1;
    current = (current + 1) % n;
    applyTransform();
    updateProgress();
    updatePreviewClasses();
    syncRadio();
    restartAuto();
}

function prev() {
    const n = artists.length; if (!n) return;
    pos -= 1;
    current = (current - 1 + n) % n;
    applyTransform();
    updateProgress();
    updatePreviewClasses();
    syncRadio();
    restartAuto();
}

function startAuto() {
    stopAuto();
    timer = setInterval(next, 5000);
}

function stopAuto() {
    if (timer) clearInterval(timer);
    timer = null;
}

function restartAuto() { stopAuto(); startAuto(); }

function setupControls() {
    const prevBtn = document.getElementById('previewPrevBtn');
    const nextBtn = document.getElementById('previewNextBtn');

    if (prevBtn) prevBtn.addEventListener('click', prev);
    if (nextBtn) nextBtn.addEventListener('click', next);

    const area = $container();

    // area.addEventListener('previewPrevBtn', prev);
    // area.addEventListener('previewNextBtn', next);
    area.addEventListener('mouseenter', stopAuto);
    area.addEventListener('mouseleave', startAuto);

    document.addEventListener('visibilitychange', () => {
        if (document.hidden) stopAuto(); else startAuto();
    });

    document.addEventListener('keydown', (e) => {
        if (e.key === 'ArrowLeft')  { e.preventDefault(); prev(); }
        if (e.key === 'ArrowRight') { e.preventDefault(); next(); }
    });

    // seamless wrap
    $track().addEventListener('transitionend', () => {
        const n = artists.length;
        if (!n) return;
        if (pos === n + 1) { // moved to trailing clone, snap to first real
            setTrackTransition(false);
            pos = 1;
            applyTransform();
            void $track().offsetWidth;
            setTrackTransition(true);
        } else if (pos === 0) { // moved to leading clone, snap to last real
            setTrackTransition(false);
            pos = n;
            applyTransform();
            void $track().offsetWidth;
            setTrackTransition(true);
        }
    });
}

export function initCarousel(initialArtists) {
    artists = initialArtists.slice();
    // start at first real slide
    current = 0;
    pos = 1;
    setTrackTransition(false);
    applyTransform();
    void $track().offsetWidth;
    setTrackTransition(true);

    updateProgress();
    updatePreviewClasses();
    setupControls();
    startAuto();

    return {
        goTo, next, prev,
        startAuto, stopAuto, restartAuto,
        updatePreviewClasses, updateProgress
    };
}
