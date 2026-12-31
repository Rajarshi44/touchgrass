// Runs before the page is drawn, so the chosen theme never flashes.
"use strict";
document.documentElement.dataset.theme = localStorage.getItem("theme") || (matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light");
