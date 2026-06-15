<script setup lang="ts">
import { LogOut, Shield, UserRound } from 'lucide-vue-next'
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const route = useRoute()
const router = useRouter()

const isLogin = computed(() => route.name === 'login')

function logout() {
  auth.logout()
  router.push({ name: 'login' })
}
</script>

<template>
  <router-view v-if="isLogin" />

  <el-container v-else class="app-shell">
    <el-aside width="232px" class="app-rail">
      <div class="brand">
        <span class="brand-mark">R</span>
        <div>
          <strong>RAG Q&A</strong>
          <small>公共知识库</small>
        </div>
      </div>

      <el-menu router :default-active="route.path" class="rail-menu">
        <el-menu-item index="/workspace">
          <el-icon><UserRound :size="18" /></el-icon>
          <span>对话</span>
        </el-menu-item>
        <el-menu-item v-if="auth.isAdmin" index="/admin">
          <el-icon><Shield :size="18" /></el-icon>
          <span>管理</span>
        </el-menu-item>
      </el-menu>

      <div class="rail-account">
        <span>{{ auth.user?.username }}</span>
        <el-tag size="small" effect="plain">{{ auth.user?.role }}</el-tag>
        <el-tooltip content="退出登录" placement="right">
          <el-button :icon="LogOut" circle @click="logout" />
        </el-tooltip>
      </div>
    </el-aside>

    <el-main class="app-main">
      <router-view />
    </el-main>
  </el-container>
</template>
