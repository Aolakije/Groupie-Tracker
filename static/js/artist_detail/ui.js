import { state, dom } from './state.js';

/* ========== helpers ========== */
export function setDebug(payload) {
  if (!dom.debug) return;
  dom.debug.textContent = JSON.stringify(payload, null, 2);
}

export function deriveFromRelation() {
  const mapping = state.relation || [];

  // by-year histogram
  const counts = new Map();
  for (const entry of mapping) {
    for (const d of (entry.dates || [])) {
      const y = d.slice(0, 4);
      counts.set(y, (counts.get(y) || 0) + 1);
    }
  }
  state.byYear = [...counts.entries()]
    .map(([year, count]) => ({ year, count }))
    .sort((a, b) => a.year.localeCompare(b.year));

  // top cities
  const cities = mapping
    .map(e => ({ city: e.city, dates: e.dates || [], count: (e.dates || []).length }))
    .sort((a, b) => b.count - a.count || a.city.localeCompare(b.city));
  state.topCities = cities.slice(0, 8);
}

function fmtDecade(d) {
  if (!d) return '';
  const s = String(d);
  return s.endsWith('s') ? s : `${s}s`;
}

function summaryBullets(i) {
  const items = [];
  if (i?.formed_year)           items.push(`<li><strong>Formed:</strong> ${i.formed_year}</li>`);
  if (i?.most_active_decade)    items.push(`<li><strong>Most active decade:</strong> ${fmtDecade(i.most_active_decade)}</li>`);
  if (i?.top_countries?.[0]?.label)
                                items.push(`<li><strong>Strongest presence:</strong> ${i.top_countries[0].label}</li>`);
  if (Number.isFinite(i?.total_events))
                                items.push(`<li><strong>Recorded shows:</strong> ${i.total_events}</li>`);
  if (i?.last_show)             items.push(`<li><strong>Latest show:</strong> ${i.last_show}</li>`);
  return items.length ? `<ul class="bullets">${items.join('')}</ul>` : '<div class="muted">No summary.</div>';
}


/* ========== hero ========== */
export function renderHero({ artist, teaser }) {
  dom.artistName.textContent = artist.name;

  const img = artist.image || teaser?.image || '';
  dom.heroImage.src = img || '';
  dom.heroImage.alt = artist.name;

  // chips
  if (artist.creation_year) {
    dom.chipSince.hidden = false;
    dom.chipSince.textContent = `Since ${artist.creation_year}`;
  }
  if (Array.isArray(artist.members)) {
    dom.chipMembers.hidden = false;
    dom.chipMembers.textContent = `${artist.members.length} ${artist.members.length === 1 ? 'member' : 'members'}`;
  }
  if (artist.first_album_iso || artist.first_album_raw) {
    dom.chipFirstAlbum.hidden = false;
    dom.chipFirstAlbum.textContent = `First album ${artist.first_album_iso || artist.first_album_raw}`;
  }

  // teaser
  const line = teaser?.highlight?.teaser;
  if (line) {
    dom.artistTeaser.hidden = false;
    dom.artistTeaser.textContent = line;
  }

  // fast facts
  dom.factSince.textContent = artist.creation_year || '—';
  dom.factAlbum.textContent = artist.first_album_iso || artist.first_album_raw || '—';
  dom.factMembers.textContent = Array.isArray(artist.members) ? String(artist.members.length) : '—';

  // CTAs
  if (dom.ctaDates) dom.ctaDates.href = `/dates?artist=${state.id}`;
  if (dom.ctaLocations) dom.ctaLocations.href = `/locations?artist=${state.id}`;
  // Insights CTA already anchors #insights
}

