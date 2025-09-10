import { state } from './state.js';

export async function api(url) {
  const res = await fetch(url, { headers: { 'Accept': 'application/json' } });
  if (!res.ok) throw new Error(`${res.status} ${res.statusText}`);
  return res.json();
}

export async function fetchArtistsPage() {
  const p = new URLSearchParams({ page: String(state.page), size: String(state.size) });
  return api(`/api/v1/artists?${p.toString()}`);
}

export async function fetchRelationFor(id) {
  if (state.relationsById[id]) return state.relationsById[id];
  const data = await api(`/api/v1/artists/${id}/relation`);
  state.relationsById[id] = data.mapping || [];
  return state.relationsById[id];
}
