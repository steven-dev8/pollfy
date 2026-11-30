<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, nextTick } from "vue";
import { Globe, Check } from "@lucide/vue";
import { i18n, tr, type Locale } from "../lib/i18n";
const open = ref(false),
  root = ref<HTMLElement>(),
  trigger = ref<HTMLButtonElement>();
const locale = i18n.global.locale;
const languages = [
  { value: "pt-BR" as Locale, label: "Português" },
  { value: "en" as Locale, label: "English" },
];
async function toggle() {
  open.value = !open.value;
  if (open.value) {
    await nextTick();
    root.value
      ?.querySelector<HTMLButtonElement>('[aria-checked="true"]')
      ?.focus();
  }
}
function close(focus = false) {
  open.value = false;
  if (focus) trigger.value?.focus();
}
function choose(value: Locale) {
  locale.value = value;
  close(true);
}
function outside(e: PointerEvent) {
  if (!root.value?.contains(e.target as Node)) close();
}
function keys(e: KeyboardEvent) {
  if (e.key === "Escape") {
    e.preventDefault();
    close(true);
  } else if (["ArrowDown", "ArrowUp", "Home", "End"].includes(e.key)) {
    e.preventDefault();
    const buttons = Array.from(
      root.value?.querySelectorAll<HTMLButtonElement>(
        '[role="menuitemradio"]',
      ) || [],
    );
    let i = buttons.indexOf(document.activeElement as HTMLButtonElement);
    i =
      e.key === "Home"
        ? 0
        : e.key === "End"
          ? buttons.length - 1
          : (i + (e.key === "ArrowDown" ? 1 : -1) + buttons.length) %
            buttons.length;
    buttons[i]?.focus();
  }
}
onMounted(() => document.addEventListener("pointerdown", outside));
onBeforeUnmount(() => document.removeEventListener("pointerdown", outside));
</script>
<template>
  <div
    ref="root"
    class="language-menu"
    @keydown="keys"
    @focusout="
      (e) => {
        if (!root?.contains(e.relatedTarget as Node)) close();
      }
    "
  >
    <button
      ref="trigger"
      type="button"
      class="icon-button theme-button"
      aria-haspopup="menu"
      :aria-expanded="open"
      :aria-label="
        tr('Idioma: {language}', {
          language: locale === 'pt-BR' ? 'Português' : 'English',
        })
      "
      @click="toggle"
    >
      <Globe :size="19" />
    </button>
    <Transition name="dropdown"
      ><div
        v-if="open"
        class="dropdown-panel"
        role="menu"
        :aria-label="tr('Idioma')"
      >
        <button
          v-for="language in languages"
          :key="language.value"
          type="button"
          role="menuitemradio"
          :aria-checked="locale === language.value"
          tabindex="-1"
          @click="choose(language.value)"
        >
          {{ language.label
          }}<Check v-if="locale === language.value" :size="16" />
        </button></div
    ></Transition>
  </div>
</template>
