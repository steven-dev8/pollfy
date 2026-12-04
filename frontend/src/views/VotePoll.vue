<script setup lang="ts">
import { tr } from "../lib/i18n";
import { computed, onMounted, onBeforeUnmount, ref } from "vue";
import { useRoute } from "vue-router";
import { Check, LockKeyhole, Clock3, RefreshCw } from "@lucide/vue";
import {
  api,
  APIError,
  errorMessage,
  optionLabel,
  dateLabel,
  type Poll,
  type Results,
} from "../lib/api";
import { zoneLabel } from "../lib/time";
import SlidingTabs from "../components/SlidingTabs.vue";
import MorphButton from "../components/MorphButton.vue";
import ResultsPanel from "../components/ResultsPanel.vue";
const id = String(useRoute().params.id);
const poll = ref<Poll>(),
  results = ref<Results>(),
  loading = ref(true),
  error = ref(""),
  refreshError = ref("");
const selected = ref<string[]>([]),
  name = ref(""),
  tab = ref("vote"),
  busy = ref(false),
  success = ref(false),
  validation = ref(""),
  retryHint = ref("");
const canSeeResults = computed(
  () => !!poll.value && (poll.value.has_voted || poll.value.status !== "open"),
);
const statusLabel = computed(() =>
  poll.value?.status === "open"
    ? tr("Votação aberta")
    : poll.value?.status === "expired"
      ? tr("Prazo encerrado")
      : tr("Votação encerrada"),
);
let timer: ReturnType<typeof setInterval> | undefined;
let active = true,
  fetching = false;
async function load(initial = false) {
  if (fetching) return;
  fetching = true;
  try {
    const current = await api.poll(id);
    if (!active) return;
    poll.value = current;
    error.value = "";
    refreshError.value = "";
    if (initial && current.previous_vote) {
      selected.value =
        current.previous_vote.option_ids ??
        (current.previous_vote.option_id
          ? [current.previous_vote.option_id]
          : []);
      name.value = current.previous_vote.name || "";
    }
    if (current.status !== "open") tab.value = "results";
    if (canSeeResults.value) results.value = await api.results(id);
  } catch (e) {
    if (active) {
      if (initial || !poll.value) error.value = errorMessage(e);
      else refreshError.value = errorMessage(e);
    }
  } finally {
    loading.value = false;
    fetching = false;
  }
}
async function vote() {
  if (!poll.value || busy.value || success.value) return;
  validation.value = "";
  retryHint.value = "";
  refreshError.value = "";
  if (!selected.value.length) {
    validation.value = poll.value.allow_multiple_choices
      ? "Escolha pelo menos uma opção para votar."
      : "Escolha uma opção para votar.";
    document.querySelector<HTMLInputElement>('input[name="option"]')?.focus();
    return;
  }
  if (!poll.value.anonymous && !name.value.trim()) {
    validation.value = "Informe seu nome para registrar o voto.";
    document.getElementById("voter-name")?.focus();
    return;
  }
  busy.value = true;
  try {
    await api.vote(
      id,
      poll.value.allow_multiple_choices ? selected.value : selected.value[0]!,
      poll.value.anonymous ? undefined : name.value.trim(),
    );
    success.value = true;
    poll.value.has_voted = true;
    await load();
  } catch (e) {
    validation.value = errorMessage(e);
    if (e instanceof APIError && e.status === 409) await load();
    else if (!(e instanceof APIError))
      retryHint.value = poll.value.allow_multiple
        ? "Antes de reenviar, consulte os resultados: a resposta pode ter sido registrada."
        : "Você pode reenviar com segurança para atualizar seu voto.";
  } finally {
    busy.value = false;
  }
}
function selectOption(id: string, event: Event) {
  const checked = (event.target as HTMLInputElement).checked;
  selected.value = poll.value?.allow_multiple_choices
    ? checked
      ? [...selected.value.filter((value) => value !== id), id]
      : selected.value.filter((value) => value !== id)
    : [id];
  changeSelection();
}
function changeSelection() {
  success.value = false;
  validation.value = "";
  retryHint.value = "";
}
function anotherResponse() {
  success.value = false;
  selected.value = [];
  tab.value = "vote";
}
onMounted(async () => {
  await load(true);
  if (active)
    timer = setInterval(() => {
      if (!document.hidden && !busy.value) void load();
    }, 10000);
});
onBeforeUnmount(() => {
  active = false;
  clearInterval(timer);
});
</script>

