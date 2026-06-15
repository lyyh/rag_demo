<script setup lang="ts">
import { Check, FolderPlus, RefreshCw, Upload, UserPlus, X } from 'lucide-vue-next'
import { ElMessage, ElMessageBox, type UploadFile } from 'element-plus'
import { computed, onMounted, reactive, ref, watch } from 'vue'

import { useApi } from '@/api/useApi'
import type { KnowledgeEntry, Project, ReviewItem, ReviewStatus, User } from '@shared/types'

const api = useApi()

const projects = ref<Project[]>([])
const users = ref<User[]>([])
const reviewItems = ref<ReviewItem[]>([])
const knowledgeEntries = ref<KnowledgeEntry[]>([])
const selectedProjectID = ref('')
const selectedFile = ref<File | null>(null)
const reviewStatus = ref<ReviewStatus>('pending')
const loading = ref(false)
const uploadLoading = ref(false)

const projectForm = reactive({ name: '' })
const userForm = reactive({
  username: '',
  password: '',
  role: 'operator' as 'admin' | 'operator',
  project_id: ''
})

const selectedProject = computed(() => projects.value.find((project) => project.id === selectedProjectID.value))
const operatorProjects = computed(() => projects.value.map((project) => ({ label: project.name, value: project.id })))

onMounted(refreshAll)

watch(selectedProjectID, async (projectID) => {
  knowledgeEntries.value = []
  if (projectID) {
    await loadKnowledgeEntries()
  }
})

async function refreshAll() {
  loading.value = true
  try {
    const [projectList, userList, reviews] = await Promise.all([
      api.listProjects(),
      api.listUsers(),
      api.listReviewItems(reviewStatus.value)
    ])
    projects.value = projectList
    users.value = userList
    reviewItems.value = reviews
    if (!selectedProjectID.value && projectList[0]) {
      selectedProjectID.value = projectList[0].id
    } else if (selectedProjectID.value) {
      await loadKnowledgeEntries()
    }
  } catch (error) {
    ElMessage.error(readError(error, '加载管理数据失败'))
  } finally {
    loading.value = false
  }
}

async function createProject() {
  const name = projectForm.name.trim()
  if (!name) return
  try {
    const project = await api.createProject(name)
    projects.value.unshift(project)
    selectedProjectID.value = project.id
    projectForm.name = ''
    ElMessage.success('项目已创建')
  } catch (error) {
    ElMessage.error(readError(error, '创建项目失败'))
  }
}

async function createUser() {
  if (!userForm.username.trim() || !userForm.password.trim()) return
  const projectID = userForm.role === 'operator' ? userForm.project_id : null
  if (userForm.role === 'operator' && !projectID) {
    ElMessage.warning('请选择项目')
    return
  }

  try {
    const user = await api.createUser({
      username: userForm.username.trim(),
      password: userForm.password,
      role: userForm.role,
      project_id: projectID
    })
    users.value.unshift(user)
    userForm.username = ''
    userForm.password = ''
    ElMessage.success('账号已创建')
  } catch (error) {
    ElMessage.error(readError(error, '创建账号失败'))
  }
}

function onFileChange(file: UploadFile) {
  selectedFile.value = file.raw ?? null
}

async function uploadDocument() {
  if (!selectedProjectID.value || !selectedFile.value) return
  uploadLoading.value = true
  try {
    const response = await api.uploadDocument(selectedProjectID.value, selectedFile.value)
    selectedFile.value = null
    ElMessage.success(`已生成 ${response.chunk_count} 个文档块`)
  } catch (error) {
    ElMessage.error(readError(error, '上传文档失败'))
  } finally {
    uploadLoading.value = false
  }
}

async function loadReviewItems() {
  reviewItems.value = await api.listReviewItems(reviewStatus.value)
}

async function loadKnowledgeEntries() {
  if (!selectedProjectID.value) return
  knowledgeEntries.value = await api.listKnowledgeEntries(selectedProjectID.value)
}

async function approve(item: ReviewItem) {
  try {
    await api.approveReviewItem(item.id)
    ElMessage.success('已通过')
    await Promise.all([loadReviewItems(), selectedProjectID.value === item.project_id ? loadKnowledgeEntries() : Promise.resolve()])
  } catch (error) {
    ElMessage.error(readError(error, '审核失败'))
  }
}

async function reject(item: ReviewItem) {
  try {
    const reason = await ElMessageBox.prompt('打回原因', '审核', {
      confirmButtonText: '打回',
      cancelButtonText: '取消',
      inputType: 'textarea'
    })
    await api.rejectReviewItem(item.id, reason.value)
    ElMessage.success('已打回')
    await loadReviewItems()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error(readError(error, '打回失败'))
    }
  }
}

