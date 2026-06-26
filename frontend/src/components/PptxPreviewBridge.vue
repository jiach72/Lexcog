<template>
  <component
    :is="resolvedComponent"
    v-if="resolvedComponent"
    :src="props.src"
    @rendered="(event: unknown) => emit('rendered', event)"
    @error="(event: unknown) => emit('error', event)"
  />
</template>

<script setup lang="ts">
import { onMounted, ref, type Component } from 'vue'

const props = defineProps<{ src: ArrayBuffer }>()
const emit = defineEmits<{
  (event: 'rendered', payload: unknown): void
  (event: 'error', payload: unknown): void
}>()

const resolvedComponent = ref<Component | null>(null)
let loaderPromise: Promise<Component> | null = null

function loadScript(src: string): Promise<void> {
  return new Promise((resolve, reject) => {
    const scriptId = 'vue-office-pptx-umd'
    const existing = document.getElementById(scriptId) as HTMLScriptElement | null
    if (existing) {
      if ((window as Window & { 'vue-office-pptx'?: any })['vue-office-pptx']) {
        resolve()
        return
      }
      existing.addEventListener('load', () => resolve(), { once: true })
      existing.addEventListener('error', () => reject(new Error('Failed to load PPTX preview script')), { once: true })
      return
    }

    const script = document.createElement('script')
    script.id = scriptId
    script.src = src
    script.async = true
    script.onload = () => resolve()
    script.onerror = () => reject(new Error('Failed to load PPTX preview script'))
    document.head.appendChild(script)
  })
}

async function loadVueOfficePptx(): Promise<Component> {
  if (typeof window === 'undefined') {
    throw new Error('PPTX preview is only available in the browser')
  }

  const globalWindow = window as Window & {
    Vue?: any
    VueDemi?: any
    'vue-office-pptx'?: any
  }

  if (globalWindow['vue-office-pptx']) {
    return globalWindow['vue-office-pptx']
  }

  if (!loaderPromise) {
    loaderPromise = (async () => {
      const [vueModule, vueDemiModule] = await Promise.all([
        import('vue'),
        import('vue-demi'),
      ])
      globalWindow.Vue = vueModule
      globalWindow.VueDemi = vueDemiModule
      await loadScript(`${import.meta.env.BASE_URL}vendor/vue-office-pptx.umd.js`)
      const component = globalWindow['vue-office-pptx']
      if (!component) {
        throw new Error('PPTX preview component unavailable')
      }
      return component as Component
    })().catch((err) => {
      loaderPromise = null
      throw err
    })
  }

  return loaderPromise
}

onMounted(async () => {
  try {
    resolvedComponent.value = await loadVueOfficePptx()
  } catch (err) {
    emit('error', err)
  }
})
</script>