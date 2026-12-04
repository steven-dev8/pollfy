<script setup lang="ts">
import { tr } from "../lib/i18n";
import { computed, nextTick, reactive, ref } from "vue";
import { useRouter } from "vue-router";
import { Plus, X, LockKeyhole, SlidersHorizontal } from "@lucide/vue";
import {
  api,
  errorMessage,
  saveAdminToken,
  optionLabel,
  type CreateInput,
} from "../lib/api";
import { DEFAULT_ZONE, zones, toInstant, zoneLabel } from "../lib/time";
import TimeInput from "../components/TimeInput.vue";
import SlidingTabs from "../components/SlidingTabs.vue";
import MorphButton from "../components/MorphButton.vue";
const router = useRouter();
const timezone = ref(DEFAULT_ZONE);
const question = ref("");
const type = ref("text");
let key = 2;
const options = reactive([
  {
    key: 0,
    text: "",
    date: "",
    start: "",
    endDate: "",
    end: "",
    withEnd: false,
  },
  {
    key: 1,
    text: "",
    date: "",
    start: "",
    endDate: "",
    end: "",
    withEnd: false,
  },
]);
const anonymous = ref(true),
  multiple = ref(false),
  multipleChoices = ref(false),
  withDeadline = ref(false),
  deadline = ref("");
const busy = ref(false),
  error = ref(""),
  errors = ref<Record<string, string>>({});