/* ========== overview: highlights ========== */
export function renderHighlights() {
  const ul = dom.highlightsList;
  if (!ul) return;
  ul.innerHTML = '';

  const map = state.relation || [];
  if (map.length === 0) {
    ul.innerHTML = '<li>No concert data available.</li>';
    return;
  }

  // most active year
  const most = [...state.byYear].sort((a, b) => b.count - a.count)[0];
  if (most) {
    ul.insertAdjacentHTML('beforeend',
      `<li>Most active year: <strong>${most.year}</strong> (${most.count} shows)</li>`);
  }

  // top cities
  state.topCities.slice(0, 3).forEach(c => {
    ul.insertAdjacentHTML('beforeend',
      `<li>Frequent in <strong>${c.city}</strong> (${c.count} shows)</li>`);
  });

  // latest show date
  let latest = null;
  for (const e of map) for (const d of (e.dates || [])) latest = (!latest || d > latest) ? d : latest;
  if (latest) ul.insertAdjacentHTML('beforeend', `<li>Latest recorded show: <strong>${latest}</strong></li>`);
}

/* ========== touring: year bars ========== */
export function renderYearBars() {
  const host = dom.yearBars;
  if (!host) return;
  host.innerHTML = '';

  if (state.byYear.length === 0) {
    host.innerHTML = '<div class="muted">No timeline data.</div>';
    return;
  }
  const max = Math.max(...state.byYear.map(x => x.count));
  state.byYear.forEach(({ year, count }) => {
    const h = Math.max(8, Math.round((count / max) * 100));
    host.insertAdjacentHTML('beforeend',
      `<div class="year-bar" style="height:${h}%;" title="${year}: ${count}">
        <span class="lbl">${year}</span>
      </div>`);
  });
}

/* ========== touring: top cities list ========== */
export function renderTopCities() {
  const host = dom.citiesList;
  if (!host) return;
  host.innerHTML = '';
  if (!state.topCities.length) {
    host.innerHTML = '<div class="muted">No cities.</div>';
    return;
  }
  for (const c of state.topCities) {
    const preview = (c.dates || []).slice(0, 3).join(', ');
    const more = Math.max(0, (c.dates?.length || 0) - 3);
    host.insertAdjacentHTML('beforeend',
      `<div class="city-row">
         <div class="name">${c.city}</div>
         <div class="count">${c.count} • <span class="muted">${preview}${more > 0 ? `, +${more} more` : ''}</span></div>
       </div>`);
  }
}

/* ========== discog (from teaser) ========== */
export function renderDiscog(teaser) {
  const genres = teaser?.highlight?.genres || [];
  const songs  = teaser?.highlight?.top_songs || [];
  const text   = teaser?.highlight?.teaser || '';

  if (genres.length) {
    dom.genresRow.hidden = false;
    dom.genresRow.innerHTML = genres.map(g => `<span class="genre">${g}</span>`).join('');
  }
  if (songs.length) {
    dom.songsRow.hidden = false;
    dom.songsRow.innerHTML = songs.map(s => `
      <div class="song">
        <div class="ttl">${s}</div>
        <div class="muted">Top track</div>
      </div>`).join('');
  }
  if (text) {
    dom.teaserText.hidden = false;
    dom.teaserText.textContent = text;
  }
}

/* ========== members ========== */
export function renderMembers() {
  const list = state.artist?.members || [];
  dom.membersChips.innerHTML = list.slice(0, 12).map(m => `<span class="member">${m}</span>`).join('');
}

/* ========== modals ========== */
export function openConcertsModal(filter = {}) {
  const mapping = (state.relation || []).filter(e => {
    if (filter.citySlug && e.slug !== filter.citySlug) return false;
    if (filter.cityName && e.city !== filter.cityName) return false;
    if (filter.year) {
      return (e.dates || []).some(d => d.startsWith(String(filter.year)));
    }
    return true;
  });

  const titleBits = [
    'All concerts',
    filter.cityName ? `· ${filter.cityName}` : '',
    filter.year ? `· ${filter.year}` : ''
  ].join(' ').replace(/\s+/g, ' ').trim();

  const html = `
    <div class="modal-backdrop" data-close></div>
    <div class="modal" role="dialog" aria-modal="true" aria-label="${titleBits}">
      <div class="modal-header">
        <div class="modal-title">${titleBits} — ${state.artist?.name || ''}</div>
        <button class="modal-close" data-close>✕</button>
      </div>
      <div class="modal-body">
        ${mapping.length ? mapping.map(e => `
          <div style="margin:10px 0; padding:8px; border-bottom:1px dashed rgba(255,255,255,.12);">
            <div style="color:#d6ed17; font-weight:700;">${e.city}</div>
            <div class="muted">${(e.dates || []).join(', ')}</div>
          </div>`).join('')
        : '<div class="muted">No matching concerts.</div>'}
      </div>
    </div>`;
  document.body.classList.add('no-scroll');
  dom.modalRoot.innerHTML = html;
}


