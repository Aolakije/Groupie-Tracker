import { state, $, dom } from './state.js';

/* ========= API ========= */
export async function api(url) {
  const res = await fetch(url, { headers: { 'Accept': 'application/json' } });
  if (!res.ok) throw new Error(`${res.status} ${res.statusText}`);
  return res.json();
}

export function currentQueryParams() {
  const params = new URLSearchParams();
  params.set('page', state.page);
  params.set('size', state.size);

  if (state.filter_id != null) params.set('id', String(state.filter_id));
  else if (state.filter_query) params.set('query', state.filter_query);

  if (state.yearMin != null) params.set('year_min', state.yearMin);
  if (state.yearMax != null) params.set('year_max', state.yearMax);

  if (state.filter_members) params.set('members', state.filter_members);
  if (state.filter_concertYear) params.set('concert_year', state.filter_concertYear);
  if (state.filter_city) params.set('city', state.filter_city);
  if (state.filter_country) params.set('country', state.filter_country);
  if (state.filter_hasConcerts) params.set('has_concerts', '1');

  return params;
}

export async function fetchArtistsPageWithFilters() {
  const params = currentQueryParams();
  return api(`/api/v1/artists?${params.toString()}`);
}

export async function fetchRelationFor(id) {
  if (state.relationsById[id]) return state.relationsById[id];
  const data = await api(`/api/v1/artists/${id}/relation`);
  state.relationsById[id] = data.mapping || [];
  return state.relationsById[id];
}

export async function fetchArtistDetails(id) {
  if (state.detailsById[id]) return state.detailsById[id];
  const data = await api(`/api/v1/artists/${id}`);
  state.detailsById[id] = data || {};
  return state.detailsById[id];
}

/* ========= Filter options prefetch ========= */
export async function prefetchFilters() {
  try {
    const years = await api('/api/v1/dates/explore?group=year');
    state.yearsOptions = (years.buckets || []).map(b => b.key).sort((a,b) => b.localeCompare(a));
    const $cy = $('concertYear');
    state.yearsOptions.forEach(y => {
      const opt = document.createElement('option');
      opt.value = y; opt.textContent = y;
      $cy.appendChild(opt);
    });
  } catch (e) { console.warn('prefetch years:', e); }

  try {
    const countries = await api('/api/v1/locations/explore?group=country');
    state.countryOptions = countries.buckets || [];
  } catch (e) { console.warn('prefetch countries:', e); }

  try {
    const cities = await api('/api/v1/locations/explore?group=city');
    state.cityOptions = cities.buckets || [];
  } catch (e) { console.warn('prefetch cities:', e); }
}
