<script setup lang="ts">
import { onUnmounted, ref } from 'vue'

const prompt = `Install and configure t3pulse on this machine. Follow the guide at
https://github.com/nouvenir/t3pulse/blob/main/docs/agent-setup.md`

const status = ref<'idle' | 'copied' | 'failed'>('idle')
let reset: number

async function copyPrompt() {
  window.clearTimeout(reset)
  try {
    await navigator.clipboard.writeText(prompt)
    status.value = 'copied'
    reset = window.setTimeout(() => { status.value = 'idle' }, 2500)
  } catch {
    status.value = 'failed'
  }
}

onUnmounted(() => window.clearTimeout(reset))
</script>

<template>
  <section class="agent-setup">
    <div class="prompt-header">
      <h2>Set up with an AI agent</h2>
      <button type="button" :class="status" @click="copyPrompt">
        <span aria-hidden="true" />
        {{ status === 'copied' ? 'Copied!' : 'Copy prompt' }}
      </button>
    </div>
    <code>{{ prompt }}</code>
    <p role="status" :class="{ 'visually-hidden': status !== 'failed' }">
      <template v-if="status === 'failed'">Select the prompt and copy it manually.</template>
      <template v-else-if="status === 'copied'">Prompt copied. Paste it into your coding agent.</template>
    </p>
  </section>
</template>
