import { state, dom } from './state.js';
import { fetchRelationFor } from './api.js';

export function decadeToRange(d) {
  switch (d) {
    case '1970s': return { min: 1970, max: 1979 };
    case '1980s': return { min: 1980, max: 1989 };
    case '1990s': return { min: 1990, max: 1999 };
    case '2000s': return { min: 2000, max: 2009 };
    case '2010s': return { min: 2010, max: 2019 };
    case '2020s': return { min: 2020, max: 2029 };
    default:      return { min: null, max: null };
  }
}

export function tileHTML(a) {
  return `
    <a class="artist-tile" href="/artist/${a.id}" aria-label="Open artist ${a.name}">
      <div class="tile-ring">
        <img src="${a.image}" alt="${a.name}" loading="lazy"
             onerror="this.src='data:image/svg+xml,<svg xmlns=%22http://www.w3.org/2000/svg%22 width=%22120%22 height=%22120%22 viewBox=%220 0 120 120%22><rect width=%22120%22 height=%22120%22 fill=%22%230b1520%22/><text x=%2260%22 y=%2265%22 text-anchor=%22middle%22 fill=%22%23666%22 font-size=%2214%22>No Image</text></svg>'">
        <div class="tile-hover">
          <button class="btn-ghost sm" data-action="dates" data-id="${a.id}" tabindex="-1">Dates</button>
          <button class="btn-ghost sm" data-action="locations" data-id="${a.id}" tabindex="-1">Locations</button>
          <button class="btn-ghost sm" data-action="relations" data-id="${a.id}" tabindex="-1">Relations</button>
        </div>
      </div>
      <div class="tile-caption">
        <div class="tile-name">${a.name}</div>
        <div class="tile-meta">
          <span class="chip">Since ${a.creation_year}</span>
          <span class="chip">${a.member_count} ${a.member_count === 1 ? 'member' : 'members'}</span>
          <span class="dot has-concerts" hidden title="Has concerts"></span>
        </div>
      </div>
    </a>
  `;
}

export function appendTiles(items) {
  const html = items.map(tileHTML).join('');
  dom.$grid.insertAdjacentHTML('beforeend', html);
  items.forEach(a => observeTile(a.id)); // lazy relation
}

export function updateResultsCount() {
  const n = state.allArtists.length;
  if (n === 0) dom.$results.style.display = 'none';
  else { dom.$results.style.display = 'block'; dom.$results.textContent = `Showing ${n} artist${n !== 1 ? 's' : ''}`; }
}

export function updatePager() {
  const more = state.allArtists.length < state.total;
  if (!more) {
    dom.$pager.innerHTML = state.allArtists.length
      ? '<div class="pager-end">End of results</div>'
      : '';
    return;
  }
  dom.$pager.innerHTML = `
    <button class="btn load-more js-load-more" ${state.isLoadingPage ? 'disabled' : ''}>
      ${state.isLoadingPage ? 'Loading…' : 'Load more'}
    </button>
  `;
}

/* Lazy: mark has-concerts when relation loads */
let io = null;
function getObserver() {
  if (io) return io;
  io = new IntersectionObserver((entries) => {
    entries.forEach(entry => {
      if (!entry.isIntersecting) return;
      const el = entry.target; io.unobserve(el);
      const id = parseInt(el.getAttribute('data-artist-id'), 10);
      fetchRelationFor(id).then(mapping => {
        const link = dom.$grid.querySelector(`a.artist-tile[href="/artist/${id}"]`);
        const dot = link?.querySelector('.dot.has-concerts');
        if (!dot) return;
        const hasAny = Array.isArray(mapping) && mapping.length > 0;
        if (hasAny) dot.hidden = false;
      }).catch(() => {});
    });
  }, { root: null, rootMargin: '150px', threshold: 0.01 });
  return io;
}

export function observeTile(id) {
  const marker = document.createElement('div');
  marker.setAttribute('data-artist-id', String(id));
  marker.style.height = '1px'; marker.style.width = '1px'; marker.style.opacity = '0';
  const host = dom.$grid.querySelector(`a.artist-tile[href="/artist/${id}"] .tile-ring`);
  if (!host) return;
  host.appendChild(marker);
  getObserver().observe(marker);
}

/* overlay button click -> deep link on details */
export function wireOverlayClicks() {
  document.addEventListener('click', (e) => {
    const btn = e.target.closest('.tile-hover .btn-ghost.sm');
    if (!btn) return;
    e.preventDefault();
    const id = btn.getAttribute('data-id');
    const action = btn.getAttribute('data-action');
    const href =
      action === 'locations' ? `/locations?artist=${id}` :
      action === 'dates'     ? `/dates?artist=${id}` :
                               `/relation?artist=${id}`;
    window.location.assign(href);
  });
}
