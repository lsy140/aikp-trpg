<template>
  <div class="profile">
    <h2>个人中心</h2>

    <div class="info-card" v-if="user">
      <div class="avatar">{{ user.nickname?.[0] }}</div>
      <dl>
        <dt>昵称</dt>
        <dd>{{ user.nickname }}</dd>
        <dt>邮箱</dt>
        <dd>{{ user.email }}</dd>
        <dt>注册时间</dt>
        <dd>{{ new Date(user.created_at).toLocaleDateString() }}</dd>
      </dl>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
const user = computed(() => auth.user)
</script>

<style scoped>
.profile {
  max-width: 640px;
  margin: 0 auto;
  padding: 2rem;
}

h2 {
  font-size: 1.5rem;
  margin: 0 0 1.5rem;
}

.info-card {
  display: flex;
  gap: 1.5rem;
  align-items: flex-start;
  background: #1e293b;
  border: 1px solid #334155;
  border-radius: 12px;
  padding: 1.5rem;
}

.avatar {
  width: 64px;
  height: 64px;
  border-radius: 50%;
  background: #6366f1;
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.5rem;
  flex-shrink: 0;
}

dl {
  margin: 0;
  display: grid;
  grid-template-columns: auto 1fr;
  gap: 0.5rem 1rem;
}

dt {
  color: #94a3b8;
  font-size: 0.875rem;
}

dd {
  margin: 0;
  font-size: 0.9375rem;
}
</style>