export function closeModalOnClicks() {
  dom.modalRoot.addEventListener('click', (e) => {
    if (e.target.matches('[data-close]') || e.target.classList.contains('modal-backdrop')) {
      dom.modalRoot.innerHTML = '';
      document.body.classList.remove('no-scroll');
    }
  });
}

/* ========== scroll spy ========== */
export function wireScrollSpy() {
  const links = [...document.querySelectorAll('[data-spy]')];
  const ids = links.map(a => a.getAttribute('href').slice(1));
  const sections = ids.map(id => document.getElementById(id)).filter(Boolean);

  const io = new IntersectionObserver((entries) => {
    entries.forEach(ent => {
      if (!ent.isIntersecting) return;
      const id = ent.target.id;
      links.forEach(a => a.classList.toggle('is-active', a.getAttribute('href') === `#${id}`));
      history.replaceState(null, '', `#${id}`);
    });
  }, { root: null, threshold: 0.45 });

  sections.forEach(s => io.observe(s));
}

/* ========== jump helper ========== */
export function jumpTo(id) {
  const el = document.getElementById(id);
  if (el) el.scrollIntoView({ behavior: 'smooth', block: 'start' });
}

/* ===================== INSIGHTS (robust, richer) ===================== */

function slugToCountryLabel(slug) {
  if (!slug) return 'Unknown';
  const s = String(slug).replace(/_/g, ' ').trim();
  if (s.toLowerCase() === 'usa') return 'USA';
  return s.replace(/\b\w/g, c => c.toUpperCase());
}
function isoToDate(iso) {
  if (!iso || typeof iso !== 'string' || iso.length < 10) return null;
  const d = new Date(iso.slice(0, 10));
  return Number.isNaN(d.getTime()) ? null : d;
}
function monthNamesShort() {
  return ['Jan','Feb','Mar','Apr','May','Jun','Jul','Aug','Sep','Oct','Nov','Dec'];
}

