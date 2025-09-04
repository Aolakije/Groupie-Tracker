import { $loading, $error, $container, $grid } from './elements.js';
import { fetchFeatured, warmImages } from './data.js';
import { createRadios, createSlides, createDots, createPreviews } from './dom.js';
import { initCarousel } from './carousel.js';

window.addEventListener('DOMContentLoaded', async () => {
    $loading().style.display = 'block';
    $error().style.display = 'none';
    $container().style.display = 'none';

    let artists = await fetchFeatured(12);
    artists = artists.map(a => ({
        ...a,
        imageBig: a.imageBig || a.image,
        imageSmall: a.imageSmall || a.image,
    }));

    await warmImages(artists);

    // Build DOM
    createRadios(artists.length);
    createSlides(artists);
    // pass goTo handler later
    const API = initCarousel(artists);           // { goTo, updatePreviewClasses, ... }
    createDots(artists.length, API.goTo);
    createPreviews(artists, API.goTo);
    // ensure preview tiles have the proper classes before we reveal the UI
    API.updatePreviewClasses();
    API.updateProgress();
    console.log('preview slides:', document.querySelectorAll('#previewCard .preview-slide').length);

    // Show
    $loading().style.display = 'none';
    $container().classList.add('is-ready');
    $container().style.display = 'block';
    if ($grid()) $grid().style.display = 'grid';

    // Safety timeout
    setTimeout(() => {
        if (!artists.length) {
            $error().textContent = 'Unable to load artists. Using demo data.';
            $error().style.display = 'block';
        }
    }, 4000);
});
