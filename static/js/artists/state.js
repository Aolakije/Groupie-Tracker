export const $ = (id) => document.getElementById(id);

export const state = {
  allArtists: [],
  artistById: {},
  relationsById: {},

  page: 1,
  size: 24,
  total: 0,
  isLoadingPage: false,

  // filters
  yearMin: null,
  yearMax: null,
  filter_id: null,
  filter_query: "",
  filter_members: "",
  filter_concertYear: "",
  filter_city: "",
  filter_country: "",
  filter_hasConcerts: false,

  // lookup caches
  cityOptions: [],
  countryOptions: [],
  yearsOptions: [],

  // UI
  filtersVisible: false,   // start collapsed
};

// DOM refs
export const dom = {
  $loading: $('loading'),
  $error: $('error'),
  $results: $('resultsCount'),
  $grid: $('artistsTiles'),
  $pager: $('pager'), // still exported (we'll stop using it, but harmless)
  $filtersContainer: document.getElementById('filtersContainer'),
  $toggleFilters: document.getElementById('toggleFilters'),
};

// show/hide filters toggle on load
if (dom.$filtersContainer) {
  dom.$filtersContainer.classList.toggle('is-collapsed', !state.filtersVisible);
}
if (dom.$toggleFilters) {
  dom.$toggleFilters.textContent = state.filtersVisible ? 'Hide filters' : 'Show filters';
}

// toggle click
if (dom.$toggleFilters) {
  dom.$toggleFilters.addEventListener('click', () => {
    state.filtersVisible = !state.filtersVisible;
    dom.$filtersContainer.classList.toggle('is-collapsed', !state.filtersVisible);
    dom.$toggleFilters.textContent = state.filtersVisible ? 'Hide filters' : 'Show filters';
  });
}