function userProjectName(projectID?: string | null) {
  return projects.value.find((project) => project.id === projectID)?.name ?? '-'
}

function readError(error: unknown, fallback: string) {
  return error instanceof Error ? error.message : fallback
}
</script>

<template>
  <section class="admin-grid">
    <div class="panel admin-create-panel">
      <div class="panel-header">
        <div>
          <h2>项目</h2>
          <p>{{ projects.length }} 个</p>
        </div>
        <el-tooltip content="刷新" placement="bottom">
          <el-button :icon="RefreshCw" circle :loading="loading" @click="refreshAll" />
        </el-tooltip>
      </div>

      <el-form label-position="top" @submit.prevent="createProject">
        <el-form-item label="项目名称">
          <el-input v-model="projectForm.name" />
        </el-form-item>
        <el-button type="primary" :icon="FolderPlus" class="full-button" @click="createProject">创建项目</el-button>
      </el-form>

      <el-divider />

      <el-form label-position="top" @submit.prevent="createUser">
        <el-form-item label="账号">
          <el-input v-model="userForm.username" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="userForm.password" type="password" show-password />
        </el-form-item>
        <el-form-item label="角色">
          <el-segmented v-model="userForm.role" :options="['operator', 'admin']" />
        </el-form-item>
        <el-form-item label="绑定项目">
          <el-select v-model="userForm.project_id" :disabled="userForm.role === 'admin'" class="full-width">
            <el-option v-for="project in operatorProjects" :key="project.value" :label="project.label" :value="project.value" />
          </el-select>
        </el-form-item>
        <el-button type="primary" :icon="UserPlus" class="full-button" @click="createUser">创建账号</el-button>
      </el-form>
    </div>

    <div class="panel admin-upload-panel">
      <div class="panel-header">
        <div>
          <h2>Markdown 文档</h2>
          <p>{{ selectedProject?.name || '未选择' }}</p>
        </div>
      </div>

      <el-select v-model="selectedProjectID" class="full-width" placeholder="项目">
        <el-option v-for="project in projects" :key="project.id" :label="project.name" :value="project.id" />
      </el-select>

      <el-upload
        class="upload-box"
        drag
        accept=".md,.markdown"
        :auto-upload="false"
        :limit="1"
        :on-change="onFileChange"
      >
        <el-icon class="upload-icon"><Upload :size="28" /></el-icon>
        <div>选择 Markdown 文件</div>
      </el-upload>

      <el-button type="primary" :icon="Upload" :loading="uploadLoading" :disabled="!selectedProjectID || !selectedFile" class="full-button" @click="uploadDocument">
        上传
      </el-button>

      <el-divider />

      <h2 class="section-title">知识条目</h2>
      <el-scrollbar class="knowledge-list">
        <el-empty v-if="knowledgeEntries.length === 0" description="暂无知识条目" />
        <article v-for="entry in knowledgeEntries" :key="entry.id" class="knowledge-item">
          <strong>{{ entry.question }}</strong>
          <p>{{ entry.answer }}</p>
        </article>
      </el-scrollbar>
    </div>

    <div class="panel admin-table-panel">
      <div class="panel-header">
        <div>
          <h2>账号</h2>
          <p>{{ users.length }} 个</p>
        </div>
      </div>

      <el-table :data="users" height="240">
        <el-table-column prop="username" label="账号" min-width="140" />
        <el-table-column prop="role" label="角色" width="110" />
        <el-table-column label="项目" min-width="160">
          <template #default="{ row }">
            {{ userProjectName(row.project_id) }}
          </template>
        </el-table-column>
      </el-table>

      <el-divider />

      <div class="panel-header compact">
        <div>
          <h2>审核队列</h2>
          <p>{{ reviewItems.length }} 条</p>
        </div>
        <el-segmented v-model="reviewStatus" :options="['pending', 'approved', 'rejected']" @change="loadReviewItems" />
      </div>

      <el-table :data="reviewItems" height="420">
        <el-table-column prop="question" label="问题" min-width="220" show-overflow-tooltip />
        <el-table-column prop="answer" label="答案" min-width="300" show-overflow-tooltip />
        <el-table-column prop="status" label="状态" width="110" />
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button-group v-if="row.status === 'pending'">
              <el-tooltip content="通过" placement="top">
                <el-button :icon="Check" type="success" @click="approve(row)" />
              </el-tooltip>
              <el-tooltip content="打回" placement="top">
                <el-button :icon="X" type="danger" @click="reject(row)" />
              </el-tooltip>
            </el-button-group>
          </template>
        </el-table-column>
      </el-table>
    </div>
  </section>
</template>
