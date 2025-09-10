import { state, dom } from './state.js';
import { fetchArtist, fetchRelation, fetchTeaserFor, computeInsights } from './api.js';
import {
  deriveFromRelation, renderHero, renderHighlights, renderYearBars, renderTopCities,
  renderDiscog, renderMembers, openConcertsModal, closeModalOnClicks, wireScrollSpy, jumpTo,
  renderInsightsSkeleton, renderInsightsCards, buildLocalInsights
} from './ui.js';

/* id from /artist/{id} */
function parseArtistId() {
  const parts = location.pathname.split('/').filter(Boolean); // ["artist","{id}"]
  state.id = parseInt(parts[1], 10);
}

/* hash deep-link */
function handleInitialHash() {
  const h = (location.hash || '').toLowerCase();
  if (h === '#dates' || h === '#relations' || h === '#locations') jumpTo('touring');
}

/* button wiring */
function wireUI() {
  if (dom.btnAllConcerts) dom.btnAllConcerts.addEventListener('click', openConcertsModal);
  if (dom.btnAllMembers) dom.btnAllMembers.addEventListener('click', () => {
    // simple members list in modal (reusing concerts modal layout)
    const list = state.artist?.members || [];
    const html = `
      <div class="modal-backdrop" data-close></div>
      <div class="modal" role="dialog" aria-modal="true" aria-label="All members">
        <div class="modal-header">
          <div class="modal-title">Members — ${state.artist?.name || ''}</div>
          <button class="modal-close" data-close>✕</button>
        </div>
        <div class="modal-body">
          ${list.length ? list.map(m => `<div style="padding:8px 0; border-bottom:1px dashed rgba(255,255,255,.12);">${m}</div>`).join('')
                         : '<div class="muted">No data.</div>'}
        </div>
      </div>`;
    document.body.classList.add('no-scroll');
    dom.modalRoot.innerHTML = html;
  });

  dom.btnComputeInsights.addEventListener('click', async () => {
    // show skeleton
    renderInsightsSkeleton();
    dom.btnComputeInsights.disabled = true;

    // Try server-side insights; fallback to client-side
    let data = null;
    try {
      data = await computeInsights();              // /api/v1/artists/{id}/insights
    } catch (_) { /* ignore */ }

    if (!data || data.error) {
      // compute locally from relation if API fails
      data = buildLocalInsights();
    }

    renderInsightsCards(data);
  });


  // Click a bar -> filter by that year
  if (dom.yearBars) {
    dom.yearBars.addEventListener('click', (e) => {
      const bar = e.target.closest('.year-bar');
      if (!bar) return;
      const year = bar.querySelector('.lbl')?.textContent?.trim();
      if (year) openConcertsModal({ year });
    });
  }

  // Click a city row -> filter to that city
  if (dom.citiesList) {
    dom.citiesList.addEventListener('click', (e) => {
      const row = e.target.closest('.city-row');
      if (!row) return;
      const name = row.querySelector('.name')?.textContent?.trim();
      // find slug from relation (to keep popup consistent)
      const hit = (state.relation || []).find(m => m.city === name);
      openConcertsModal({ cityName: name, citySlug: hit?.slug });
    });
  }


  closeModalOnClicks();
  wireScrollSpy();
}

function escapeHTML(s) {
  return s.replace(/[&<>"']/g, m => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[m]));
}

/* boot */
(async function init() {
  parseArtistId();
  wireUI();

  // Load base payloads
  const [artist] = await Promise.all([fetchArtist()]);
  const teaser = await fetchTeaserFor().catch(() => null);

  renderHero({ artist, teaser });
  renderMembers();
  renderDiscog(teaser);

  // Touring / Overview: relation
  await fetchRelation().catch(() => (state.relation = []));
  deriveFromRelation();
  
  // Auto-show insights without clicking the button:
  renderInsightsCards(buildLocalInsights());
  dom.btnComputeInsights.style.display = 'none';

  renderHighlights();
  renderYearBars();
  renderTopCities();

  // Debug view (optional; comment out if you want)
  setDebug({ artist: state.artist, relation: state.relation, teaser });

  handleInitialHash();
})();
