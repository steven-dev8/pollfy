<script setup lang="ts">
import type { Results } from "../lib/api";
import { optionLabel } from "../lib/time";
import { tr, voteCount, numberLabel, percentLabel } from "../lib/i18n";
defineProps<{ results: Results; timezone?: string }>();
</script>
<template>
  <div class="results-panel">
    <div class="section-heading">
      <h2>{{ tr("Resultados") }}</h2>
      <span v-if="results.total" class="count-label">{{
        voteCount(results.total)
      }}</span>
    </div>
    <p v-if="!results.total" class="muted">{{ tr("Nenhum voto ainda") }}</p>
    <ol v-else class="result-list">
      <li
        v-for="(option, i) in results.options"
        :key="option.id"
        class="result-item"
        :style="{
          '--result-color': ['var(--sage)', 'var(--clay)', 'var(--blue)'][
            i % 3
          ],
        }"
      >
        <div class="result-top">
          <span>{{ optionLabel(option, timezone) }}</span
          ><strong>{{ percentLabel(option.count / results.total) }}</strong>
        </div>
        <div
          class="result-track"
          role="meter"
          :aria-label="optionLabel(option, timezone)"
          :aria-valuenow="option.count"
          :aria-valuemin="0"
          :aria-valuemax="results.total"
          :aria-valuetext="
            tr('{count} de {total} votos', {
              count: numberLabel(option.count),
              total: numberLabel(results.total),
            })
          "
        >
          <span
            :style="{ width: `${(option.count / results.total) * 100}%` }"
          ></span>
        </div>
        <div class="result-bottom">
          <span>{{ voteCount(option.count) }}</span>
          <details v-if="option.names?.length">
            <summary>
              {{
                tr("Ver nomes ({n})", { n: numberLabel(option.names.length) })
              }}
            </summary>
            <ul>
              <li v-for="(name, n) in option.names" :key="n">{{ name }}</li>
            </ul>
          </details>
        </div>
      </li>
    </ol>
  </div>
</template>