<template>
  <div class="vote-page page-enter">
    <div v-if="loading" class="empty-state" role="status">
      <span class="loading-dot"></span>
      <p>{{ tr("Preparando sua enquete…") }}</p>
    </div>
    <div v-else-if="!poll" class="empty-state">
      <h1 tabindex="-1">{{ tr("Não encontramos essa enquete.") }}</h1>
      <p role="alert">{{ tr(error) }}</p>
      <button class="button secondary" @click="load(true)">
        {{ tr("Tentar novamente") }}</button><RouterLink
        to="/create"
        class="text-link"
        >{{ tr("Criar uma enquete") }}</RouterLink
      >
    </div>
    <template v-else>
      <div class="vote-intro">
        <div class="poll-status" :class="poll.status">
          <span></span>{{ statusLabel }}
        </div>
      </div>
      <div class="panel vote-card">
        <h1 tabindex="-1">{{ poll.question }}</h1>
        <p v-if="poll.status !== 'open'" class="poll-description">
          {{ tr("A votação terminou.") }}
        </p>
        <p v-if="poll.type === 'schedule'" class="timezone-note">
          {{ tr("Horário de {zone}", { zone: zoneLabel(poll.timezone) }) }}
        </p>
        <SlidingTabs
          v-if="canSeeResults && poll.status === 'open'"
          v-model="tab"
          :label="tr('Visualização da enquete')"
          :options="[
            { value: 'vote', label: tr('Seu voto') },
            { value: 'results', label: tr('Resultados') },
          ]"
        />
        <form
          v-if="tab === 'vote' && poll.status === 'open'"
          class="vote-form"
          @submit.prevent="vote"
        >
          <fieldset :disabled="busy">
            <legend class="sr-only">
              {{
                poll.allow_multiple_choices
                  ? tr("Escolha uma ou mais opções")
                  : tr("Escolha uma opção")
              }}
            </legend>
            <p v-if="poll.allow_multiple_choices" class="field-hint">
              {{ tr("Você pode escolher mais de uma opção.") }}
            </p>
            <div class="vote-options">
              <label
                v-for="option in poll.options"
                :key="option.id"
                class="vote-choice"
                :class="{
                  selected: selected.includes(option.id),
                  multiple: poll.allow_multiple_choices,
                }"
                ><input
                  :checked="selected.includes(option.id)"
                  :type="poll.allow_multiple_choices ? 'checkbox' : 'radio'"
                  name="option"
                  :value="option.id"
                  @change="selectOption(option.id, $event)" /><span
                  class="choice-label"
                  >{{ optionLabel(option, poll.timezone) }}</span
                ><span class="choice-check" aria-hidden="true"
                  ><Check :size="15" /></span
              ></label>
            </div>
            <div v-if="!poll.anonymous" class="field voter-name">
              <label for="voter-name">{{ tr("Seu nome") }}</label><input
                id="voter-name"
                v-model="name"
                autocomplete="name"
                maxlength="100"
                aria-describedby="name-hint"
                @input="changeSelection"
              /><span id="name-hint" class="field-hint">{{
                tr("Seu nome aparece nos resultados.")
              }}</span>
            </div>
            <p v-if="validation" role="alert" class="error-message">
              {{ tr(validation) }} {{ tr(retryHint) }}
            </p>
            <div class="vote-submit">
              <MorphButton
                :label="
                  poll.has_voted && poll.editable
                    ? tr('Salvar alteração')
                    : tr('Votar')
                "
                :busy="busy"
                :success="success"
              />
              <p v-if="success" role="status" class="success-message">
                {{
                  poll.allow_multiple
                    ? tr("Sua resposta foi registrada.")
                    : tr("Seu voto foi registrado.")
                }}<button
                  type="button"
                  class="text-link"
                  @click="tab = 'results'"
                >
                  {{ tr("Ver resultados") }}
                </button>
              </p>
              <p v-else-if="poll.anonymous" class="vote-privacy">
                <LockKeyhole :size="14" />{{ tr("Voto anônimo") }}
              </p>
            </div>
            <button
              v-if="success && poll.allow_multiple"
              type="button"
              class="text-link another-response"
              @click="anotherResponse"
            >
              {{ tr("Enviar outra resposta") }}
            </button>
          </fieldset>
        </form>
        <div v-else-if="results" class="vote-results">
          <ResultsPanel :results="results" :timezone="poll.timezone" /><button
            v-if="poll.status === 'open'"
            class="button secondary"
            @click="poll.allow_multiple ? anotherResponse() : (tab = 'vote')"
          >
            {{
              poll.allow_multiple
                ? tr("Enviar outra resposta")
                : tr("Alterar meu voto")
            }}
          </button>
        </div>
        <div v-else class="empty-state compact">
          <p>{{ tr("Não foi possível carregar os resultados.") }}</p>
          <button class="button secondary" @click="load()">
            {{ tr("Tentar novamente") }}
          </button>
        </div>
        <div v-if="poll.expires_at" class="deadline-note">
          <Clock3 :size="15" /><span
            >{{
              poll.status === "open"
                ? tr("Votação até")
                : tr("Prazo da votação:")
            }}
            {{ dateLabel(poll.expires_at, poll.timezone) }}</span
          >
        </div>
        <p v-if="refreshError" class="error-message" role="status">
          {{ tr(refreshError)
          }}<button class="text-link" @click="load()">
            <RefreshCw :size="14" />{{ tr("Atualizar") }}
          </button>
        </p>
      </div>
      <p class="vote-bottom">
        {{ tr("Tem uma pergunta para o seu grupo?")
        }}<RouterLink to="/create">{{ tr("Crie sua enquete") }}</RouterLink>
      </p>
    </template>
  </div>
</template>
