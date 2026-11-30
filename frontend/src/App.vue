<script setup lang="ts">
import LanguageMenu from "./components/LanguageMenu.vue";
import { tr } from "./lib/i18n";
import {
  computed,
  watchEffect,
  ref,
  watch,
  nextTick,
  onMounted,
  onBeforeUnmount,
} from "vue";
import { installTouchPress } from "./lib/touchPress";
import { useRoute } from "vue-router";
import { Sun, Moon, Plus, ArrowDown } from "@lucide/vue";
const route = useRoute();
const isLanding = computed(() => !!route.meta.landing);
watchEffect(() => {
  document.documentElement.dataset.page = isLanding.value ? "landing" : "app";
});
let removeTouchPress: (() => void) | undefined;
onMounted(() => {
  removeTouchPress = installTouchPress();
});
onBeforeUnmount(() => removeTouchPress?.());
const theme = ref(
  document.documentElement.dataset.theme === "dark" ? "dark" : "light",
);
const brandIcon = computed(() =>
  theme.value === "dark" ? "/favicon-dark.svg?v=2" : "/favicon.svg?v=2",
);
watchEffect(() => {
  document
    .querySelector('link[rel="icon"]')
    ?.setAttribute("href", brandIcon.value);
});
function toggleTheme() {
  theme.value = theme.value === "light" ? "dark" : "light";
  document.documentElement.dataset.theme = theme.value;
  document
    .querySelector('meta[name="theme-color"]')
    ?.setAttribute("content", theme.value === "dark" ? "#000000" : "#ffffff");
  try {
    localStorage.setItem("pollfy:theme", theme.value);
  } catch {}
}
watch(
  () => route.path,
  async () => {
    await nextTick();
    document.querySelector<HTMLElement>("h1")?.focus();
  },
);
</script>

<template>
  <a class="skip-link" href="#main">{{ tr("Pular para o conteúdo") }}</a>
  <header class="site-header" :class="{ 'landing-header': isLanding }">
    <div class="header-inner">
      <RouterLink
        to="/"
        class="brand"
        :aria-label="tr('Pollfy, página inicial')"
        ><img :src="brandIcon" alt="" width="34" height="34" /><span
          >pollfy<span class="brand-dot">.</span></span
        ></RouterLink
      >
      <nav class="header-actions" :aria-label="tr('Navegação principal')">
        <a v-if="isLanding" href="#about" class="landing-about-link"
          >{{ tr("Sobre e projetos") }}<ArrowDown :size="16" aria-hidden="true"
        /></a>
        <button
          class="icon-button theme-button"
          type="button"
          :aria-label="
            theme === 'light'
              ? tr('Ativar modo noturno')
              : tr('Ativar modo claro')
          "
          :title="theme === 'light' ? tr('Modo noturno') : tr('Modo claro')"
          @click="toggleTheme"
        >
          <Sun v-if="theme === 'dark'" :size="19" /><Moon v-else :size="19" />
        </button>
        <LanguageMenu />
        <RouterLink
          v-if="!isLanding && route.path !== '/create'"
          to="/create"
          class="button secondary small"
          ><Plus :size="16" /><span>{{ tr("Nova enquete") }}</span></RouterLink
        >
      </nav>
    </div>
  </header>
  <main id="main" :class="isLanding ? 'landing-shell' : 'main-shell'">
    <RouterView :key="route.path" />
  </main>
  <footer v-if="!isLanding" class="site-footer">
    <span>pollfy.</span
    ><span>{{ tr("Pequenas decisões, feitas em grupo.") }}</span>
  </footer>
</template>