const preview = computed(() =>
  options.map((o, i) => {
    if (type.value === "text")
      return o.text.trim() || tr("Opção {n}", { n: i + 1 });
    try {
      return optionLabel(
        {
          id: "",
          starts_at: toInstant(o.date, o.start, timezone.value),
          ...(o.withEnd && o.end
            ? { ends_at: toInstant(o.endDate || o.date, o.end, timezone.value) }
            : {}),
        },
        timezone.value,
      );
    } catch {
      return tr("Opção {n}", { n: i + 1 });
    }
  }),
);
function toggleEnd(o: (typeof options)[number]) {
  o.withEnd = !o.withEnd;
  o.end = "";
  o.endDate = o.date;
}
async function addOption() {
  if (options.length >= 10) return;
  options.push({
    key: key++,
    text: "",
    date: "",
    start: "",
    endDate: "",
    end: "",
    withEnd: false,
  });
  await nextTick();
  document.getElementById(`option-${options.length - 1}`)?.focus();
}
async function submit() {
  if (busy.value) return;
  error.value = "";
  errors.value = {};
  if (!question.value.trim())
    errors.value.question = "Escreva a pergunta da enquete.";
  const normalized = new Set<string>();
  const payload: CreateInput = {
    question: question.value.trim(),
    type: type.value as CreateInput["type"],
    anonymous: anonymous.value,
    allow_multiple: multiple.value,
    allow_multiple_choices: multipleChoices.value,
    expires_at: null,
    timezone: timezone.value,
    options: [],
  };
  for (const [i, o] of options.entries()) {
    if (type.value === "text") {
      const text = o.text.trim();
      if (!text) errors.value[`option-${i}`] = "Preencha esta opção.";
      else if (normalized.has(text.toLocaleLowerCase()))
        errors.value[`option-${i}`] = "Essa opção já foi adicionada.";
      normalized.add(text.toLocaleLowerCase());
      payload.options.push({ text });
    } else {
      try {
        const start = toInstant(o.date, o.start, timezone.value);
        const end = o.withEnd
          ? toInstant(o.endDate || o.date, o.end, timezone.value)
          : null;
        if (end && end <= start) {
          errors.value[`end-${i}`] = "O fim precisa ser posterior ao início.";
          continue;
        }
        const value = { starts_at: start, ...(end ? { ends_at: end } : {}) };
        const signature = JSON.stringify(value);
        if (normalized.has(signature))
          errors.value[`option-${i}`] = "Esse horário já foi adicionado.";
        normalized.add(signature);
        payload.options.push(value);
      } catch {
        errors.value[`option-${i}`] =
          "Confira a data e o horário. Horários inexistentes ou ambíguos no fuso escolhido não são aceitos.";
      }
    }
  }
  if (withDeadline.value) {
    let date: Date;
    try {
      date = new Date(
        toInstant(
          deadline.value.slice(0, 10),
          deadline.value.slice(11),
          timezone.value,
        ),
      );
    } catch {
      date = new Date(NaN);
    }
    if (
      !deadline.value ||
      Number.isNaN(date.getTime()) ||
      date.getTime() <= Date.now()
    )
      errors.value.deadline = "Escolha um prazo no futuro.";
    else payload.expires_at = date.toISOString();
  }
  if (Object.keys(errors.value).length) {
    error.value = "Confira os campos destacados antes de continuar.";
    await nextTick();
    document.getElementById(Object.keys(errors.value)[0]!)?.focus();
    return;
  }
  busy.value = true;
  try {
    const created = await api.create(payload);
    saveAdminToken(created.id, created.admin_token);
    await router.push({
      path: `/p/${created.id}/admin`,
      hash: `#token=${encodeURIComponent(created.admin_token)}`,
      state: { justCreated: true },
    });
  } catch (e) {
    error.value = errorMessage(e);
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <div class="create-page page-enter">
    <div class="page-heading">
      <h1 tabindex="-1">{{ tr("Criar enquete") }}</h1>
    </div>
    <div class="create-layout">
      <form class="panel create-form" novalidate @submit.prevent="submit">
        <fieldset :disabled="busy" class="form-fields">
          <div class="field">
            <label for="question">{{
              tr("Qual é a pergunta?")
            }}</label><textarea
              id="question"
              v-model="question"
              rows="2"
              maxlength="500"
              :placeholder="tr('Ex.: Onde vamos jantar na sexta?')"
              :aria-invalid="!!errors.question"
              :aria-describedby="errors.question ? 'question-error' : undefined"
            ></textarea
            ><span
              v-if="errors.question"
              id="question-error"
              class="field-error"
              >{{ tr(errors.question!) }}</span
            >
          </div>
          <div class="field">
            <span class="field-label" id="type-label">{{
              tr("Tipo de resposta")
            }}</span><SlidingTabs
              v-model="type"
              :label="tr('Tipo de resposta')"
              :options="[
                { value: 'text', label: tr('Texto') },
                { value: 'schedule', label: tr('Horários') },
              ]"
            />
          </div>
          <div class="options-section">
            <div class="section-heading">
              <h2>
                {{
                  type === "text"
                    ? tr("Opções de resposta")
                    : tr("Datas e horários")
                }}
              </h2>
              <span class="muted small-text">{{
                tr("{n} de 10", { n: options.length })
              }}</span>
            </div>
            <div class="option-input-list">
              <div
                v-for="(o, i) in options"
                :key="o.key"
                class="option-editor"
                :class="{ 'schedule-editor': type === 'schedule' }"
              >
                <div v-if="type === 'text'" class="option-field">
                  <label :for="`option-${i}`">{{
                    tr("Opção {n}", { n: i + 1 })
                  }}</label><input
                    :id="`option-${i}`"
                    v-model="o.text"
                    maxlength="300"
                    :aria-invalid="!!errors[`option-${i}`]"
                    :aria-describedby="
                      errors[`option-${i}`] ? `option-error-${i}` : undefined
                    "
                  /><span
                    v-if="errors[`option-${i}`]"
                    :id="`option-error-${i}`"
                    class="field-error"
                    >{{ tr(errors[`option-${i}`]!) }}</span
                  >
                </div>
                <fieldset v-else class="schedule-fields">
                  <legend>{{ tr("Opção {n}", { n: i + 1 }) }}</legend>
                  <div class="schedule-pair">
                    <div class="field">
                      <label :for="`date-${i}`">{{ tr("Data") }}</label><input
                        :id="`date-${i}`"
                        v-model="o.date"
                        type="date"
                        :aria-invalid="!!errors[`option-${i}`]"
                        :aria-describedby="
                          errors[`option-${i}`]
                            ? `option-error-${i}`
                            : undefined
                        "
                      />
                    </div>
                    <div class="field">
                      <label :for="`option-${i}`">{{
                        tr("Início")
                      }}</label><TimeInput
                        :id="`option-${i}`"
                        v-model="o.start"
                        :aria-invalid="!!errors[`option-${i}`]"
                        :aria-describedby="
                          errors[`option-${i}`]
                            ? `option-error-${i}`
                            : undefined
                        "
                      />
                    </div>
                  </div>
                  <div v-if="o.withEnd" class="schedule-pair">
                    <div class="field">
                      <label :for="`end-date-${i}`">{{
                        tr("Data do fim")
                      }}</label><input
                        :id="`end-date-${i}`"
                        :value="o.endDate || o.date"
                        @input="
                          o.endDate = ($event.target as HTMLInputElement).value
                        "
                        type="date"
                      />
                    </div>
                    <div class="field">
                      <label :for="`end-${i}`">{{ tr("Fim") }}</label><TimeInput
                        :id="`end-${i}`"
                        v-model="o.end"
                        :aria-invalid="!!errors[`end-${i}`]"
                        :aria-describedby="
                          errors[`end-${i}`] ? `end-error-${i}` : undefined
                        "
                      />
                    </div>
                  </div>
                  <button
                    type="button"
                    class="text-link end-toggle"
                    @click="toggleEnd(o)"
                  >
                    {{
                      o.withEnd
                        ? tr("Remover horário de fim")
                        : tr("Adicionar horário de fim")
                    }}
                  </button>
                  <span
                    v-if="errors[`option-${i}`]"
                    :id="`option-error-${i}`"
                    class="field-error"
                    >{{ tr(errors[`option-${i}`]!) }}</span
                  >
                  <span
                    v-if="errors[`end-${i}`]"
                    :id="`end-error-${i}`"
                    class="field-error"
                    >{{ tr(errors[`end-${i}`]!) }}</span
                  >
                </fieldset>
                <button
                  type="button"
                  class="icon-button remove-option"
                  :disabled="options.length <= 2"
                  :aria-label="tr('Remover opção {n}', { n: i + 1 })"
                  @click="options.splice(i, 1)"
                >
                  <X :size="16" />
                </button>
              </div>
            </div>
            <button
              type="button"
              class="add-option"
              :disabled="options.length >= 10"
              @click="addOption"
            >
              <Plus :size="17" />{{ tr("Adicionar opção") }}
            </button>
          </div>
          <details class="settings">
            <summary>
              <SlidersHorizontal :size="18" />{{
                tr("Configurações da enquete")
              }}
            </summary>
            <div class="settings-body">
              <div v-if="type === 'schedule'" class="field">
                <label for="timezone">{{ tr("Fuso horário") }}</label>
                <select id="timezone" v-model="timezone">
                  <option v-for="zone in zones" :key="zone.id" :value="zone.id">
                    {{ tr(zone.name) }}
                  </option>
                </select>
              </div>
              <label class="switch-row"
                ><span
                  ><strong>{{ tr("Votação anônima") }}</strong
                  ><small>{{
                    tr("Ninguém precisa informar o nome.")
                  }}</small></span
                ><input
                  v-model="anonymous"
                  type="checkbox"
                  role="switch" /><span
                  class="switch-track"
                  aria-hidden="true"
                ></span
              ></label>
              <label class="switch-row">
                <span><strong>{{ tr("Permitir múltiplas respostas") }}</strong>
                  <small>{{ tr("Permite selecionar mais de uma opção no mesmo voto.") }}</small></span>
                <input v-model="multipleChoices" type="checkbox" role="switch" />
                <span class="switch-track" aria-hidden="true"></span>
              </label>
              <label class="switch-row"
                ><span
                  ><strong>{{ tr("Permitir respostas repetidas") }}</strong
                  ><small>{{
                    tr("Cada envio conta como um novo voto.")
                  }}</small></span
                ><input v-model="multiple" type="checkbox" role="switch" /><span
                  class="switch-track"
                  aria-hidden="true"
                ></span
              ></label>
              <label class="switch-row"
                ><span
                  ><strong>{{ tr("Definir um prazo") }}</strong
                  ><small>{{
                    tr("Encerre a votação automaticamente.")
                  }}</small></span
                ><input
                  v-model="withDeadline"
                  type="checkbox"
                  role="switch" /><span
                  class="switch-track"
                  aria-hidden="true"
                ></span
              ></label>
              <div v-if="withDeadline" class="field deadline-field">
                <label for="deadline"
                  >{{ tr("Encerrar em") }} · {{ zoneLabel(timezone) }}</label
                ><input
                  id="deadline"
                  v-model="deadline"
                  type="datetime-local"
                  :aria-invalid="!!errors.deadline"
                  :aria-describedby="
                    errors.deadline ? 'deadline-error' : undefined
                  "
                /><span
                  v-if="errors.deadline"
                  id="deadline-error"
                  class="field-error"
                  >{{ tr(errors.deadline!) }}</span
                >
              </div>
            </div>
          </details>
          <div class="form-submit">
            <MorphButton :label="tr('Criar enquete')" :busy="busy" />
          </div>
          <p v-if="error" role="alert" class="error-message">{{ tr(error) }}</p>
        </fieldset>
      </form>
      <aside class="create-aside">
        <div class="poll-preview">
          <h2 class="preview-title">{{ tr("Prévia") }}</h2>
          <h3 class="preview-question">
            {{ question.trim() || tr("Pergunta da enquete") }}
          </h3>
          <p v-if="type === 'schedule'" class="timezone-note">
            {{ tr("Horário de {zone}", { zone: zoneLabel(timezone) }) }}
          </p>
          <div class="preview-options">
            <div v-for="(label, i) in preview" :key="i">
              <span class="preview-radio"></span><span>{{ label }}</span>
            </div>
          </div>
          <div v-if="anonymous" class="preview-foot">
            <LockKeyhole :size="16" />{{ tr("Voto anônimo") }}
          </div>
        </div>
      </aside>
    </div>
  </div>
</template>
