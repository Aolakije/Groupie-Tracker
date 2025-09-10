import { state } from './state.js';

export async function api(url) {
  const res = await fetch(url, { headers: { 'Accept': 'application/json' } });
  if (!res.ok) throw new Error(`${res.status} ${res.statusText}`);
  return res.json();
}

export async function fetchArtist() {
  state.artist = await api(`/api/v1/artists/${state.id}`);
  return state.artist;
}

export async function fetchRelation() {
  const data = await api(`/api/v1/artists/${state.id}/relation`);
  state.relation = data?.mapping || [];
  return state.relation;
}

export async function fetchTeaserFor() {
  if (!state.teaserIndex) {
    const data = await api('/api/v1/featured-artists?limit=200');
    state.teaserIndex = data?.items || [];
  }
  return state.teaserIndex.find(x => x.id === state.id);
}

export async function computeInsights() {
  try {
    state.insights = await api(`/api/v1/artists/${state.id}/insights`);
  } catch (e) {
    state.insights = { error: e.message };
  }
  return state.insights;
}
