<script setup lang="ts">
const tags = [
  {
    side: 'Server',
    lang: 'Go',
    code: `func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{
            passkeys.New[models.User](),
        },
    }
}`,
  },
  {
    side: 'Browser',
    lang: 'JavaScript',
    code: `import { Passkeys } from '@laravel/passkeys'

const { redirect } = await Passkeys.verify()

window.location.href = redirect`,
  },
]

const steps = [
  { route: 'GET /passkeys/login/options', text: 'The package answers with a fresh challenge and keeps it in the session.' },
  { route: 'navigator.credentials.get()', text: 'The device asks the user to unlock it and signs the challenge.' },
  { route: 'POST /passkeys/login', text: 'The package checks the signature and signs the user in.' },
]
</script>

<template>
  <section class="kr-showcase" aria-label="How the Go server and the JavaScript client work together">
    <p class="kr-label">One package on each side</p>
    <div class="kr-ring">
      <figure v-for="tag in tags" :key="tag.side" class="kr-tag">
        <span class="kr-tag-hole" aria-hidden="true" />
        <figcaption>
          <strong>{{ tag.side }}</strong>
          <span>{{ tag.lang }}</span>
        </figcaption>
        <pre><code>{{ tag.code }}</code></pre>
      </figure>
    </div>

    <p class="kr-label">One login, three steps</p>
    <ol class="kr-steps">
      <li v-for="(step, index) in steps" :key="step.route">
        <span class="kr-step-index">{{ index + 1 }}</span>
        <code>{{ step.route }}</code>
        <p>{{ step.text }}</p>
      </li>
    </ol>
  </section>
</template>
