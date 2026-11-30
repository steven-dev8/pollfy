import { onMounted, onBeforeUnmount } from "vue";

export function useLandingReveal() {
  let cleanup = () => {};
  onMounted(() => {
    const elements = [
      ...document.querySelectorAll<HTMLElement>(".landing-shell [data-reveal]"),
    ];
    const preference = matchMedia("(prefers-reduced-motion: reduce)");
    if (preference.matches || !("IntersectionObserver" in window)) return;
    const reveal = (el: HTMLElement, animate = true) => {
      if (!el.classList.contains("reveal-pending")) return;
      el.classList.remove("reveal-pending");
      if (animate) el.classList.add("reveal-entering");
      observer.unobserve(el);
    };
    const observer = new IntersectionObserver(
      (entries) => {
        for (const entry of entries)
          if (entry.isIntersecting) reveal(entry.target as HTMLElement);
      },
      { threshold: 0.08 },
    );
    for (const el of elements) {
      el.classList.add("reveal-pending");
      observer.observe(el);
    }
    const showAll = () => {
      if (!preference.matches) return;
      elements.forEach((el) => {
        reveal(el, false);
        el.classList.remove("reveal-entering");
      });
      observer.disconnect();
    };
    const focus = (event: FocusEvent) => {
      const target = event.target;
      if (!(target instanceof Element)) return;
      elements
        .filter((el) => el.contains(target))
        .forEach((el) => reveal(el, false));
    };
    document.addEventListener("focusin", focus);
    preference.addEventListener("change", showAll);
    cleanup = () => {
      observer.disconnect();
      document.removeEventListener("focusin", focus);
      preference.removeEventListener("change", showAll);
    };
  });
  onBeforeUnmount(() => cleanup());
}
