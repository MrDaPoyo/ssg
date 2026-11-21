(() => {
	const scene = document.querySelector('.window');
	const video = scene.querySelector('.train-video');
	const toggle = scene.querySelector('.train-toggle');
	const reducedMotion = matchMedia('(prefers-reduced-motion: reduce)');
	let userPaused = false;

	function syncMotion() {
		if (reducedMotion.matches) {
			video.pause();
			video.hidden = true;
			toggle.hidden = true;
			return;
		}
		if (userPaused) return;

		if (!video.hasAttribute('src')) video.src = video.dataset.src;
		video.play().catch(() => {
			// If autoplay is blocked, leave the still image in place.
			if (!reducedMotion.matches) {
				scene.classList.add('is-paused');
				toggle.textContent = 'Play scenery';
				toggle.hidden = false;
			}
		});
	}

	video.addEventListener('playing', () => {
		if (reducedMotion.matches) return;
		video.hidden = false;
		toggle.hidden = false;
		toggle.textContent = 'Pause scenery';
		scene.classList.remove('is-paused');
	});

	toggle.addEventListener('click', () => {
		userPaused = !video.paused;
		if (userPaused) {
			video.pause();
			scene.classList.add('is-paused');
			toggle.textContent = 'Play scenery';
		} else {
			syncMotion();
		}
	});

	reducedMotion.addEventListener('change', () => {
		if (userPaused && !reducedMotion.matches) toggle.hidden = false;
		syncMotion();
	});
	syncMotion();
})();
