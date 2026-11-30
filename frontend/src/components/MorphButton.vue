<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { Check, Send, LoaderCircle } from "@lucide/vue";
import { tr } from "../lib/i18n";
const props = withDefaults(
  defineProps<{
    label: string;
    successLabel?: string;
    success?: boolean;
    busy?: boolean;
    disabled?: boolean;
    type?: "button" | "submit";
  }>(),
  { type: "submit" },
);
const successText = computed(() => props.successLabel || tr("Voto registrado"));
const busyText = computed(() => tr("Enviando…"));
const labelElement = ref<HTMLElement>();
let timer: ReturnType<typeof setTimeout> | undefined;
let current = props.label;
function morph(next: string) {
  const el = labelElement.value;
  if (!el || current === next) return;
  clearTimeout(timer);
  const prev = current;
  current = next;
  if (matchMedia("(prefers-reduced-motion: reduce)").matches) {
    el.textContent = next;
    return;
  }
  let a = 0;
  while (a < prev.length && a < next.length && prev[a] === next[a]) a++;
  let b = 0;
  while (
    b < prev.length - a &&
    b < next.length - a &&
    prev[prev.length - 1 - b] === next[next.length - 1 - b]
  )
    b++;
  const styles = getComputedStyle(document.documentElement);
  const ms = (name: string) => parseFloat(styles.getPropertyValue(name)) || 0;
  const duration = ms("--text-morph-dur");
  const stagger = ms("--text-morph-stagger");
  const resize = ms("--text-morph-resize-dur");
  const shrinking = next.length < prev.length;
  const lag = shrinking
    ? Math.min(
        ms("--text-morph-shrink-lag"),
        duration + stagger * Math.max(prev.length - a - b - 1, 0),
      )
    : 0;
  const swap = document.createElement("span");
  swap.className = "t-morph-swap";
  swap.style.setProperty("--text-morph-shrink-delay", `${lag}ms`);
  const old = document.createElement("span");
  old.className = "t-morph-old";
  const incoming = document.createElement("span");
  incoming.className = "t-morph-new";
  function fill(host: HTMLElement, text: string, reverse: boolean) {
    Array.from(text).forEach((c, i) => {
      const span = document.createElement("span");
      span.className = "t-morph-ch";
      span.style.setProperty("--i", String(reverse ? text.length - 1 - i : i));
      span.textContent = c;
      host.append(span);
    });
  }
  fill(old, prev.slice(a, prev.length - b), shrinking);
  fill(incoming, next.slice(a, next.length - b), false);
  swap.append(old, incoming);
  el.replaceChildren(next.slice(0, a), swap, next.slice(next.length - b));
  swap.style.width = `${old.getBoundingClientRect().width}px`;
  void swap.offsetWidth;
  swap.classList.add("is-morphing");
  swap.style.width = `${incoming.getBoundingClientRect().width}px`;
  timer = setTimeout(
    () => {
      el.textContent = next;
    },
    Math.max(
      duration +
        stagger * Math.max(Math.max(prev.length, next.length) - a - b - 1, 0),
      resize,
    ) +
      lag +
      40,
  );
}
onMounted(() => {
  if (labelElement.value)
    labelElement.value.textContent = props.success
      ? successText.value
      : props.label;
});
watch(
  () => [
    props.label,
    props.success,
    props.busy,
    successText.value,
    busyText.value,
  ],
  () =>
    morph(
      props.busy
        ? busyText.value
        : props.success
          ? successText.value
          : props.label,
    ),
);
onBeforeUnmount(() => clearTimeout(timer));
</script>
<template>
  <button
    :type="type"
    class="button primary morph-button"
    :class="{ 'is-success': success }"
    :disabled="disabled || busy || success"
    :aria-busy="busy"
    :aria-label="busy ? tr('Enviando') : success ? successText : label"
  >
    <span
      class="t-icon-swap"
      :data-state="success ? 'b' : 'a'"
      aria-hidden="true"
      ><span class="t-icon" data-icon="a"
        ><LoaderCircle v-if="busy" class="spinner" :size="18" /><Send
          v-else
          :size="18" /></span
      ><span class="t-icon" data-icon="b"><Check :size="20" /></span
    ></span>
    <span ref="labelElement" class="t-morph" aria-hidden="true"></span>
  </button>
</template>
