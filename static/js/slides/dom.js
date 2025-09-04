import { $container, $track, $dots, $preview } from './elements.js';
import { fmtDate, formatMembers } from './helpers.js';

export function createRadios(n) {
    document.querySelectorAll('#slideshowContainer input[type="radio"][name="slide"]').forEach(el => el.remove());
    for (let i = 0; i < n; i++) {
        const input = document.createElement('input');
        input.type = 'radio';
        input.name = 'slide';
        input.id = `slide${i+1}`;
        if (i === 0) input.checked = true;
        $container().prepend(input);
    }
}

export function createSlides(items) {
    const track = $track();
    track.innerHTML = '';

    const build = (a, i) => {
        const el = document.createElement('div');
        el.className = 'slide';
        el.style.backgroundImage = `url('${a.imageBig || a.image}')`;
        el.setAttribute('role', 'group');
        el.setAttribute('aria-roledescription', 'slide');
        el.setAttribute('aria-label', `${i+1} of ${items.length}`);

        el.innerHTML = `
            <div class="content">
                <div class="artist-tag">Est. ${a.creationDate ?? ''}</div>
                <div class="title">${(a.name||'').toUpperCase()}</div>

                ${a.teaser ? `<p class="teaser">${a.teaser}</p>` : ''}

                <div class="stats">
                    <span>${formatMembers(a)}</span>
                    <span>•</span>
                    <span>First album: <strong>${fmtDate(a.firstAlbum)}</strong></span>
                </div>

                ${ (a.genres && a.genres.length) ? `
                    <div class="meta-block">
                        <div class="meta-label">Genres</div>
                        <div class="chips">
                            ${a.genres.slice(0,3).map(g => `<span class="chip">${g}</span>`).join('')}
                        </div>
                    </div>` : '' }

                ${ (a.top_songs && a.top_songs.length) ? `
                    <div class="meta-block">
                        <div class="meta-label">Top Songs</div>
                        <ul class="songs">
                            ${a.top_songs.slice(0,3).map(s => `<li title="${s}">${s}</li>`).join('')}
                        </ul>
                    </div>` : '' }

                <div class="actions">
                    <button class="btn" type="button" onclick="location.href='/artist/${a.id}'">View artist</button>
                    <button class="btn ghost" type="button" onclick="location.href='/dates?artist_id=${a.id}'">See dates</button>
                    <button class="btn ghost" type="button" onclick="location.href='/locations?artist_id=${a.id}'">See locations</button>
                </div>
            </div>
        `;

        el.addEventListener('click', (e) => {
            if (!(e.target instanceof HTMLButtonElement)) {
                if (a.id) location.href = `/artist/${a.id}`;
            }
        });
        return el;
    };

    const n = items.length;
    if (!n) return;

    // wrap with clones
    track.appendChild(build(items[n-1], n-1));
    items.forEach((a, i) => track.appendChild(build(a, i)));
    track.appendChild(build(items[0], 0));
}

export function createDots(n, onClick) {
    const dots = $dots();
    dots.innerHTML = '';
    for (let i = 0; i < n; i++) {
        const lab = document.createElement('button');
        lab.className = 'nav-label';
        lab.type = 'button';
        lab.setAttribute('aria-label', `Go to slide ${i+1}`);
        lab.addEventListener('click', () => onClick(i));
        dots.appendChild(lab);
    }
}

export function createPreviews(items, onClick) {
    const host = $preview();
    host.querySelectorAll('.preview-slide').forEach(n => n.remove());

    items.forEach((a, i) => {
        const p = document.createElement('div');
        p.className = 'preview-slide';
        p.style.backgroundImage = `url('${a.imageSmall || a.image}')`;
        p.setAttribute('aria-label', `${a.name}`);
        p.addEventListener('click', () => onClick(i));
        host.appendChild(p);
    });
}
