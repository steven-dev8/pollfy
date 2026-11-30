<script setup lang="ts">
import { tr } from "../lib/i18n";
import { nextTick, onBeforeUnmount, onMounted, ref } from "vue";
import {
  ChevronDown,
  ChevronLeft,
  Share2,
  Link,
  KeyRound,
  RefreshCw,
  CircleStop,
} from "@lucide/vue";
defineProps<{ closed: boolean; busy: boolean }>();
const emit = defineEmits<{
  action: [value: "refresh" | "public" | "private" | "close"];
}>();
const root = ref<HTMLElement>(),
  trigger = ref<HTMLButtonElement>(),
  menu = ref<HTMLElement>(),
  sub = ref<HTMLElement>(),
  subTrigger = ref<HTMLButtonElement>();
const open = ref(false),
  nested = ref(false);
let hoverTimer: ReturnType<typeof setTimeout> | undefined;
function close(focus = false) {
  open.value = false;
  nested.value = false;
  clearTimeout(hoverTimer);
  if (focus) trigger.value?.focus();
}
async function toggle() {
  if (open.value) close();
  else {
    open.value = true;
    await nextTick();
    menu.value?.querySelector<HTMLButtonElement>("button")?.focus();
  }
}
function action(value: "refresh" | "public" | "private" | "close") {
  close(true);
  emit("action", value);
}
function outside(event: MouseEvent) {
  if (!root.value?.contains(event.target as Node)) close();
}
async function keyboard(event: KeyboardEvent) {
  if (event.key === "Escape") {
    event.preventDefault();
    if (nested.value) {
      nested.value = false;
      subTrigger.value?.focus();
    } else close(true);
    return;
  }
  if (event.key === "ArrowRight" && event.target === subTrigger.value) {
    event.preventDefault();
    nested.value = true;
    await nextTick();
    sub.value?.querySelector<HTMLButtonElement>("button")?.focus();
    return;
  }
  if (event.key === "ArrowLeft" && sub.value?.contains(event.target as Node)) {
    event.preventDefault();
    nested.value = false;
    subTrigger.value?.focus();
    return;
  }
  if (!["ArrowDown", "ArrowUp", "Home", "End"].includes(event.key)) return;
  event.preventDefault();
  const container = sub.value?.contains(event.target as Node)
    ? sub.value
    : menu.value;
  const items = Array.from(
    container?.querySelectorAll<HTMLButtonElement>(
      '[role="menuitem"]:not(:disabled)',
    ) || [],
  ).filter((el) => el.closest('[role="menu"]') === container);
  const current = items.indexOf(document.activeElement as HTMLButtonElement);
  const index =
    event.key === "Home"
      ? 0
      : event.key === "End"
        ? items.length - 1
        : (current + (event.key === "ArrowDown" ? 1 : -1) + items.length) %
          items.length;
  items[index]?.focus();
}
function hover(enter: boolean, event: PointerEvent) {
  if (event.pointerType !== "mouse") return;
  clearTimeout(hoverTimer);
  if (enter) nested.value = true;
  else
    hoverTimer = setTimeout(() => {
      nested.value = false;
    }, 300);
}
onMounted(() => document.addEventListener("click", outside));
onBeforeUnmount(() => {
  document.removeEventListener("click", outside);
  clearTimeout(hoverTimer);
});
</script>
<template>
  <div
    ref="root"
    class="admin-menu"
    @keydown="keyboard"
    @focusout="
      (event) => {
        if (!root?.contains(event.relatedTarget as Node)) close();
      }
    "
  >
    <button
      ref="trigger"
      class="button secondary small"
      type="button"
      aria-haspopup="menu"
      :aria-expanded="open"
      :disabled="busy"
      @click="toggle"
    >
      {{ tr("Opções") }}<ChevronDown :size="16" />
    </button>
    <Transition name="dropdown"
      ><div
        v-if="open"
        ref="menu"
        class="dropdown-panel"
        role="menu"
        :aria-label="tr('Ações da enquete')"
      >
        <button role="menuitem" tabindex="-1" @click="action('refresh')">
          <RefreshCw :size="17" />{{ tr("Atualizar resultados") }}
        </button>
        <div
          class="submenu-wrap"
          @pointerenter="hover(true, $event)"
          @pointerleave="hover(false, $event)"
        >
          <button
            ref="subTrigger"
            role="menuitem"
            tabindex="-1"
            aria-haspopup="menu"
            :aria-expanded="nested"
            @click="nested = !nested"
          >
            <Share2 :size="17" />{{ tr("Compartilhar")
            }}<ChevronLeft class="submenu-chevron" :size="15" />
          </button>
          <Transition name="dropdown"
            ><div
              v-if="nested"
              ref="sub"
              class="dropdown-panel submenu"
              role="menu"
              :aria-label="tr('Compartilhar enquete')"
            >
              <button role="menuitem" tabindex="-1" @click="action('public')">
                <Link :size="17" />{{ tr("Link de votação") }}</button
              ><button role="menuitem" tabindex="-1" @click="action('private')">
                <KeyRound :size="17" />{{ tr("Link de administração") }}
              </button>
            </div></Transition
          >
        </div>
        <div class="menu-separator"></div>
        <button
          role="menuitem"
          tabindex="-1"
          class="danger-text"
          :disabled="closed"
          @click="action('close')"
        >
          <CircleStop :size="17" />{{ tr("Encerrar votação") }}
        </button>
      </div></Transition
    >
  </div>
</template>
