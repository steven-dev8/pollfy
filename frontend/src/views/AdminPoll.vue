<script setup lang="ts">
import { tr } from "../lib/i18n";
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  Check,
  Copy,
  KeyRound,
  Link,
  Clock3,
  Users,
  RefreshCw,
  CircleStop,
  ExternalLink,
} from "@lucide/vue";
import {
  api,
  APIError,
  adminToken,
  saveAdminToken,
  publicLink,
  privateLink,
  errorMessage,
  dateLabel,
  type Poll,
  type Results,
} from "../lib/api";
import { zoneLabel } from "../lib/time";
import ResultsPanel from "../components/ResultsPanel.vue";
import AdminMenu from "../components/AdminMenu.vue";
const route = useRoute(),
  router = useRouter(),
  id = String(route.params.id);
const token = ref(
  new URLSearchParams(route.hash.slice(1)).get("token") || adminToken(id),
);
const tokenInput = ref(""),
  poll = ref<Poll>(),
  results = ref<Results>();
const loading = ref(true),
  authorized = ref(false),
  error = ref(""),
  actionError = ref(""),
  busy = ref(false),
  refreshing = ref(false);
const copied = ref(""),
  manualCopy = ref(""),
  manualLabel = ref(""),
  dialog = ref<HTMLDialogElement>();
const isClosed = computed(() => poll.value?.status !== "open");
const statusLabel = computed(() =>
  poll.value?.status === "open"
    ? tr("Votação aberta")
    : poll.value?.status === "expired"
      ? tr("Prazo encerrado")
      : tr("Votação encerrada"),
);
let timer: ReturnType<typeof setInterval> | undefined,
  copyTimer: ReturnType<typeof setTimeout> | undefined;
let active = true;
async function load(initial = false) {
  if (refreshing.value) return;
  refreshing.value = true;
  try {
    const current = await api.poll(id);
    if (!active) return;
    poll.value = current;
    if (token.value) {
      const counts = await api.results(id, token.value);
      if (!active) return;
      results.value = counts;
      authorized.value = true;
      saveAdminToken(id, token.value);
    }
    error.value = "";
    actionError.value = "";
  } catch (e) {
    if (!active) return;
    if (e instanceof APIError && [401, 403].includes(e.status)) {
      authorized.value = false;
      results.value = undefined;
      error.value =
        "Esse acesso de administração não é válido. Confira o link ou a chave.";
    } else if (initial || !poll.value) error.value = errorMessage(e);
    else actionError.value = errorMessage(e);
  } finally {
    loading.value = false;
    refreshing.value = false;
  }
}
async function unlock() {
  let candidate = tokenInput.value.trim();
  try {
    const url = new URL(candidate);
    candidate = new URLSearchParams(url.hash.slice(1)).get("token") || "";
  } catch {}
  if (!/^[A-Za-z0-9_-]{43}$/.test(candidate)) {
    error.value = "Cole o link privado completo ou a chave de administração.";
    return;
  }
  token.value = candidate;
  await load(true);
}
async function copy(kind: "public" | "private") {
  actionError.value = "";
  manualCopy.value = "";
  const value =
    kind === "public" ? publicLink(id) : privateLink(id, token.value);
  try {
    await navigator.clipboard.writeText(value);
    copied.value = kind;
    clearTimeout(copyTimer);
    copyTimer = setTimeout(() => {
      copied.value = "";
    }, 2200);
  } catch {
    manualCopy.value = value;
    manualLabel.value =
      kind === "public" ? "Link de votação" : "Link privado de administração";
    await nextTick();
    const field = document.getElementById("manual-copy") as HTMLInputElement;
    field?.focus();
    field?.select();
  }
}
async function closePoll() {
  if (busy.value) return;
  busy.value = true;
  actionError.value = "";
  try {
    await api.close(id, token.value);
    dialog.value?.close();
    await load();
  } catch (e) {
    actionError.value = errorMessage(e);
    dialog.value?.close();
  } finally {
    busy.value = false;
  }
}
function menuAction(action: "refresh" | "public" | "private" | "close") {
  if (action === "refresh") void load();
  else if (action === "close") dialog.value?.showModal();
  else void copy(action);
}
onMounted(async () => {
  // Fragment credentials never reach the HTTP server; remove them from the address bar.
  if (route.hash) await router.replace({ path: route.path, hash: "" });
  await load(true);
  if (active)
    timer = setInterval(() => {
      if (!document.hidden && authorized.value && !busy.value) void load();
    }, 10000);
});
onBeforeUnmount(() => {
  active = false;
  clearInterval(timer);
  clearTimeout(copyTimer);
});
</script>

