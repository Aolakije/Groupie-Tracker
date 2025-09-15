import { state, dom, $ } from './state.js';
import { api, prefetchFilters, fetchArtistsPageWithFilters, fetchRelationFor, fetchArtistDetails } from './api.js';
import {
  decadeToRange, cardHTML, renderRelationsSummary, observeCard,
  skeletonRelations, appendCards, updateResultsCount, updatePager,
  openRelationsModal, showMembersPopover, hideMembersPopover
} from './ui.js';

/* ========= Paging ========= */
export async function loadPage({ reset = false } = {}) {
  if (state.isLoadingPage) return;
  state.isLoadingPage = true;
  updatePager();

  try {
    if (reset) {
      state.page = 1; state.total = 0; state.allArtists = [];
      dom.$grid.innerHTML = ''; dom.$results.style.display = 'none';
    }
    if (state.page === 1) { dom.$loading.style.display = 'block'; dom.$error.style.display = 'none'; }

    const data = await fetchArtistsPageWithFilters();
    const items = data.items || [];
    state.total = data.total || (state.allArtists.length + items.length);

    items.forEach(a => { state.artistById[a.id] = a; });
    state.allArtists = state.allArtists.concat(items);
    appendCards(items);
    updateResultsCount();

    state.page += 1;
    dom.$loading.style.display = 'none';
  } catch (err) {
    console.error(err);
    dom.$loading.style.display = 'none';
    dom.$error.style.display = 'block';
    dom.$error.textContent = 'Error: Unable to load data from server.';
  } finally {
    state.isLoadingPage = false;
    updatePager();
  }
}

async function seedArtistFromURL() {
  const url = new URL(location.href);
  const val = url.searchParams.get('artist');
  if (!val) return;

  // number → exact ID; text → name query
  if (/^\d+$/.test(val)) {
    state.filter_id = parseInt(val, 10);
    try {
      const info = await api(`/api/v1/artists/${state.filter_id}`);
      const name = info?.name || '';
      document.getElementById('nameInput').value = name;   // show the name in the input
    } catch {
      // if fetch fails, fall back to plain id filter
    }
  } else {
    state.filter_query = decodeURIComponent(val);
    document.getElementById('nameInput').value = state.filter_query;
  }
}

async function maybeAutoOpenModal() {
  const url = new URL(location.href);
  if (url.searchParams.get('open') !== 'relations') return;
  if (!state.filter_id) return;

  await fetchRelationFor(state.filter_id);
  openRelationsModal(state.filter_id);
}

/* ========= Events ========= */
// decade select → set bounds & reset
$('yearSelect').addEventListener('change', () => {
  const r = decadeToRange($('yearSelect').value);
  state.yearMin = r.min; state.yearMax = r.max;
  loadPage({ reset: true });
});

// name suggestions (debounced)
const $nameInput = $('nameInput'), $nameSuggest = $('nameSuggest');
let nameDebounce, reloadDebounce;
$nameInput.addEventListener('input', () => {
  state.filter_id = null; state.filter_query = $nameInput.value.trim();
  clearTimeout(nameDebounce);
  clearTimeout(reloadDebounce);
  if (!state.filter_query) {
    $nameSuggest.hidden = true; 
    const url = new URL(location.href);
    url.searchParams.delete('artist');
    history.replaceState(null, '', url);
    loadPage({ reset: true });
    return;
  }

  reloadDebounce = setTimeout(() => {
    loadPage({ reset: true });
  }, 250);

  nameDebounce = setTimeout(async () => {
    try {
      const res = await api(`/api/v1/lookup/artist-names?query=${encodeURIComponent(state.filter_query)}&limit=20`);
      const items = res.items || [];
      if (items.length === 0) { $nameSuggest.hidden = true; return; }
      $nameSuggest.innerHTML = items.map(it => `<div class="suggest-item" data-id="${it.id}">${it.name}</div>`).join('');
      $nameSuggest.hidden = false;
    } catch { $nameSuggest.hidden = true; }
  }, 300);
});

$nameSuggest.addEventListener('keydown', (e) => {
  if (e.key === 'Enter') {
    $nameSuggest.hidden = true;
    loadPage({ reset: true });
  }
});

$nameSuggest.addEventListener('click', (e) => {
  const it = e.target.closest('.suggest-item'); if (!it) return;
  state.filter_id = parseInt(it.getAttribute('data-id'), 10);
  state.filter_query = "";
  $nameInput.value = it.textContent;
  $nameSuggest.hidden = true;
  const url = new URL(location.href);
  url.searchParams.set('artist', String(state.filter_id));
  history.replaceState(null, '', url);
  loadPage({ reset: true });
});

// Members =
$('membersEq').addEventListener('change', () => {
  state.filter_members = $('membersEq').value; loadPage({ reset: true });
});

// Concert year
$('concertYear').addEventListener('change', () => {
  state.filter_concertYear = $('concertYear').value; loadPage({ reset: true });
});

