class GroupieTracker {
  constructor() {
    // DOM
    this.yearSelect   = document.getElementById("year");
    this.artistSelect = document.getElementById("artists");
    this.results      = document.getElementById("results-container");

    // Caches
    this.artistListCache = new Map();     // key: 'ALL' | 'YYYY' -> [{id,name}]
    this.relationCache   = new Map();     // key: artistId -> relation.mapping
    this.artistNameCache = new Map();     // key: artistId -> name

    this.isLoadingArtists = false;

    this.init();
  }

  /* ---------------- utils ---------------- */
  async fetchJSON(url) {
    const res = await fetch(url, { headers: { "Accept": "application/json" } });
    if (!res.ok) throw new Error(`${res.status} ${res.statusText}`);
    return res.json();
  }
  parseQuery() {
    const q = new URLSearchParams(location.search);
    const year   = q.get('year');
    const artist = q.get('artist');
    return {
      year:   year   && /^\d{4}$/.test(year) ? year : '',
      artist: artist && /^\d+$/.test(artist) ? artist : ''
    };
  }
  updateQuery(params) {
    const q = new URLSearchParams(location.search);
    ('year' in params)   ? (params.year ? q.set('year', params.year) : q.delete('year')) : 0;
    ('artist' in params) ? (params.artist ? q.set('artist', params.artist) : q.delete('artist')) : 0;
    history.replaceState(null, '', `${location.pathname}?${q.toString()}`);
  }
  showMessage(message, type='loading') {
    const cls = type === 'error' ? 'error' : (type==='success' ? 'no-results' : 'loading');
    const icon = type==='loading' ? '<div class="spinner"></div>' : (type==='error' ? '❌' : 'ℹ️');
    this.results.innerHTML = `<div class="${cls}">${icon} ${message}</div>`;
  }
  parseISO(iso) {
    const d = new Date(iso);
    return isNaN(d) ? null : d;
  }

  /* -------------- boot ------------------- */
  async init() {
    this.setupYearDropdown();
    this.wireEvents();

    const { year, artist } = this.parseQuery();

    if (year)  this.yearSelect.value = year;

    // Load artist list for year (or ALL)
    await this.loadArtistsForYear(year || null);

    if (artist) {
      // preselect artist if still in list
      if ([...this.artistSelect.options].some(o => o.value === artist)) {
        this.artistSelect.value = artist;
      }
    }

    // Initial render based on query
    if (year && artist) {
      this.loadArtistYear(artist, year);
    } else if (year) {
      this.loadYearOnly(year);
    } else if (artist) {
      this.loadArtistOnly(artist);
    } else {
      this.showMessage('Pick a year or an artist to view concerts.', 'success');
    }
  }

  setupYearDropdown() {
    const startYear = 1980;
    const endYear = new Date().getFullYear() + 1;
    this.yearSelect.innerHTML = '<option value="" selected>--Select Year--</option>';
    for (let y = endYear; y >= startYear; y--) {
      const opt = document.createElement('option');
      opt.value = String(y);
      opt.textContent = String(y);
      this.yearSelect.appendChild(opt);
    }
  }

  wireEvents() {
    // Year changed
    this.yearSelect.addEventListener('change', async () => {
      const year = this.yearSelect.value || '';
      const artist = this.artistSelect.value || '';

      // Update URL; keep artist if set
      this.updateQuery({ year, artist: artist || null });

      // Refresh artist list bound to the year
      await this.loadArtistsForYear(year || null);

      // Render
      if (year && artist) {
        this.loadArtistYear(artist, year);
      } else if (year) {
        this.loadYearOnly(year);
      } else if (artist) {
        // year cleared but artist selected
        this.loadArtistOnly(artist);
      } else {
        this.showMessage('Pick a year or an artist to view concerts.', 'success');
      }
    });

    // Artist changed
    this.artistSelect.addEventListener('change', () => {
      const year = this.yearSelect.value || '';
      const artist = this.artistSelect.value || '';

      this.updateQuery({ year: year || null, artist: artist || null });

      if (artist && year) this.loadArtistYear(artist, year);
      else if (artist)    this.loadArtistOnly(artist);
      else if (year)      this.loadYearOnly(year);
      else                this.showMessage('Pick a year or an artist to view concerts.', 'success');
    });
  }

  /* -------- artist list (year-aware) ----- */
  async loadArtistsForYear(yearOrNull) {
    if (this.isLoadingArtists) return;
    this.isLoadingArtists = true;
    try {
      const key = yearOrNull || 'ALL';
      if (!this.artistListCache.has(key)) {
        let url = '/api/v1/artists?page=1&size=400';
        if (yearOrNull) url += `&concert_year=${encodeURIComponent(yearOrNull)}&has_concerts=1`;
        const data = await this.fetchJSON(url);
        const items = Array.isArray(data?.items) ? data.items : [];
        const list = items.map(x => ({ id: x.id, name: x.name }))
                          .sort((a,b)=> a.name.localeCompare(b.name));
        this.artistListCache.set(key, list);
      }
      this.populateArtistSelect(this.artistListCache.get(key));
    } catch (e) {
      console.error(e);
      this.populateArtistSelect([]);
      this.showMessage(`Failed to load artists: ${e.message}`, 'error');
    } finally {
      this.isLoadingArtists = false;
    }
  }

