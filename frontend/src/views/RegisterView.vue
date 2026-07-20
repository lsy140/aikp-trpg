<template>
  <div class="auth-page">
    <form class="auth-form" @submit.prevent="handleSubmit">
      <h1>AI-KP TRPG</h1>
      <p class="subtitle">创建新账号</p>

      <div v-if="error" class="alert error">{{ error }}</div>
      <div v-if="success" class="alert success">{{ success }}</div>

      <label>
        <span>昵称</span>
        <input v-model="form.nickname" type="text" required maxlength="64" placeholder="你的调查员名字" />
      </label>

      <label>
        <span>邮箱</span>
        <input v-model="form.email" type="email" required placeholder="player@example.com" />
      </label>

      <label>
        <span>密码</span>
        <input v-model="form.password" type="password" required minlength="6" placeholder="至少 6 位" />
      </label>

      <button type="submit" :disabled="loading">
        {{ loading ? '注册中...' : '注册' }}
      </button>

      <p class="switch">
        已有账号？<router-link to="/login">登录</router-link>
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

const form = reactive({ email: '', password: '', nickname: '' })
const loading = ref(false)
const error = ref('')
const success = ref('')

async function handleSubmit() {
  error.value = ''
  success.value = ''
  loading.value = true
  try {
    await auth.register(form)
    success.value = '注册成功！正在跳转...'
    setTimeout(() => router.push('/login'), 1200)
  } catch (e) {
    error.value = e.response?.data?.msg || '注册失败'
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

.alert.success {
  background: #14532d;
  color: #86efac;
  border: 1px solid #166534;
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
