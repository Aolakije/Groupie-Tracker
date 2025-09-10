export const $ = (id) => document.getElementById(id);

export const state = {
  allArtists: [],
  artistById: {},
  relationsById: {},

  page: 1,
  size: 24,
  total: 0,
  isLoadingPage: false,
};

export const dom = {
  $loading: $('loading'),
  $error: $('error'),
  $results: $('resultsCount'),
  $grid: $('artistsTiles'),
  $pager: $('pager'),
};
