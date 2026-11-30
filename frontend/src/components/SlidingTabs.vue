<script setup lang="ts">
import { nextTick, ref } from "vue";
const props = defineProps<{
  modelValue: string;
  options: { value: string; label: string }[];
  label: string;
}>();
const emit = defineEmits<{ "update:modelValue": [value: string] }>();
const group = ref<HTMLElement>();
async function keyboard(event: KeyboardEvent) {
  const index = props.options.findIndex((o) => o.value === props.modelValue);
  let target = index;
  if (event.key === "ArrowRight") target = (index + 1) % props.options.length;
  else if (event.key === "ArrowLeft")
    target = (index - 1 + props.options.length) % props.options.length;
  else if (event.key === "Home") target = 0;
  else if (event.key === "End") target = props.options.length - 1;
  else return;
  event.preventDefault();
  emit("update:modelValue", props.options[target]!.value);
  await nextTick();
  group.value?.querySelectorAll("button")[target]?.focus();
}
</script>
<template>
  <div
    ref="group"
    class="sliding-tabs"
    role="group"
    :aria-label="label"
    :style="{
      '--tab-count': options.length,
      '--tab-index': options.findIndex((o) => o.value === modelValue),
    }"
    @keydown="keyboard"
  >
    <span class="tabs-pill" aria-hidden="true"></span>
    <button
      v-for="o in options"
      :key="o.value"
      type="button"
      :aria-pressed="o.value === modelValue"
      :tabindex="o.value === modelValue ? 0 : -1"
      @click="emit('update:modelValue', o.value)"
    >
      {{ o.label }}
    </button>
  </div>
</template>
