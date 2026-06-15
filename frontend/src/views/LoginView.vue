<script setup lang="ts">
import { LockKeyhole, LogIn, UserRound } from 'lucide-vue-next'
import { ElMessage } from 'element-plus'
import { ref } from 'vue'
import { useRouter } from 'vue-router'

import { ApiClient } from '@/api/client'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const auth = useAuthStore()
const api = new ApiClient(() => null)

const username = ref('admin')
const password = ref('admin123456')
const loading = ref(false)

async function login() {
  loading.value = true
  try {
    auth.setSession(await api.login(username.value, password.value))
    await router.push({ name: 'workspace' })
  } catch (error) {
    ElMessage.error(error instanceof Error ? error.message : '登录失败')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <main class="login-screen">
    <section class="login-panel">
      <div class="login-brand">
        <span class="brand-mark">R</span>
        <div>
          <h1>RAG Q&A</h1>
          <p>公共知识库</p>
        </div>
      </div>

      <el-form class="login-form" label-position="top" @submit.prevent="login">
        <el-form-item label="账号">
          <el-input v-model="username" :prefix-icon="UserRound" autofocus />
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="password" :prefix-icon="LockKeyhole" type="password" show-password />
        </el-form-item>
        <el-button type="primary" :icon="LogIn" :loading="loading" class="full-button" @click="login">
          登录
        </el-button>
      </el-form>
    </section>
  </main>
</template>
