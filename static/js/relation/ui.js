import { state, dom, $ } from './state.js';
import { fetchRelationFor } from './api.js';

/* ========= Decade → server range ========= */
export function decadeToRange(d) {
  switch (d) {
    case '1970s': return { min: 1970, max: 1979 };
    case '1980s': return { min: 1980, max: 1989 };
    case '1990s': return { min: 1990, max: 1999 };
    case '2000s': return { min: 2000, max: 2009 };
    case '2010s': return { min: 2010, max: 2019 };
    case '2020s': return { min: 2020, max: 2029 };
    default: return { min: null, max: null };
  }
}

export function skeletonRelations() {
  return `
    <div class="relations-skeleton">
      <div class="sk-line" style="width:60%"></div>
      <div class="sk-line" style="width:40%"></div>
      <div class="sk-line" style="width:70%"></div>
    </div>`;
}

export function cardHTML(a) {
  return `
    <div class="artist-card" data-artist-id="${a.id}">
      <div class="artist-header">
        <div class="artist-name">${a.name}</div>
        <img src="${a.image}" alt="${a.name}" class="artist-image"
             onerror="this.src='data:image/svg+xml,<svg xmlns=%22http://www.w3.org/2000/svg%22 width=%22120%22 height=%22120%22 viewBox=%220 0 120 120%22><rect width=%22120%22 height=%22120%22 fill=%22%23e9ecef%22/><text x=%2260%22 y=%2265%22 text-anchor=%22middle%22 fill=%22%23666%22 font-size=%2214%22>No Image</text></svg>'">
      </div>

      <div class="section">
        <div class="section-title">Members</div>
        <div class="members-list">
          <span class="member-tag" data-role="members-pill" data-id="${a.id}" tabindex="0"
                aria-haspopup="true" aria-expanded="false">
            ${a.member_count} member${a.member_count !== 1 ? 's' : ''}
          </span>
          <span class="member-tag">Since ${a.creation_year}</span>
        </div>
      </div>

      <div class="section">
        <div class="section-title">Concert Relations</div>
        <div class="relations-list" id="rel-${a.id}">
          ${skeletonRelations()}
        </div>
      </div>
    </div>
  `;
}

/* ========= Relations summary (top 3 cities, 3 dates each) ========= */
export function renderRelationsSummary(id, mapping) {
  if (!mapping || mapping.length === 0) {
    return '<div class="relation-item">No concert relations available</div>';
  }
  const sorted = mapping.slice().sort((a, b) => {
    const da = (a.dates || []).length;
    const db = (b.dates || []).length;
    if (da !== db) return db - da;
    return a.city.toLowerCase() < b.city.toLowerCase() ? -1 : 1;
  });

  const top = sorted.slice(0, 3);
  const moreCount = Math.max(0, sorted.length - top.length);

  const inner = top.map(entry => {
    const dates = (entry.dates || []);
    const datesPreview = dates.slice(0, 3).join(', ');
    const extraDates = Math.max(0, dates.length - 3);
    return `
      <div class="relation-item">
        <div class="relation-location">${entry.city}</div>
        <div class="relation-dates">
          ${datesPreview}${extraDates > 0 ? `, <span class="muted">+${extraDates} more</span>` : ''}
        </div>
      </div>
    `;
  }).join('');

  const viewAllLink = `
    <div class="relations-actions">
      <button class="btn-ghost js-view-all" data-id="${id}">
        View all concerts${moreCount > 0 ? ` (+${moreCount} more cities)` : ''}
      </button>
    </div>
  `;
  return inner + viewAllLink;
}

/* ========= IntersectionObserver (lazy relations) ========= */
let io = null;
function getObserver() {
  if (io) return io;
  io = new IntersectionObserver((entries) => {
    entries.forEach(entry => {
      if (!entry.isIntersecting) return;
      const card = entry.target;
      const id = parseInt(card.getAttribute('data-artist-id'), 10);
      io.unobserve(card);
      fetchRelationFor(id)
        .then(mapping => {
          const mount = document.getElementById(`rel-${id}`);
          if (mount) mount.innerHTML = renderRelationsSummary(id, mapping);
        })
        .catch(() => {
          const mount = document.getElementById(`rel-${id}`);
          if (mount) mount.innerHTML = '<div class="relation-item">Failed to load relations</div>';
        });
    });
  }, { root: null, rootMargin: '150px', threshold: 0.01 });
  return io;
}

