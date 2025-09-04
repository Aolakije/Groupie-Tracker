const FALLBACK = [
    {
        id: 1,
        name: "Queen",
        image: "https://i.scdn.co/image/af2b8e57f6d7b5d43a616bd1e27ba552cd8bfd42",
        creationDate: 1970,
        firstAlbum: "1973-12-14",
        members: [],
        memberCount: 7,
        teaser: "British rock icons with stadium-sized anthems.",
        genres: ["rock","glam rock"],
        top_songs: ["Bohemian Rhapsody","We Will Rock You","Don't Stop Me Now"]
    },
    {
        id: 2,
        image: "https://i.scdn.co/image/ab6761610000e5eb63249f1bc63ff8d4205efbc8",
        name: "SOJA",
        creationDate: 1997,
        firstAlbum: "05-06-2002",
        members: [],
        memberCount: 8,
        teaser: "US reggae outfit blending roots with social themes.",
        genres: ["reggae", "roots reggae"],
        top_songs: ["You and Me", "I Don't Wanna Wait", "Not Done Yet"]
    },
    {
        id: 3,
        name: "Led Zeppelin",
        image: "https://i.scdn.co/image/b0248a44865493e6a03832aa89854ada16ff07a8",
        creationDate: 1968,
        firstAlbum: "1969-04-12",
        members: [],
        memberCount: 4,
        teaser: "Pioneers of hard rock and heavy blues.",
        genres: ["hard rock","blues rock"],
        top_songs: ["Stairway to Heaven","Kashmir","Immigrant Song"]
    },
    {
        id: 4,
        name: "Metallica",
        image: "https://i.scdn.co/image/ab6761610000e5eb69ca98dd3083f1082d740e44",
        creationDate: 1981,
        firstAlbum: "1987-08-22",
        members: [],
        memberCount: 4,
        teaser: "Thrash metal legends with enduring power.",
        genres: ["metal","thrash"],
        top_songs: ["Enter Sandman","Nothing Else Matters","One"]
    },
    {
        id: 5,
        name: "Coldplay",
        image: "https://i.scdn.co/image/ab6761610000e5eb1ba8fc5f5c73e7e9313cc6eb",
        creationDate: 1996,
        firstAlbum: "2000-07-22",
        members: [],
        memberCount: 4,
        teaser: "Melodic pop-rock with global reach.",
        genres: ["pop rock","alternative"],
        top_songs: ["Yellow","Fix You","Viva La Vida"]
    },

];

// --- Fetch + map ---
export async function fetchFeatured(limit = 12) {
    // LocalStorage cache (60s) for super-fast back navs
    const key = `featured:v1:${limit}`;
    const now = Date.now();
    try{
        const cached = JSON.parse(localStorage.getItem(key) || 'null');
        if (cached && now - cached.ts < 60_000)
        return cached.items;
    } catch (_) {}

    const controller = new AbortController();
    const t = setTimeout(() => controller.abort(), 8000);
    try {
        const res = await fetch(`/api/v1/featured-artists?limit=${limit}`, { signal: controller.signal });
        clearTimeout(t);
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        const { items } = await res.json();

        const mapped = (items || []).map(it => ({
            id: it.id,
            name: it.name,
            imageBig: it.image || '/static/img/Artist.jpg',
            imageSmall: it.image_small || it.image || '/static/img/Artist.jpg',
            creationDate: it.highlight?.creation_year ?? '',
            firstAlbum: it.highlight?.first_album ?? '', // ISO
            members: it.members ?? [],
            memberCount: it.highlight?.member_count ?? (Array.isArray(it.members) ? it.members.length : 0),
            teaser: it.highlight?.teaser ?? '',
            genres: Array.isArray(it.highlight?.genres) ? it.highlight.genres : [],
            top_songs: Array.isArray(it.highlight?.top_songs) ? it.highlight.top_songs : [],
        }));

        try {
            localStorage.setItem(key, JSON.stringify({ ts: now, items: mapped }));
        } catch (_){}
        return mapped;
    } catch (e) {
        console.warn('featured failed, using fallback:', e);
        return FALLBACK;
    }
}

// --- Preload first & next images for instant paint ---
export function preload(src) {
    return new Promise(resolve => {
        const img = new Image();
        img.onload = resolve;
        img.onerror = resolve;
        img.src = src;
    });
}

export async function warmImages(items) {
    if (items.length === 0) return;
    await preload(items[0].imageBig || items[0].image);                 // first
    // kick off next two (no await)
    if (items[1]) preload(items[1].imageBig || items[1].image);
    if (items[2]) preload(items[2].imageBig || items[2].image);
}