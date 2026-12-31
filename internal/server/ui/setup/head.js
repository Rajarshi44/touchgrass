"use strict";
// Light or dark: the choice made in touchgrass, else the computer's own.
{ let t = ""; try { t = localStorage.getItem("theme") || ""; } catch {} document.documentElement.classList.toggle("dark", t ? t === "dark" : matchMedia("(prefers-color-scheme: dark)").matches); }
