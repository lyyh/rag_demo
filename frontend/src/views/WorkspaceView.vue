<script setup lang="ts">
import { Check, MessageSquarePlus, RefreshCw, Send, Sparkles } from 'lucide-vue-next'
import { ElMessage } from 'element-plus'
import { computed, onMounted, ref, watch } from 'vue'

import { useApi } from '@/api/useApi'
import type { Conversation, ConversationMessage, Project, QAPair, Source } from '@shared/types'

const api = useApi()

const projects = ref<Project[]>([])
const conversations = ref<Conversation[]>([])
const messages = ref<ConversationMessage[]>([])
const sources = ref<Source[]>([])
const selectedProjectID = ref('')
const selectedConversationID = ref('')
const selectedMessageIDs = ref<string[]>([])
const question = ref('')
const draft = ref<QAPair>({ question: '', answer: '' })
const loading = ref(false)
const asking = ref(false)
const drafting = ref(false)
const submitting = ref(false)

const selectedProject = computed(() => projects.value.find((item) => item.id === selectedProjectID.value))
const selectedConversation = computed(() => conversations.value.find((item) => item.id === selectedConversationID.value))
const canAsk = computed(() => selectedProjectID.value && selectedConversationID.value && question.value.trim())
const canDraft = computed(() => selectedProjectID.value && selectedConversationID.value && selectedMessageIDs.value.length > 0)
const canSubmit = computed(() => selectedProjectID.value && selectedConversationID.value && draft.value.question.trim() && draft.value.answer.trim())

onMounted(loadProjects)

watch(selectedProjectID, async (projectID) => {
  conversations.value = []
  messages.value = []
  selectedConversationID.value = ''
  selectedMessageIDs.value = []
  sources.value = []
  if (projectID) {
    await loadConversations()
  }
})

watch(selectedConversationID, async (conversationID) => {
  messages.value = []
  selectedMessageIDs.value = []
  sources.value = []
  if (conversationID) {
    await loadMessages()
  }
})

async function loadProjects() {
  loading.value = true
  try {
    projects.value = await api.listProjects()
    if (!selectedProjectID.value && projects.value[0]) {
      selectedProjectID.value = projects.value[0].id
    }
  } catch (error) {
    ElMessage.error(readError(error, '加载项目失败'))
  } finally {
    loading.value = false
  }
}

async function loadConversations() {
  if (!selectedProjectID.value) return
  conversations.value = await api.listConversations(selectedProjectID.value)
  if (!selectedConversationID.value && conversations.value[0]) {
    selectedConversationID.value = conversations.value[0].id
  }
}

async function createConversation() {
  if (!selectedProjectID.value) return
  try {
    const conversation = await api.createConversation(selectedProjectID.value, `${selectedProject.value?.name ?? '项目'}对话`)
    conversations.value.unshift(conversation)
    selectedConversationID.value = conversation.id
  } catch (error) {
    ElMessage.error(readError(error, '创建对话失败'))
  }
}

async function loadMessages() {
  if (!selectedProjectID.value || !selectedConversationID.value) return
  messages.value = await api.listMessages(selectedProjectID.value, selectedConversationID.value)
}

async function ask() {
  if (!canAsk.value) return
  asking.value = true
  const content = question.value.trim()
  question.value = ''
  try {
    const response = await api.askQuestion(selectedProjectID.value, selectedConversationID.value, content)
    messages.value.push(response.question, response.answer)
    sources.value = response.sources
  } catch (error) {
    question.value = content
    ElMessage.error(readError(error, '问答失败'))
  } finally {
    asking.value = false
  }
}

async function draftQAPair() {
  if (!canDraft.value) return
  drafting.value = true
  try {
    draft.value = await api.draftCrystallization(selectedProjectID.value, selectedConversationID.value, selectedMessageIDs.value)
  } catch (error) {
    ElMessage.error(readError(error, '生成 Q&A 失败'))
  } finally {
    drafting.value = false
  }
}

async function submitReviewItem() {
  if (!canSubmit.value) return
  submitting.value = true
  try {
    await api.submitReviewItem(selectedProjectID.value, selectedConversationID.value, draft.value)
    ElMessage.success('已提交审核')
    selectedMessageIDs.value = []
    draft.value = { question: '', answer: '' }
  } catch (error) {
    ElMessage.error(readError(error, '提交审核失败'))
  } finally {
    submitting.value = false
  }
}