// Location (city/country)
const $locInput = $('locInput'), $locSuggest = $('locSuggest');
let locMode = 'city';
document.querySelectorAll('input[name="locMode"]').forEach(r => {
  r.addEventListener('change', () => {
    locMode = r.value; $locInput.value = '';
    state.filter_city = ""; state.filter_country = "";
    $locSuggest.hidden = true;
    loadPage({ reset: true });
  });
});
let locDebounce;
$locInput.addEventListener('input', () => {
  const q = $locInput.value.trim().toLowerCase();
  clearTimeout(locDebounce);
  if (!q) { $locSuggest.hidden = true; state.filter_city=""; state.filter_country=""; loadPage({ reset: true }); return; }
  locDebounce = setTimeout(() => {
    const pool = locMode === 'city' ? state.cityOptions : state.countryOptions;
    const items = pool.filter(b => (b.label || "").toLowerCase().includes(q)).slice(0, 20);
    if (items.length === 0) { $locSuggest.hidden = true; return; }
    $locSuggest.innerHTML = items.map(b => `<div class="suggest-item" data-slug="${b.key}">${b.label}</div>`).join('');
    $locSuggest.hidden = false;
  }, 200);
});
$locSuggest.addEventListener('click', (e) => {
  const it = e.target.closest('.suggest-item'); if (!it) return;
  const slug = it.getAttribute('data-slug');
  $locInput.value = it.textContent; $locSuggest.hidden = true;
  if (locMode === 'city') { state.filter_city = slug; state.filter_country = ""; }
  else { state.filter_country = slug; state.filter_city = ""; }
  loadPage({ reset: true });
});

// Has concerts
$('hasConcerts').addEventListener('change', (e) => {
  state.filter_hasConcerts = !!e.target.checked; loadPage({ reset: true });
});

// Reset
$('resetFilters').addEventListener('click', () => {
  state.filter_id = null; state.filter_query = ""; $('nameInput').value = ""; $('nameSuggest').hidden = true;
  state.filter_members = ""; $('membersEq').value = "";
  state.yearMin = null; state.yearMax = null; $('yearSelect').value = "";
  state.filter_concertYear = ""; $('concertYear').value = "";
  state.filter_city = ""; state.filter_country = ""; $('locInput').value = ""; $('locSuggest').hidden = true;
  state.filter_hasConcerts = false; $('hasConcerts').checked = false;
  document.querySelector('input[name="locMode"][value="city"]').checked = true; locMode = 'city';
  loadPage({ reset: true });
});

// Pager & modal triggers
document.addEventListener('click', (e) => {
  if (e.target.closest('.js-load-more')) loadPage();
  if (e.target.closest('.js-view-all')) {
    const id = parseInt(e.target.closest('.js-view-all').getAttribute('data-id'), 10);
    if (state.relationsById[id]) openRelationsModal(id);
    else fetchRelationFor(id).then(() => openRelationsModal(id));
  }
});

// Members popover (hover/focus/tap)
document.addEventListener('mouseenter', async (e) => {
  const pill = e.target.closest('[data-role="members-pill"]'); if (!pill) return;
  const id = parseInt(pill.getAttribute('data-id'), 10);
  try {
    const d = await fetchArtistDetails(id);
    const members = Array.isArray(d.members) ? d.members : [];
    pill.setAttribute('aria-expanded', 'true');
    showMembersPopover(pill, members);
  } catch {}
}, true);
document.addEventListener('mouseleave', (e) => {
  const pill = e.target.closest('[data-role="members-pill"]'); if (!pill) return;
  pill.setAttribute('aria-expanded', 'false'); hideMembersPopover();
}, true);
document.addEventListener('focusin', async (e) => {
  const pill = e.target.closest('[data-role="members-pill"]'); if (!pill) return;
  const id = parseInt(pill.getAttribute('data-id'), 10);
  try {
    const d = await fetchArtistDetails(id);
    const members = Array.isArray(d.members) ? d.members : [];
    pill.setAttribute('aria-expanded', 'true');
    showMembersPopover(pill, members);
  } catch {}
});
document.addEventListener('focusout', (e) => {
  if (e.target.matches('[data-role="members-pill"]')) {
    e.target.setAttribute('aria-expanded', 'false'); hideMembersPopover();
  }
});
document.addEventListener('click', (e) => {
  if (e.target.closest('[data-role="members-pill"]') || (document.querySelector('.popover')?.contains(e.target))) return;
  hideMembersPopover();
});
window.addEventListener('keydown', (e) => { if (e.key === 'Escape') hideMembersPopover(); });

/* ========= Boot ========= */
(async function init() {
  dom.$loading.style.display = 'block';
  await prefetchFilters();
  await seedArtistFromURL();
  await loadPage({ reset: true });
  await maybeAutoOpenModal();
})();
