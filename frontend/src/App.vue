<template>
  <div id="app" v-if="isLoggedIn">
    <header>
      <nav>
        <router-link to="/" class="brand">AI-KP TRPG</router-link>
        <div class="nav-right">
          <router-link to="/">首页</router-link>
          <router-link to="/profile">{{ user?.nickname }}</router-link>
          <button @click="handleLogout">退出</button>
        </div>
      </nav>
    </header>
    <main>
      <router-view />
    </main>
  </div>
  <router-view v-else />
</template>

<script setup>
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from './stores/auth'

const router = useRouter()
const auth = useAuthStore()

const isLoggedIn = computed(() => auth.isLoggedIn)
const user = computed(() => auth.user)

function handleLogout() {
  auth.logout()
  router.push('/login')
}
</script>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
  background: #0f172a;
  color: #e2e8f0;
  line-height: 1.6;
}

a {
  color: #818cf8;
  text-decoration: none;
}

/* ---- Layout ---- */

header {
  background: #1e293b;
  border-bottom: 1px solid #334155;
  padding: 0 1.5rem;
}

nav {
  max-width: 1024px;
  margin: 0 auto;
  display: flex;
  align-items: center;
  height: 56px;
  gap: 1.5rem;
}

.brand {
  font-weight: 700;
  font-size: 1.125rem;
  color: #e2e8f0;
  margin-right: auto;
}

.nav-right {
  display: flex;
  align-items: center;
  gap: 1rem;
}

.nav-right a {
  color: #94a3b8;
  font-size: 0.875rem;
}

.nav-right a.router-link-exact-active {
  color: #e2e8f0;
}

.nav-right button {
  padding: 0.375rem 0.875rem;
  border: 1px solid #475569;
  border-radius: 6px;
  background: transparent;
  color: #94a3b8;
  font-size: 0.8125rem;
  cursor: pointer;
}

.nav-right button:hover {
  background: #334155;
  color: #e2e8f0;
}

main {
  min-height: calc(100vh - 56px);
}
</style>
