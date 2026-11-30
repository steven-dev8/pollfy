<script setup lang="ts">
import { tr } from "../lib/i18n";
</script>
<template>
  <div class="empty-state">
    <span class="eyebrow">{{ tr("Página não encontrada") }}</span>
    <h1 tabindex="-1">{{ tr("Esse link não leva a uma enquete.") }}</h1>
    <p>{{ tr("Confira o endereço ou comece uma nova votação.") }}</p>
    <RouterLink to="/create" class="button primary">{{
      tr("Criar enquete")
    }}</RouterLink>
  </div>
</template>
