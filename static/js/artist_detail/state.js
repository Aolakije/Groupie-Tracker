export const $ = id => document.getElementById(id);

export const state = {
  id: null,

  // data
  artist: null,            // /api/v1/artists/{id}
  relation: null,          // { mapping: [ { city, slug, dates[], lat?, lng? } ] }
  locations: null,         // /api/v1/locations/{id} { points: [...] }
  teaserIndex: null,       // /api/v1/featured-artists
  insights: null,

  // derived
  byYear: [],              // [{year:"YYYY", count:number}]
  topCities: [],           // [{city, count, dates[]}]
};

export const dom = {
  // hero
  heroImage: $('heroImage'),
  artistName: $('artistName'),
  artistTeaser: $('artistTeaser'),
  chipSince: $('chipSince'),
  chipMembers: $('chipMembers'),
  chipFirstAlbum: $('chipFirstAlbum'),

  // overview
  factSince: $('factSince'),
  factAlbum: $('factAlbum'),
  factMembers: $('factMembers'),
  highlightsList: $('highlightsList'),

  // touring
  yearBars: $('yearBars'),
  citiesList: $('citiesList'),
  btnAllConcerts: $('btnAllConcerts'),

  // discog
  genresRow: $('genresRow'),
  songsRow: $('songsRow'),
  teaserText: $('teaserText'),

  // members
  membersChips: $('membersChips'),
  btnAllMembers: $('btnAllMembers'),

  // insights
  btnComputeInsights: $('btnComputeInsights'),

  // ctas
  ctaDates: $('ctaDates'),
  ctaLocations: $('ctaLocations'),
  ctaInsights: $('ctaInsights'),

  // misc
  subnav: $('subnav'),
  modalRoot: $('modalRoot'),
  debug: $('debug'),
};
