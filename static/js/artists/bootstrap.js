import { state, dom } from './state.js';
import { fetchArtistsPage } from './api.js';
import { appendTiles, updateResultsCount, updatePager, wireOverlayClicks } from './ui.js';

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

// pager button
document.addEventListener('click', (e) => {
  if (e.target.closest('.js-load-more')) loadPage();
});

wireOverlayClicks();

(async function init() {
  dom.$loading.style.display = 'block';
  await loadPage({ reset: true });
})();
