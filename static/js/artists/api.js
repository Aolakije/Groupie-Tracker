import { state, $ } from './state.js';

export async function api(url) {
  const res = await fetch(url, { headers: { 'Accept': 'application/json' } });
  if (!res.ok) throw new Error(`${res.status} ${res.statusText}`);
  return res.json();
}

export function currentQueryParams() {
  const p = new URLSearchParams();
  p.set('page', String(state.page));
  p.set('size', String(state.size));

  if (state.filter_id != null) p.set('id', String(state.filter_id));
  else if (state.filter_query) p.set('query', state.filter_query);

  if (state.yearMin != null) p.set('year_min', state.yearMin);
  if (state.yearMax != null) p.set('year_max', state.yearMax);

  if (state.filter_members) p.set('members', state.filter_members);
  if (state.filter_concertYear) p.set('concert_year', state.filter_concertYear);
  if (state.filter_city) p.set('city', state.filter_city);
  if (state.filter_country) p.set('country', state.filter_country);
  if (state.filter_hasConcerts) p.set('has_concerts', '1');

  return p;
}

export async function fetchArtistsPage() {
  const p = currentQueryParams();
  return api(`/api/v1/artists?${p.toString()}`);
}

export async function fetchRelationFor(id) {
  if (state.relationsById[id]) return state.relationsById[id];
  const data = await api(`/api/v1/artists/${id}/relation`);
  state.relationsById[id] = data.mapping || [];
  return state.relationsById[id];
}

/* ========= Filter options prefetch ========= */
export async function prefetchFilters() {
  // Years
  try {
    const years = await api('/api/v1/dates/explore?group=year');
    state.yearsOptions = (years.buckets || []).map(b => b.key).sort((a, b) => b.localeCompare(a));
    const $cy = $('concertYear');
    state.yearsOptions.forEach(y => {
      const opt = document.createElement('option');
      opt.value = y; opt.textContent = y;
      $cy.appendChild(opt);
    });
  } catch (e) { console.warn('prefetch years failed', e); }

  // Countries
  try {
    const countries = await api('/api/v1/locations/explore?group=country');
    state.countryOptions = countries.buckets || [];
  } catch (e) { console.warn('prefetch countries failed', e); }

  // Cities
  try {
    const cities = await api('/api/v1/locations/explore?group=city');
    state.cityOptions = cities.buckets || [];
  } catch (e) { console.warn('prefetch cities failed', e); }
}