function readError(error: unknown, fallback: string) {
  return error instanceof Error ? error.message : fallback
}
</script>

<template>
  <section class="page-grid workspace-grid">
    <aside class="panel sidebar-panel">
      <div class="panel-header">
        <div>
          <h2>项目</h2>
          <p>{{ selectedProject?.name || '未选择' }}</p>
        </div>
        <el-tooltip content="刷新" placement="bottom">
          <el-button :icon="RefreshCw" circle :loading="loading" @click="loadProjects" />
        </el-tooltip>
      </div>

      <el-select v-model="selectedProjectID" class="full-width" placeholder="项目">
        <el-option v-for="project in projects" :key="project.id" :label="project.name" :value="project.id" />
      </el-select>

      <div class="panel-header compact">
        <h2>对话记录</h2>
        <el-button type="primary" :icon="MessageSquarePlus" @click="createConversation">新建</el-button>
      </div>

      <el-scrollbar class="conversation-list">
        <button
          v-for="conversation in conversations"
          :key="conversation.id"
          class="conversation-row"
          :class="{ active: conversation.id === selectedConversationID }"
          @click="selectedConversationID = conversation.id"
        >
          <strong>{{ conversation.title }}</strong>
          <span>{{ new Date(conversation.updated_at).toLocaleString() }}</span>
        </button>
      </el-scrollbar>
    </aside>

    <main class="panel chat-panel">
      <div class="panel-header">
        <div>
          <h2>{{ selectedConversation?.title || '对话' }}</h2>
          <p>{{ selectedProject?.name || '项目' }}</p>
        </div>
      </div>

      <el-scrollbar class="message-list">
        <el-empty v-if="messages.length === 0" description="暂无对话" />
        <div v-for="message in messages" :key="message.id" class="message-row" :class="message.role">
          <el-checkbox v-model="selectedMessageIDs" :label="message.id" />
          <div class="message-bubble">
            <span>{{ message.role === 'operator' ? '运营人员' : '助手' }}</span>
            <p>{{ message.content }}</p>
          </div>
        </div>
      </el-scrollbar>

      <div class="ask-bar">
        <el-input
          v-model="question"
          type="textarea"
          :autosize="{ minRows: 2, maxRows: 5 }"
          placeholder="输入问题"
          @keydown.meta.enter.prevent="ask"
          @keydown.ctrl.enter.prevent="ask"
        />
        <el-button type="primary" :icon="Send" :loading="asking" :disabled="!canAsk" @click="ask">发送</el-button>
      </div>
    </main>

    <aside class="panel crystallization-panel">
      <div class="panel-header">
        <div>
          <h2>对话沉淀</h2>
          <p>{{ selectedMessageIDs.length }} 条消息</p>
        </div>
        <el-button :icon="Sparkles" :loading="drafting" :disabled="!canDraft" @click="draftQAPair">生成</el-button>
      </div>

      <el-form label-position="top" class="qa-form">
        <el-form-item label="问题">
          <el-input v-model="draft.question" type="textarea" :autosize="{ minRows: 3, maxRows: 6 }" />
        </el-form-item>
        <el-form-item label="答案">
          <el-input v-model="draft.answer" type="textarea" :autosize="{ minRows: 6, maxRows: 12 }" />
        </el-form-item>
        <el-button type="primary" :icon="Check" :loading="submitting" :disabled="!canSubmit" class="full-button" @click="submitReviewItem">
          提交审核
        </el-button>
      </el-form>

      <div class="source-block">
        <h2>来源</h2>
        <el-scrollbar class="source-list">
          <el-empty v-if="sources.length === 0" description="暂无来源" />
          <article v-for="source in sources" :key="source.id" class="source-item">
            <header>
              <el-tag size="small" effect="plain">{{ source.type }}</el-tag>
              <span>{{ source.distance.toFixed(3) }}</span>
            </header>
            <strong>{{ source.title }}</strong>
            <p>{{ source.content }}</p>
          </article>
        </el-scrollbar>
      </div>
    </aside>
  </section>
</template>
