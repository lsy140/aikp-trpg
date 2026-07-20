<template>
  <div class="auth-page">
    <form class="auth-form" @submit.prevent="handleSubmit">
      <h1>AI-KP TRPG</h1>
      <p class="subtitle">登录你的账号</p>

      <div v-if="error" class="alert error">{{ error }}</div>

      <label>
        <span>邮箱</span>
        <input v-model="form.email" type="email" required placeholder="player@example.com" />
      </label>

      <label>
        <span>密码</span>
        <input v-model="form.password" type="password" required minlength="6" placeholder="至少 6 位" />
      </label>

      <button type="submit" :disabled="loading">
        {{ loading ? '登录中...' : '登录' }}
      </button>

      <p class="switch">
        还没有账号？<router-link to="/register">注册</router-link>
      </p>
    </form>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const router = useRouter()
const auth = useAuthStore()

const form = reactive({ email: '', password: '' })
const loading = ref(false)
const error = ref('')

async function handleSubmit() {
  error.value = ''
  loading.value = true
  try {
    await auth.login(form)
    router.push('/')
  } catch (e) {
    error.value = e.response?.data?.msg || '登录失败'
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.auth-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #0f172a;
}

.auth-form {
  width: 100%;
  max-width: 400px;
  padding: 2rem;
  background: #1e293b;
  border-radius: 12px;
  color: #e2e8f0;
}

h1 {
  text-align: center;
  margin: 0 0 0.25rem;
  font-size: 1.5rem;
}

.subtitle {
  text-align: center;
  color: #94a3b8;
  margin: 0 0 1.5rem;
}

label {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  margin-bottom: 1rem;
}

label span {
  font-size: 0.875rem;
  color: #94a3b8;
}

input {
  padding: 0.625rem 0.75rem;
  border: 1px solid #334155;
  border-radius: 8px;
  background: #0f172a;
  color: #e2e8f0;
  font-size: 0.9375rem;
}

input:focus {
  outline: none;
  border-color: #6366f1;
}

button {
  width: 100%;
  padding: 0.75rem;
  border: none;
  border-radius: 8px;
  background: #6366f1;
  color: #fff;
  font-size: 1rem;
  cursor: pointer;
  margin-top: 0.5rem;
}

button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

button:hover:not(:disabled) {
  background: #4f46e5;
}

.alert {
  padding: 0.5rem 0.75rem;
  border-radius: 8px;
  margin-bottom: 1rem;
  font-size: 0.875rem;
}

.alert.error {
  background: #7f1d1d;
  color: #fca5a5;
  border: 1px solid #991b1b;
}

.switch {
  text-align: center;
  margin-top: 1.25rem;
  color: #94a3b8;
  font-size: 0.875rem;
}

.switch a {
  color: #818cf8;
}
</style>
