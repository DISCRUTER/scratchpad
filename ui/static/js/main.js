(function () {
	var navLinks = document.querySelectorAll("nav a");
	for (var i = 0; i < navLinks.length; i++) {
		var link = navLinks[i];
		if (link.getAttribute("href") === window.location.pathname) {
			link.classList.add("live");
			link.setAttribute("aria-current", "page");
		}
	}

	var copyButtons = document.querySelectorAll("[data-copy-target]");
	for (var j = 0; j < copyButtons.length; j++) {
		copyButtons[j].addEventListener("click", function (event) {
			var btn = event.currentTarget;
			var targetId = btn.getAttribute("data-copy-target");
			var target = document.getElementById(targetId);
			var label = btn.querySelector("[data-copy-label]");
			if (!target) {
				return;
			}
			var text = target.textContent || "";

			function markCopied() {
				btn.classList.add("is-copied");
				if (label) {
					label.textContent = "Copied!";
				}
				window.setTimeout(function () {
					btn.classList.remove("is-copied");
					if (label) {
						label.textContent = "Copy note";
					}
				}, 2000);
			}

			function fallbackCopy() {
				var area = document.createElement("textarea");
				area.value = text;
				area.setAttribute("readonly", "");
				area.style.position = "absolute";
				area.style.left = "-9999px";
				document.body.appendChild(area);
				area.select();
				var ok = false;
				try {
					ok = document.execCommand("copy");
				} finally {
					document.body.removeChild(area);
				}
				if (ok) {
					markCopied();
				}
			}

			if (navigator.clipboard && navigator.clipboard.writeText) {
				navigator.clipboard.writeText(text).then(markCopied).catch(fallbackCopy);
			} else {
				fallbackCopy();
			}
		});
	}

	var textarea = document.getElementById("pad-content");
	var charCount = document.querySelector("[data-char-count]");
	if (textarea && textarea.tagName === "TEXTAREA") {
		var updateCount = function () {
			if (!charCount) {
				return;
			}
			var len = textarea.value.length;
			charCount.textContent = len === 1 ? "1 character" : len + " characters";
		};
		updateCount();
		textarea.addEventListener("input", updateCount);
		textarea.addEventListener("keydown", function (event) {
			if ((event.ctrlKey || event.metaKey) && event.key === "Enter" && textarea.form) {
				textarea.form.submit();
			}
		});
	}
})();
