<script setup lang="ts">
import { useData } from 'vitepress'
import DefaultTheme, { useSidebar, VPLink, VPSocialLinks } from 'vitepress/theme'
import { computed, onMounted, onUnmounted, ref } from 'vue'

const { sidebar } = useSidebar()
const { page, theme, isDark } = useData()
const current = computed(() => {
  const path = page.value.relativePath
  return path === 'index.md' ? '/' : '/' + path.replace(/\.md$/, '')
})
const drawer = ref<HTMLDialogElement>()

function openDrawer() {
  drawer.value?.showModal()
  drawer.value?.querySelector('[aria-current="page"]')?.scrollIntoView({ block: 'nearest' })
}

function closeDrawer() {
  drawer.value?.close()
}

let desktop: MediaQueryList
onMounted(() => {
  desktop = window.matchMedia('(min-width: 960px)')
  desktop.addEventListener('change', closeDrawer)
})
onUnmounted(() => desktop.removeEventListener('change', closeDrawer))
</script>

<template>
  <DefaultTheme.Layout>
    <template #nav-bar-content-after>
      <button class="docs-toggle" aria-label="Open documentation menu" aria-haspopup="dialog"
        aria-controls="docs-menu" @click="openDrawer">
        <span class="vpi-align-left" aria-hidden="true" />
      </button>
      <dialog ref="drawer" id="docs-menu" aria-label="Documentation" @click.self="closeDrawer">
        <nav aria-label="Documentation">
          <header>
            <strong>Documentation</strong>
            <button aria-label="Close documentation menu" autofocus @click="closeDrawer">
              <span class="vpi-plus" aria-hidden="true" />
            </button>
          </header>
          <section v-for="group in sidebar" :key="group.text">
            <h2>{{ group.text }}</h2>
            <VPLink v-for="item in group.items" :key="item.link" :href="item.link"
              :aria-current="item.link === current ? 'page' : undefined" @click="closeDrawer">
              {{ item.text }}
            </VPLink>
          </section>
          <footer>
            <button @click="isDark = !isDark">
              <span :class="isDark ? 'vpi-sun' : 'vpi-moon'" aria-hidden="true" />
              {{ isDark ? 'Light mode' : 'Dark mode' }}
            </button>
            <VPSocialLinks :links="theme.socialLinks" />
          </footer>
        </nav>
      </dialog>
    </template>
  </DefaultTheme.Layout>
</template>