export function observeCard(id) {
  const card = dom.$grid.querySelector(`.artist-card[data-artist-id="${id}"]`);
  if (card) getObserver().observe(card);
}

/* ========= List helpers ========= */
export function appendCards(items) {
  const html = items.map(cardHTML).join('');
  dom.$grid.insertAdjacentHTML('beforeend', html);
  items.forEach(a => observeCard(a.id));
}

export function updateResultsCount() {
  const count = state.allArtists.length;
  if (count === 0) dom.$results.style.display = 'none';
  else {
    dom.$results.style.display = 'block';
    dom.$results.textContent = `Showing ${count} artist${count !== 1 ? 's' : ''}`;
  }
}

export function updatePager() {
  const loaded = state.allArtists.length;
  const more = loaded < state.total;
  if (!more) {
    dom.$pager.innerHTML = loaded > 0 ? `<div class="pager-end">End of results</div>` : '';
    return;
  }
  dom.$pager.innerHTML = `
    <button class="btn load-more js-load-more" ${state.isLoadingPage ? 'disabled' : ''}>
      ${state.isLoadingPage ? 'Loading…' : 'Load more'}
    </button>
  `;
}

/* ========= Modal ========= */
export function openRelationsModal(artistId) {
  const artist = state.artistById[artistId];
  const mapping = state.relationsById[artistId] || [];
  const content = `
    <div class="modal-backdrop" data-role="modal-close"></div>
    <div class="modal" role="dialog" aria-modal="true" aria-label="All concerts for ${artist?.name || 'artist'}">
      <div class="modal-header">
        <div class="modal-title">${artist?.name || 'Artist'} — Concerts</div>
        <button class="modal-close" aria-label="Close" data-role="modal-close">✕</button>
      </div>
      <div class="modal-body">
        <input id="modalFilter" class="modal-filter" type="text" placeholder="Filter cities…" aria-label="Filter cities">
        <div id="modalList" class="modal-list">
          ${mapping.map(entry => `
            <div class="modal-city">
              <div class="city-name">${entry.city}</div>
              <div class="city-dates">${(entry.dates || []).join(', ')}</div>
            </div>
          `).join('')}
        </div>
      </div>
    </div>
  `;
  dom.$modalRoot.innerHTML = content;
  document.body.classList.add('no-scroll');

  const $filter = $('modalFilter');
  const $list = $('modalList');
  if ($filter && $list) {
    $filter.addEventListener('input', (e) => {
      const q = e.target.value.toLowerCase();
      $list.querySelectorAll('.modal-city').forEach(node => {
        const name = node.querySelector('.city-name').textContent.toLowerCase();
        node.style.display = name.includes(q) ? '' : 'none';
      });
    });
  }

  const close = () => { dom.$modalRoot.innerHTML = ''; document.body.classList.remove('no-scroll'); };
  dom.$modalRoot.addEventListener('click', (e) => {
    if (e.target.matches('[data-role="modal-close"]')) close();
  }, { once: true });
  const esc = (e) => { if (e.key === 'Escape') { close(); window.removeEventListener('keydown', esc); } };
  window.addEventListener('keydown', esc);
}

/* ========= Members popover ========= */
export let activePopover = null;
export function showMembersPopover(target, members) {
  hideMembersPopover();
  const rect = target.getBoundingClientRect();
  const pop = document.createElement('div');
  pop.className = 'popover';
  pop.setAttribute('role', 'dialog');
  pop.innerHTML = `
    <div class="popover-inner">
      <div class="popover-title">Members</div>
      <ul class="popover-list">${members.map(m => `<li>${m}</li>`).join('')}</ul>
    </div>
  `;
  document.body.appendChild(pop);
  const top = rect.bottom + window.scrollY + 8;
  const left = rect.left + window.scrollX + (rect.width / 2);
  pop.style.top = `${top}px`;
  pop.style.left = `${left}px`;
  pop.style.transform = 'translateX(-50%)';
  activePopover = pop;
}
export function hideMembersPopover() {
  if (activePopover) { activePopover.remove(); activePopover = null; }
}
