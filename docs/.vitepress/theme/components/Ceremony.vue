<script setup lang="ts">
const steps = [
  { route: 'GET /passkeys/login/options', text: 'The package answers with a fresh challenge and keeps it in the session.' },
  { route: 'navigator.credentials.get()', text: 'The device asks the user to unlock it and signs the challenge.' },
  { route: 'POST /passkeys/login', text: 'The package checks the signature and signs the user in.' },
]
</script>

<template>
  <section class="kr-ceremony" aria-label="How a passkey login works">
    <p class="kr-ceremony-label">One login, three steps</p>
    <ol>
      <li v-for="(step, index) in steps" :key="step.route">
        <span class="kr-ceremony-index">{{ index + 1 }}</span>
        <code>{{ step.route }}</code>
        <p>{{ step.text }}</p>
      </li>
    </ol>
  </section>
</template>
