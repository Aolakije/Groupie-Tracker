export const $ = (id) => document.getElementById(id);

// single mutable state object
export const state = {
  // data
  allArtists: [],
  artistById: {},
  relationsById: {},
  detailsById: {},

  // paging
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
  filtersVisible: false,
};

// DOM refs
export const dom = {
  $loading: $('loading'),
  $error: $('error'),
  $grid: $('artistsGrid'),
  $results: $('resultsCount'),
  $pager: $('pager'),
  $modalRoot: $('modalRoot'),
  $filtersContainer: $('filtersContainer'),
  $filtersGrid: $('filtersGrid'),
  $toggleFilters: $('toggleFilters'),
};

// show/hide filters toggle
// apply initial collapsed class + button label
if (dom.$filtersContainer) {
  dom.$filtersContainer.classList.toggle('is-collapsed', !state.filtersVisible);
}
if (dom.$toggleFilters) {
  dom.$toggleFilters.textContent = state.filtersVisible ? 'Hide filters' : 'Show filters';
}

// existing click handler (kept as-is)
if (dom.$toggleFilters) {
  dom.$toggleFilters.addEventListener('click', () => {
    state.filtersVisible = !state.filtersVisible;
    dom.$filtersContainer.classList.toggle('is-collapsed', !state.filtersVisible);
    dom.$toggleFilters.textContent = state.filtersVisible ? 'Hide filters' : 'Show filters';
  });
}