<template>
  <div class="admin-page page-enter">
    <div v-if="loading" class="empty-state" role="status">
      <span class="loading-dot"></span>
      <p>{{ tr("Abrindo seu painel…") }}</p>
    </div>
    <div v-else-if="!poll" class="empty-state">
      <h1 tabindex="-1">{{ tr("Não foi possível abrir a enquete.") }}</h1>
      <p role="alert">{{ tr(error) }}</p>
      <button class="button secondary" @click="load(true)">
        {{ tr("Tentar novamente") }}
      </button>
    </div>
    <div v-else-if="!authorized" class="panel access-panel">
      <span class="large-icon"><KeyRound :size="25" /></span>
      <h1 tabindex="-1">{{ tr("Acesso do criador.") }}</h1>
      <p>
        {{
          tr("Use o link privado ou a chave recebida ao criar esta enquete.")
        }}
      </p>
      <form @submit.prevent="unlock">
        <div class="field">
          <label for="admin-key">{{
            tr("Link ou chave de administração")
          }}</label><input
            id="admin-key"
            v-model="tokenInput"
            type="password"
            autocomplete="off"
          />
        </div>
        <button class="button primary" :disabled="refreshing">
          {{ refreshing ? tr("Verificando…") : tr("Acessar painel") }}
        </button>
        <p v-if="error" role="alert" class="error-message">{{ tr(error) }}</p>
      </form>
      <RouterLink :to="`/p/${id}`" class="text-link">{{
        tr("Ir para a votação")
      }}</RouterLink>
    </div>
    <template v-else>
      <div class="admin-title-row">
        <div class="page-heading">
          <h1 tabindex="-1" class="admin-question">{{ poll.question }}</h1>
        </div>
        <AdminMenu :closed="isClosed" :busy="busy" @action="menuAction" />
      </div>
      <div class="admin-layout">
        <div class="admin-main">
          <div class="panel admin-results-card">
            <div class="section-heading">
              <span class="poll-status" :class="poll.status"
                ><span></span>{{ statusLabel }}</span
              ><RouterLink :to="`/p/${id}`" class="text-link small-text"
                >{{ tr("Ver enquete") }}<ExternalLink :size="14"
              /></RouterLink>
            </div>
            <p v-if="poll.type === 'schedule'" class="timezone-note">
              {{ tr("Horário de {zone}", { zone: zoneLabel(poll.timezone) }) }}
            </p>
            <ResultsPanel
              v-if="results"
              :results="results"
              :timezone="poll.timezone"
            />
            <div class="refresh-note">
              <span>{{
                refreshing ? tr("Atualizando…") : tr("Atualização automática")
              }}</span><button
                type="button"
                class="icon-button"
                :aria-label="tr('Atualizar resultados')"
                :disabled="refreshing"
                @click="load()"
              >
                <RefreshCw :size="16" :class="{ spinner: refreshing }" />
              </button>
            </div>
          </div>
          <p v-if="actionError" role="alert" class="error-message">
            {{ tr(actionError) }}
          </p>
        </div>
        <aside class="admin-aside">
          <div class="panel share-card">
            <span class="step-icon sage"><Link :size="19" /></span>
            <h2>{{ tr("Link da enquete") }}</h2>
            <p>{{ tr("Envie o link pra quem vai votar") }}</p>
            <label for="public-link" class="sr-only">{{
              tr("Link de votação")
            }}</label><input
              id="public-link"
              :value="publicLink(id)"
              readonly
              @focus="($event.target as HTMLInputElement).select()"
            /><button class="button primary" @click="copy('public')">
              <Check v-if="copied === 'public'" :size="17" /><Copy
                v-else
                :size="17"
              />{{
                copied === "public" ? tr("Link copiado") : tr("Copiar link")
              }}
            </button>
          </div>
          <div class="private-card">
            <KeyRound :size="19" />
            <h2>{{ tr("Link privado de administração") }}</h2>
            <p>{{ tr("Guarde este link para voltar ao painel.") }}</p>
            <button class="button secondary" @click="copy('private')">
              <Check v-if="copied === 'private'" :size="16" /><Copy
                v-else
                :size="16"
              />{{
                copied === "private"
                  ? tr("Link privado copiado")
                  : tr("Copiar link privado")
              }}
            </button>
          </div>
          <div class="poll-details">
            <div>
              <Users :size="16" /><span>{{
                poll.allow_multiple
                  ? tr("Respostas repetidas permitidas")
                  : tr("Um voto editável por navegador")
              }}</span>
            </div>
            <div>
              <Clock3 :size="16" /><span>{{
                poll.expires_at
                  ? tr("Prazo: {date}", {
                      date: dateLabel(poll.expires_at, poll.timezone),
                    })
                  : tr("Sem prazo de encerramento")
              }}</span>
            </div>
          </div>
          <button
            v-if="!isClosed"
            class="button end-poll"
            @click="dialog?.showModal()"
          >
            <CircleStop :size="17" />{{ tr("Encerrar votação") }}
          </button>
        </aside>
      </div>
      <p class="sr-only" role="status">
        {{ copied ? tr("Link copiado para a área de transferência.") : "" }}
      </p>
      <div v-if="manualCopy" class="panel manual-copy">
        <div class="field">
          <label for="manual-copy">{{ tr(manualLabel) }}</label>
          <p class="field-hint">
            {{ tr("Selecione e copie o endereço abaixo.") }}
          </p>
          <input id="manual-copy" :value="manualCopy" readonly />
        </div>
        <button class="button secondary" @click="manualCopy = ''">
          {{ tr("Fechar") }}
        </button>
      </div>
      <dialog
        ref="dialog"
        class="confirm-dialog"
        aria-labelledby="close-title"
        @cancel="
          (event) => {
            if (busy) event.preventDefault();
          }
        "
      >
        <span class="large-icon"><CircleStop :size="25" /></span>
        <h2 id="close-title">{{ tr("Encerrar esta votação?") }}</h2>
        <p>
          {{
            tr(
              "Ninguém poderá enviar ou alterar votos. Os resultados ficarão disponíveis para todos com o link.",
            )
          }}
        </p>
        <p class="field-hint">{{ tr("Esta ação não pode ser desfeita.") }}</p>
        <div class="dialog-actions">
          <button
            class="button secondary"
            :disabled="busy"
            @click="dialog?.close()"
          >
            {{ tr("Continuar votação") }}</button><button
            class="button danger"
            :disabled="busy"
            @click="closePoll"
          >
            {{ busy ? tr("Encerrando…") : tr("Encerrar votação") }}
          </button>
        </div>
      </dialog>
    </template>
  </div>
</template>
