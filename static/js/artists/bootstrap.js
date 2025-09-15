import { state, dom, $ } from './state.js';
import { api, prefetchFilters, fetchArtistsPage } from './api.js';
import { appendTiles, updateResultsCount, updatePager, wireOverlayClicks, decadeToRange } from './ui.js';

async function loadPage({ reset = false } = {}) {
  if (state.isLoadingPage) return;
  state.isLoadingPage = true;
  updatePager();

  try {
    if (reset) {
      state.page = 1; state.total = 0; state.allArtists = [];
      dom.$grid.innerHTML = ''; dom.$results.style.display = 'none';
    }
    if (state.page === 1) { dom.$loading.style.display = 'block'; dom.$error.style.display = 'none'; }

    const data = await fetchArtistsPage();
    const items = data.items || [];
    state.total = data.total || (state.allArtists.length + items.length);
    items.forEach(a => { state.artistById[a.id] = a; });
    state.allArtists = state.allArtists.concat(items);

    appendTiles(items);
    updateResultsCount();

    state.page += 1;
    dom.$loading.style.display = 'none';
  } catch (err) {
    console.error(err);
    dom.$loading.style.display = 'none';
    dom.$error.style.display = 'block';
    dom.$error.textContent = 'Error: Unable to load artists.';
  } finally {
    state.isLoadingPage = false;
    updatePager();
  }
}

/* ===== URL seeding (optional): ?artist=ID or ?artist=Queen ===== */
async function seedArtistFromURL() {
  const url = new URL(location.href);
  const val = url.searchParams.get('artist');
  if (!val) return;
  if (/^\d+$/.test(val)) {
    state.filter_id = parseInt(val, 10);
    try {
      const info = await api(`/api/v1/artists/${state.filter_id}`);
      const name = info?.name || '';
      $('nameInput').value = name;
    } catch {}
  } else {
    state.filter_query = decodeURIComponent(val);
    $('nameInput').value = state.filter_query;
  }
}

/* ===== Filter bindings ===== */
// decade select
$('yearSelect').addEventListener('change', () => {
  const r = decadeToRange($('yearSelect').value);
  state.yearMin = r.min; state.yearMax = r.max;
  loadPage({ reset: true });
});

// name suggestions
const $nameInput = $('nameInput'), $nameSuggest = $('nameSuggest');
let nameDebounce, reloadDebounce;
$nameInput.addEventListener('input', () => {
  state.filter_id = null; state.filter_query = $nameInput.value.trim();
  clearTimeout(nameDebounce);
  clearTimeout(reloadDebounce)
  if (!state.filter_query) {
    $nameSuggest.hidden = true;
    loadPage({ reset: true }); return;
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
  $nameInput.value = it.textContent; $nameSuggest.hidden = true;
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

// Location mode + suggest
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

// grid-pager button
document.addEventListener('click', (e) => {
  if (e.target.closest('.js-load-more')) loadPage();
});

wireOverlayClicks();

(async function init() {
  dom.$loading.style.display = 'block';
  await prefetchFilters();
  await seedArtistFromURL();
  await loadPage({ reset: true });
})();