  populateArtistSelect(list) {
    const keep = this.artistSelect.value || '';
    this.artistSelect.innerHTML = '<option value="" selected>--Select Artist--</option>';
    for (const a of list) {
      const opt = document.createElement('option');
      opt.value = String(a.id);
      opt.textContent = a.name;
      this.artistSelect.appendChild(opt);
    }
    if (keep && [...this.artistSelect.options].some(o=>o.value===keep)) {
      this.artistSelect.value = keep;
    }
  }

  /* ------------- data helpers ----------- */
  async getArtistName(id) {
    if (this.artistNameCache.has(id)) return this.artistNameCache.get(id);
    const data = await this.fetchJSON(`/api/v1/artists/${id}`);
    const name = data?.name || `Artist #${id}`;
    this.artistNameCache.set(id, name);
    return name;
  }
  async getRelationMapping(id) {
    if (this.relationCache.has(id)) return this.relationCache.get(id);
    const rel = await this.fetchJSON(`/api/v1/artists/${id}/relation`);
    const mapping = Array.isArray(rel?.mapping) ? rel.mapping : [];
    this.relationCache.set(id, mapping);
    return mapping;
  }

  /* --------------- flows ---------------- */
  // year only
  async loadYearOnly(year) {
    try {
      this.showMessage(`Loading concerts for ${year}…`, 'loading');

      // get artists for that year from cache (ensured by loadArtistsForYear)
      const list = this.artistListCache.get(year) || [];
      if (!list.length) {
        this.showMessage(`No artists recorded concerts in ${year}.`, 'success');
        return;
      }

      // fetch relations in parallel and accumulate concerts in the year
      const concerts = [];
      await Promise.all(list.map(async (a) => {
        const mapping = await this.getRelationMapping(a.id);
        for (const city of mapping) {
          const label = city.city || city.slug;
          const dates = Array.isArray(city.dates) ? city.dates : [];
          for (const iso of dates) {
            if (typeof iso === 'string' && iso.slice(0,4) === String(year)) {
              const d = this.parseISO(iso);
              if (d) concerts.push({ artist: a.name, location: label, dateObj: d });
            }
          }
        }
      }));

      concerts.sort((a,b)=> a.dateObj - b.dateObj);

      // Stats: distinct artists count
      const artistsInResult = new Set(concerts.map(c=>c.artist)).size;
      this.renderGrid(
        `🎤 Concerts in ${year}`,
        `Found ${artistsInResult} artists • ${concerts.length} concert${concerts.length===1?'':'s'} in ${year}`,
        concerts
      );
    } catch (e) {
      console.error(e);
      this.showMessage(`Error loading concerts for ${year}: ${e.message}`, 'error');
    }
  }

  // artist + year
  async loadArtistYear(artistId, year) {
    try {
      const artistName = await this.getArtistName(artistId);
      this.showMessage(`Loading ${artistName} in ${year}…`, 'loading');

      const mapping = await this.getRelationMapping(artistId);
      const concerts = [];
      for (const city of mapping) {
        const label = city.city || city.slug;
        const dates = Array.isArray(city.dates) ? city.dates : [];
        for (const iso of dates) {
          if (typeof iso === 'string' && iso.slice(0,4) === String(year)) {
            const d = this.parseISO(iso);
            if (d) concerts.push({ artist: artistName, location: label, dateObj: d });
          }
        }
      }
      concerts.sort((a,b)=> a.dateObj - b.dateObj);

      this.renderGrid(
        `🎤 ${artistName} — ${year} Concert Dates`,
        `Found ${concerts.length} concert${concerts.length===1?'':'s'} in ${year}`,
        concerts
      );
    } catch (e) {
      console.error(e);
      this.showMessage(`Error loading artist-year concerts: ${e.message}`, 'error');
    }
  }

  // artist only
  async loadArtistOnly(artistId) {
    try {
      const artistName = await this.getArtistName(artistId);
      this.showMessage(`Loading concerts for ${artistName}…`, 'loading');

      const mapping = await this.getRelationMapping(artistId);
      const concerts = [];
      for (const city of mapping) {
        const label = city.city || city.slug;
        const dates = Array.isArray(city.dates) ? city.dates : [];
        for (const iso of dates) {
          const d = this.parseISO(iso);
          if (d) concerts.push({ artist: artistName, location: label, dateObj: d });
        }
      }
      concerts.sort((a,b)=> a.dateObj - b.dateObj);

      this.renderGrid(
        `🎤 ${artistName} — All Concert Dates`,
        `Found ${concerts.length} concert${concerts.length===1?'':'s'} (all years)`,
        concerts
      );
    } catch (e) {
      console.error(e);
      this.showMessage(`Error loading artist concerts: ${e.message}`, 'error');
    }
  }

  /* --------------- render --------------- */
  renderGrid(title, statsText, concerts) {
    const header = `<h2 class="concerts-header">${title}</h2>`;
    const stats  = `<div class="stats">${statsText}</div>`;
    const cards  = concerts.map(c=>{
      const formatted = c.dateObj.toLocaleDateString("en-US", {
        weekday:"long", year:"numeric", month:"long", day:"numeric"
      });
      return `
        <div class="concert-card">
          <div class="concert-info concert-artist"><strong>🎵 Artist:</strong> ${c.artist}</div>
          <div class="concert-info concert-location"><strong>📍 Location:</strong> ${c.location}</div>
          <div class="concert-info concert-date"><strong>📅 Date:</strong> ${formatted}</div>
        </div>
      `;
    }).join('');

    this.results.innerHTML = `${header}${stats}<div class="concerts-grid">${cards}</div>`;
  }
}

/* boot */
document.addEventListener('DOMContentLoaded', () => new GroupieTracker());
