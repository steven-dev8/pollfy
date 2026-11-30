<script setup lang="ts">
import { nextTick } from "vue";
const model = defineModel<string>({ required: true });
function input(event: Event) {
  const el = event.target as HTMLInputElement;
  const position = el.selectionStart ?? el.value.length;
  const before = el.value.slice(0, position).replace(/\D/g, "").length;
  const digits = el.value.replace(/\D/g, "").slice(0, 4);
  const value =
    digits.length > 2 ? `${digits.slice(0, 2)}:${digits.slice(2)}` : digits;
  model.value = value;
  el.value = value;
  void nextTick(() => {
    const caret = before + (before > 2 ? 1 : 0);
    el.setSelectionRange(caret, caret);
  });
}
</script>
<template>
  <input
    :value="model"
    type="text"
    inputmode="numeric"
    placeholder="HH:mm"
    maxlength="5"
    autocomplete="off"
    @input="input"
  />
</template>
