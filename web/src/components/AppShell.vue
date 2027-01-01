<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { Container, Menu, Rocket, Search, X, Zap } from '@lucide/vue'
import Button from '@/components/ui/Button.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'

const STORAGE_KEY = 'theme'
const route = useRoute()
const isDark = ref(false)
const menuOpen = ref(false)

const links = [
  { to: '/', label: 'GitHub 加速', icon: Rocket },
  { to: '/images', label: '离线镜像', icon: Container },
  { to: '/search', label: '镜像搜索', icon: Search },
] as const

const currentPath = computed(() => route.path)

function applyTheme(dark: boolean) {
  isDark.value = dark
  document.documentElement.classList.toggle('dark', dark)
  localStorage.setItem(STORAGE_KEY, dark ? 'dark' : 'light')
}

function toggleTheme() {
  applyTheme(!isDark.value)
}

function closeMenu() {
  menuOpen.value = false
}

onMounted(() => {
  const saved = localStorage.getItem(STORAGE_KEY)
  if (saved === 'dark' || saved === 'light') {
    applyTheme(saved === 'dark')
  } else {
    applyTheme(window.matchMedia('(prefers-color-scheme: dark)').matches)
  }
})
</script>

<template>
  <div class="shell-atmosphere flex min-h-screen flex-col text-foreground">
    <header class="sticky top-0 z-50 border-b border-border/50 bg-background/70 backdrop-blur-xl">
      <div class="mx-auto flex h-[4.25rem] max-w-6xl items-center justify-between gap-3 px-5 sm:px-8">
        <RouterLink
          to="/"
          class="flex items-center gap-3 font-display text-lg font-semibold tracking-tight transition-opacity hover:opacity-80"
          @click="closeMenu"
        >
          <span class="brand-mark flex size-9 items-center justify-center rounded-lg">
            <Zap class="size-[18px]" />
          </span>
          <span>HubProxy</span>
        </RouterLink>

        <nav class="hidden items-center gap-1.5 md:flex">
          <RouterLink
            v-for="link in links"
            :key="link.to"
            :to="link.to"
            class="inline-flex items-center gap-1.5 rounded-full px-4 py-2 text-[15px] transition-colors duration-150"
            :class="currentPath === link.to ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:bg-accent hover:text-foreground'"
          >
            <component :is="link.icon" class="size-4" />
            {{ link.label }}
          </RouterLink>
          <ThemeToggle :is-dark="isDark" button-class="ml-1" @toggle="toggleTheme" />
        </nav>

        <div class="flex items-center gap-0.5 md:hidden">
          <ThemeToggle :is-dark="isDark" @toggle="toggleTheme" />
          <Button variant="ghost" size="icon" aria-label="菜单" @click="menuOpen = !menuOpen">
            <Transition name="fade" mode="out-in">
              <X v-if="menuOpen" key="x" class="size-4" />
              <Menu v-else key="menu" class="size-4" />
            </Transition>
          </Button>
        </div>
      </div>

      <Transition name="menu">
        <div v-if="menuOpen" class="border-t border-border px-5 py-2 md:hidden">
          <div class="flex flex-col gap-1">
            <RouterLink
              v-for="link in links"
              :key="link.to"
              :to="link.to"
              class="inline-flex items-center gap-2 rounded-full px-3.5 py-2 text-[15px] transition-colors"
              :class="currentPath === link.to ? 'bg-primary text-primary-foreground' : 'text-muted-foreground'"
              @click="closeMenu"
            >
              <component :is="link.icon" class="size-4" />
              {{ link.label }}
            </RouterLink>
          </div>
        </div>
      </Transition>
    </header>

    <main class="mx-auto w-full max-w-6xl flex-1 px-5 py-10 text-base sm:px-8 sm:py-16">
      <slot />
    </main>

    <footer class="flex justify-center pb-10 pt-2">
      <a
        href="https://github.com/sky22333/hubproxy"
        target="_blank"
        rel="noopener noreferrer"
        aria-label="GitHub"
        class="text-muted-foreground transition-colors duration-150 hover:text-foreground"
      >
        <svg viewBox="0 0 24 24" fill="currentColor" class="size-5" aria-hidden="true">
          <path d="M12 .297c-6.63 0-12 5.373-12 12 0 5.303 3.438 9.8 8.205 11.385.6.113.82-.258.82-.577 0-.285-.01-1.04-.015-2.04-3.338.724-4.042-1.61-4.042-1.61C4.422 18.07 3.633 17.7 3.633 17.7c-1.087-.744.084-.729.084-.729 1.205.084 1.838 1.236 1.838 1.236 1.07 1.835 2.809 1.305 3.495.998.108-.776.417-1.305.76-1.605-2.665-.3-5.466-1.332-5.466-5.93 0-1.31.465-2.38 1.235-3.22-.135-.303-.54-1.523.105-3.176 0 0 1.005-.322 3.3 1.23.96-.267 1.98-.399 3-.405 1.02.006 2.04.138 3 .405 2.28-1.552 3.285-1.23 3.285-1.23.645 1.653.24 2.873.12 3.176.765.84 1.23 1.91 1.23 3.22 0 4.61-2.805 5.625-5.475 5.92.42.36.81 1.096.81 2.22 0 1.606-.015 2.896-.015 3.286 0 .315.21.69.825.57C20.565 22.092 24 17.592 24 12.297c0-6.627-5.373-12-12-12" />
        </svg>
      </a>
    </footer>
  </div>
</template>
