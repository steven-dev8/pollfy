try {
  const theme =
    localStorage.getItem("pollfy:theme") ||
    (matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light");
  document.documentElement.dataset.theme = theme;
  document.querySelector('link[rel="icon"]').href =
    theme === "dark" ? "/favicon-dark.svg?v=2" : "/favicon.svg?v=2";
} catch {}
