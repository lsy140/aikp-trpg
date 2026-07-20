<template>
  <div class="home">
    <h2>欢迎回来，{{ user?.nickname }}</h2>
    <p class="desc">AI-KP TRPG 平台 —— 你的 AI 守秘人已就绪。</p>
    <div class="cards">
      <div class="card">
        <h3>🎲 开始游戏</h3>
        <p>创建或加入房间，与 AI-KP 一起探索未知的恐怖世界。</p>
      </div>
      <div class="card">
        <h3>📋 角色卡</h3>
        <p>创建和管理你的 COC 调查员角色卡。</p>
      </div>
      <div class="card">
        <h3>📖 模组工坊</h3>
        <p>浏览和创作跑团模组。</p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { useAuthStore } from '../stores/auth'
import { computed } from 'vue'

const auth = useAuthStore()
const user = computed(() => auth.user)
</script>

<style scoped>
.home {
  max-width: 960px;
  margin: 0 auto;
  padding: 2rem;
}

h2 {
  font-size: 1.5rem;
  margin: 0 0 0.5rem;
}

.desc {
  color: #94a3b8;
  margin: 0 0 2rem;
}

.cards {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 1rem;
}

.card {
  background: #1e293b;
  border-radius: 12px;
  padding: 1.5rem;
  border: 1px solid #334155;
}

.card h3 {
  margin: 0 0 0.5rem;
  font-size: 1.125rem;
}

.card p {
  margin: 0;
  color: #94a3b8;
  font-size: 0.875rem;
}
</style>