/** Local insights derived from state.relation (+ formed year from state.artist). */
export function buildLocalInsights() {
  const rel = Array.isArray(state.relation) ? state.relation : [];
  const months = Array(12).fill(0);
  const byYear = new Map();
  const byCountry = new Map();

  const allDatesISO = [];

  for (const city of rel) {
    const slug = city.slug || '';
    const parts = slug.split('-');
    const countrySlug = parts.length ? parts[parts.length - 1].toLowerCase() : '';
    const countryLabel = slugToCountryLabel(countrySlug);
    const dates = city.dates || [];

    // countries
    if (!byCountry.has(countrySlug)) byCountry.set(countrySlug, { key: countrySlug, label: countryLabel, count: 0 });
    byCountry.get(countrySlug).count += dates.length;

    // dates
    for (const iso of dates) {
      allDatesISO.push(iso);
      const y = iso.slice(0, 4);
      byYear.set(y, (byYear.get(y) || 0) + 1);

      const m = parseInt(iso.slice(5, 7), 10);
      if (m >= 1 && m <= 12) months[m - 1] += 1;
    }
  }

  // sort and compute first/last/longest gap
  let firstShow = null, lastShow = null, longestGapDays = null;
  const parsed = allDatesISO.map(isoToDate).filter(Boolean).sort((a,b)=>a-b);
  if (parsed.length) {
    firstShow = parsed[0];
    lastShow = parsed[parsed.length - 1];
    let maxGap = 0;
    for (let i = 1; i < parsed.length; i++) {
      const gap = Math.round((parsed[i] - parsed[i-1]) / 86400000); // days
      if (gap > maxGap) maxGap = gap;
    }
    longestGapDays = maxGap || 0;
  }

  // most active decade / year
  const byDecade = new Map();
  for (const [y, c] of byYear.entries()) {
    const d = Math.floor(parseInt(y, 10) / 10) * 10;
    byDecade.set(d, (byDecade.get(d) || 0) + c);
  }
  const decadeArr = [...byDecade.entries()].map(([decade, count]) => ({ decade, count }))
                                           .sort((a,b)=>b.count-a.count);
  const topDecade = decadeArr[0] || null;

  const yearArr = [...byYear.entries()].map(([year, count]) => ({ year, count }))
                                       .sort((a,b)=>b.count-a.count);
  const topYear = yearArr[0] || null;

  // busiest month
  const maxMonthCount = Math.max(0, ...months);
  const busiestMonthIndex = maxMonthCount > 0 ? months.findIndex(v => v === maxMonthCount) : null;

  // footprint numbers
  const totalShows = allDatesISO.length;
  const totalCities = rel.length;
  const totalCountries = byCountry.size;

  // formed year & span
  const formedYear = state.artist?.creation_year || null;
  const spanYears =
    firstShow && lastShow ? (lastShow.getFullYear() - (formedYear || firstShow.getFullYear()) + 1) :
    formedYear && lastShow ? (lastShow.getFullYear() - formedYear + 1) :
    null;

  // top countries
  const topCountries = [...byCountry.values()].sort((a,b)=> b.count - a.count).slice(0, 5);

  return {
    source: 'local',
    formed_year: formedYear,
    first_show: firstShow ? firstShow.toISOString().slice(0,10) : null,
    last_show:  lastShow  ? lastShow.toISOString().slice(0,10)  : null,
    active_span_years: spanYears,

    total_events: totalShows,
    total_cities: totalCities,
    total_countries: totalCountries,

    most_active_year: topYear ? String(topYear.year) : null,
    most_active_decade: topDecade ? String(topDecade.decade) : null,
    busiest_month_index: busiestMonthIndex, // 0..11 or null
    month_activity: months,                 // [12]
    top_countries: topCountries            // [{key,label,count}]
  };
}

function heatStripHTML(arr) {
  const counts = Array.isArray(arr) ? arr : [];
  const max = Math.max(1, ...counts);
  const names = monthNamesShort();

  // container is 100% width, 12 equal columns
  return `
    <div class="seasonality-bars">
      ${counts.map((v,i) => {
        const hPct = Math.max(6, Math.round((v / max) * 100)); // % of container height, min 6%
        const title = `${names[i]}: ${v}`;
        return `
          <div class="bar" title="${title}" style="height:${hPct}%;">
            <span class="m">${names[i][0]}</span>
          </div>
        `;
      }).join('')}
    </div>
  `;
}

function topCountriesBarsHTML(items) {
  if (!items || !items.length) return '<div class="muted">No country data.</div>';
  const max = Math.max(1, ...items.map(x=>x.count||0));
  return `
    <div class="bars">
      ${items.map(c=>{
        const w = Math.max(6, Math.round((c.count / max) * 100));
        const label = c.label || c.key || 'Unknown';
        return `
          <div class="bar-row" style="margin:8px 0;">
            <div style="display:flex;justify-content:space-between;font-size:13px;color:#cfd6dc;margin-bottom:4px;">
              <span>${label}</span><span>${c.count}</span>
            </div>
            <div style="height:10px;border-radius:999px;border:1px solid rgba(214,237,23,.5);background:rgba(255,255,255,.05);overflow:hidden;">
              <div style="width:${w}%;height:100%;background:linear-gradient(90deg,#d6ed17,#506b1a);"></div>
            </div>
          </div>`;
      }).join('')}
    </div>
  `;
}

