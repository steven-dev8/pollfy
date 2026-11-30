// Preserve the supplied transitions.dev 150 ms touch press even for short taps.
export function installTouchPress() {
  const active = new Map<
    HTMLElement,
    { started: number; timer?: ReturnType<typeof setTimeout> }
  >();
  function down(event: PointerEvent) {
    if (
      event.pointerType === "mouse" ||
      matchMedia("(prefers-reduced-motion: reduce)").matches
    )
      return;
    const element = (event.target as Element)?.closest<HTMLElement>(
      "button, a.button, summary",
    );
    if (!element || element.matches(":disabled")) return;
    clearTimeout(active.get(element)?.timer);
    active.set(element, { started: performance.now() });
    element.classList.add("is-pressed");
  }
  function up() {
    for (const [element, value] of active) {
      clearTimeout(value.timer);
      value.timer = setTimeout(
        () => {
          element.classList.remove("is-pressed");
          active.delete(element);
        },
        Math.max(0, 150 - (performance.now() - value.started)),
      );
    }
  }
  document.addEventListener("pointerdown", down, { passive: true });
  document.addEventListener("pointerup", up, true);
  document.addEventListener("pointercancel", up, true);
  return () => {
    document.removeEventListener("pointerdown", down);
    document.removeEventListener("pointerup", up, true);
    document.removeEventListener("pointercancel", up, true);
    for (const [element, value] of active) {
      clearTimeout(value.timer);
      element.classList.remove("is-pressed");
    }
  };
}