function summarySentence(i) {
  const decade = i.most_active_decade ? `${i.most_active_decade}s` : 'unknown decade';
  const topC = (i.top_countries && i.top_countries[0]) ? i.top_countries[0].label : 'various countries';
  const formed = i.formed_year ? `Formed ${i.formed_year}. ` : '';
  const latest = i.last_show ? ` Latest show: ${i.last_show}.` : '';
  const total = i.total_events ?? null;
  const totals = total ? ` ${total} recorded shows.` : '';
  return `${formed}Most active in the ${decade}, strongest presence in ${topC}.${totals}${latest}`;
}

/** Small skeleton while computing. */
export function renderInsightsSkeleton() {
  const wrap = document.getElementById('insightsWrap');
  wrap.innerHTML = `
    <div class="card"><div class="card-title">Computing…</div>
      <div class="skeleton sk-line" style="height:14px;margin:6px 0;"></div>
      <div class="skeleton sk-line" style="height:14px;margin:6px 0;width:70%;"></div>
    </div>
    <div class="card"><div class="card-title">Most active decade</div>
      <div class="skeleton sk-line" style="height:28px;width:140px;margin-top:8px;"></div>
    </div>
    <div class="card"><div class="card-title">Top countries</div>
      <div class="skeleton sk-line" style="height:12px;margin:6px 0;"></div>
      <div class="skeleton sk-line" style="height:12px;margin:6px 0;width:80%;"></div>
      <div class="skeleton sk-line" style="height:12px;margin:6px 0;width:60%;"></div>
    </div>
    <div class="card"><div class="card-title">Seasonality</div>
      <div class="skeleton sk-bar" style="height:54px;margin-top:10px;"></div>
    </div>
  `;
}

/** Render the 4+1 insight cards. */
export function renderInsightsCards(i) {
  const wrap = document.getElementById('insightsWrap');

  const decadeBadge    = i?.most_active_decade ? fmtDecade(i.most_active_decade) : null;
  const countries      = i?.top_countries || [];
  const months         = i?.month_activity || [];
  const busiestLbl     = (i?.busiest_month_index != null) ? monthNamesShort()[i.busiest_month_index] : null;

  const formed         = i?.formed_year ?? '—';
  const first          = i?.first_show ?? '—';
  const last           = i?.last_show ?? '—';
  const span           = i?.active_span_years ?? '—';
  const totalShows     = i?.total_events ?? 0;
  const totalCities    = i?.total_cities ?? 0;
  const totalCountries = i?.total_countries ?? 0;
  const mostActiveYear = i?.most_active_year ?? '—';

  // Build the seasonality card as a standalone string
  const seasonalityCard = `
    <div class="card">
      <div class="card-title">Seasonality</div>
      ${decadeBadge
        ? `<div class="seasonality-head">Active decade: <strong>${decadeBadge}</strong></div>`
        : ''
      }
      ${Array.isArray(months) && months.length
        ? heatStripHTML(months)
        : '<div class="muted">No monthly pattern.</div>'}
    </div>
  `;

  // Now compose the whole grid once
  wrap.innerHTML = `
    <div class="card">
      <div class="card-title">Summary</div>
      ${summaryBullets(i)}
    </div>

    <div class="card">
      <div class="card-title">Career footprint</div>
      <div style="display:flex; flex-wrap:wrap; gap:8px; margin-top:8px;">
        <span class="chip">Formed ${formed}</span>
        <span class="chip">First show ${first}</span>
        <span class="chip">Last show ${last}</span>
        <span class="chip">Span ${span === '—' ? '—' : `${span} yrs`}</span>
        <span class="chip">Shows ${totalShows}</span>
        <span class="chip">Cities ${totalCities}</span>
        <span class="chip">Countries ${totalCountries}</span>
        <span class="chip">Most active year ${mostActiveYear}</span>
        ${busiestLbl ? `<span class="chip">Busiest month ${busiestLbl}</span>` : ''}
      </div>
    </div>

    <div class="card">
      <div class="card-title">Top countries</div>
      <div style="margin-top:6px;">
        ${topCountriesBarsHTML(countries)}
      </div>
    </div>

    ${seasonalityCard}
  `;
}
