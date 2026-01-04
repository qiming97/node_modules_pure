<script lang="ts" setup>
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { SelectDirectory, ScanDirectories, DeleteNodeModules, LoadScanPaths, SaveScanPaths, GetLanguage, SetLanguage, StopScan, OpenInExplorer, OpenURL } from '../wailsjs/go/main/App'
import { EventsOn, EventsOff } from '../wailsjs/runtime/runtime'

// 多语言定义
const i18n = {
  zh: {
    title: 'Node Modules 清理',
    scanPaths: '扫描路径',
    addPathHint: '点击 + 添加目录',
    startScan: '开始扫描',
    scanning: '扫描中',
    stopScan: '停止',
    stopped: '已停止',
    filter: '筛选',
    olderThan: '超过',
    days: '天',
    select: '选中',
    matchCount: '符合',
    items: '个',
    total: '共',
    showMatchOnly: '仅显示符合条件',
    selected: '个选中',
    cancel: '取消',
    delete: '删除',
    deleting: '删除中...',
    project: '项目名',
    folderName: '文件夹',
    daysCol: '天数',
    modifiedTime: '修改时间',
    size: '大小',
    actions: '操作',
    openFolder: '打开',
    emptyHint: '添加路径后点击扫描',
    found: '已发现',
    totalSize: '总大小',
    projects: '项目',
    confirmDelete: '确定要删除 {count} 个 node_modules？\n\n此操作不可恢复！',
    confirmDeleteSingle: '确定要删除这个 node_modules？\n\n此操作不可恢复！',
    deleteProgress: '正在删除',
    deleteSuccess: '删除成功！释放了 {size} 空间',
    deleteError: '删除出错',
    deleteFailed: '部分删除失败',
    language: '语言',
    settings: '设置',
    donate: '支持作者',
    donateTitle: '支持作者 ❤️',
    wechatPay: '微信支付',
    copyAddress: '复制地址',
    copied: '已复制！',
    close: '关闭',
    contact: '联系开发者'
  },
  en: {
    title: 'Node Modules Cleaner',
    scanPaths: 'Scan Paths',
    addPathHint: 'Click + to add directory',
    startScan: 'Start Scan',
    scanning: 'Scanning',
    stopScan: 'Stop',
    stopped: 'Stopped',
    filter: 'Filter',
    olderThan: 'Older than',
    days: 'days',
    select: 'Select',
    matchCount: 'Match',
    items: '',
    total: 'Total',
    showMatchOnly: 'Show matched only',
    selected: 'selected',
    cancel: 'Cancel',
    delete: 'Delete',
    deleting: 'Deleting...',
    project: 'Project',
    folderName: 'Folder',
    daysCol: 'Days',
    modifiedTime: 'Modified',
    size: 'Size',
    actions: 'Actions',
    openFolder: 'Open',
    emptyHint: 'Add paths and click scan',
    found: 'Found',
    totalSize: 'Total Size',
    projects: 'projects',
    confirmDelete: 'Delete {count} node_modules?\n\nThis cannot be undone!',
    confirmDeleteSingle: 'Delete this node_modules?\n\nThis cannot be undone!',
    deleteProgress: 'Deleting',
    deleteSuccess: 'Deleted! Freed {size}',
    deleteError: 'Delete error',
    deleteFailed: 'Some deletions failed',
    language: 'Language',
    settings: 'Settings',
    donate: 'Donate',
    donateTitle: 'Support ❤️',
    wechatPay: 'WeChat Pay',
    copyAddress: 'Copy',
    copied: 'Copied!',
    close: 'Close',
    contact: 'Contact'
  }
}

type Lang = 'zh' | 'en'

interface NodeProject {
  name: string
  folderName: string
  path: string
  nodeModulesPath: string
  lastModified: number
  lastModifiedStr: string
  daysAgo: number
  size: number
  sizeStr: string
}

type SortField = 'days' | 'size' | 'name'
type SortOrder = 'asc' | 'desc'

interface ScanResult {
  projects: NodeProject[]
  total: number
  totalSize: number
  totalSizeStr: string
  cancelled: boolean
}

interface ScanProgress {
  currentPath: string
  foundCount: number
  currentSize: number
  currentSizeStr: string
  isComplete: boolean
  isCancelled: boolean
}

// 状态
const currentLang = ref<Lang>('en')
const scanPaths = ref<string[]>([])
const projects = ref<NodeProject[]>([])
const selectedProjects = ref<Set<string>>(new Set())
const isScanning = ref(false)
const isDeleting = ref(false)
const isStopping = ref(false)
const totalSize = ref('')
const filterDays = ref<number>(30)
const showFilterOnly = ref(false)
const showSettings = ref(false)
const showDonate = ref(false)
const copied = ref(false)
const sortField = ref<SortField>('days')
const sortOrder = ref<SortOrder>('desc')

const USDT_ADDRESS = 'TEKdbHeQez6ry5MbjHz7S6tAFTuLCJTVGp'
const TELEGRAM_ID = 'john523100'

// 删除进度状态
const deleteProgress = ref({
  current: 0,
  total: 0,
  currentPath: ''
})

// 确认弹窗状态
const confirmDialog = ref({
  show: false,
  message: '',
  onConfirm: () => {}
})

function showConfirm(message: string, onConfirm: () => void) {
  confirmDialog.value = { show: true, message, onConfirm }
}

function handleConfirm() {
  confirmDialog.value.onConfirm()
  confirmDialog.value.show = false
}

function handleCancel() {
  confirmDialog.value.show = false
}

// 通知状态
const notification = ref({
  show: false,
  type: 'success' as 'success' | 'error',
  message: ''
})

function showNotification(type: 'success' | 'error', message: string) {
  notification.value = { show: true, type, message }
  setTimeout(() => { notification.value.show = false }, 4000)
}

// 进度状态
const scanProgress = ref<ScanProgress>({
  currentPath: '',
  foundCount: 0,
  currentSize: 0,
  currentSizeStr: '0 B',
  isComplete: false,
  isCancelled: false
})

// 当前语言文本
const t = computed(() => i18n[currentLang.value])

// 监听路径变化，自动保存
watch(scanPaths, (paths) => {
  SaveScanPaths(paths)
}, { deep: true })

// 计算属性
const displayProjects = computed(() => {
  let result = [...projects.value]
  
  // 过滤
  if (showFilterOnly.value) {
    result = result.filter(p => p.daysAgo >= filterDays.value)
  }
  
  // 排序
  result.sort((a, b) => {
    let cmp = 0
    switch (sortField.value) {
      case 'size':
        cmp = a.size - b.size
        break
      case 'days':
        cmp = a.daysAgo - b.daysAgo
        break
      case 'name':
        cmp = a.name.localeCompare(b.name)
        break
    }
    return sortOrder.value === 'asc' ? cmp : -cmp
  })
  
  return result
})

const filteredCount = computed(() => {
  return projects.value.filter(p => p.daysAgo >= filterDays.value).length
})

const filteredSize = computed(() => {
  const size = projects.value
    .filter(p => p.daysAgo >= filterDays.value)
    .reduce((sum, p) => sum + p.size, 0)
  return formatSize(size)
})

const selectedCount = computed(() => selectedProjects.value.size)

const selectedSize = computed(() => {
  const size = projects.value
    .filter(p => selectedProjects.value.has(p.nodeModulesPath))
    .reduce((sum, p) => sum + p.size, 0)
  return formatSize(size)
})

const isAllSelected = computed(() => {
  return displayProjects.value.length > 0 && 
    displayProjects.value.every(p => selectedProjects.value.has(p.nodeModulesPath))
})

// 方法
async function switchLanguage(lang: Lang) {
  currentLang.value = lang
  await SetLanguage(lang)
  showSettings.value = false
}

async function addPath() {
  try {
    const path = await SelectDirectory()
    if (path && !scanPaths.value.includes(path)) {
      scanPaths.value.push(path)
    }
  } catch (err) {
    console.error(err)
  }
}

function removePath(index: number) {
  scanPaths.value.splice(index, 1)
}

async function scan() {
  if (scanPaths.value.length === 0) return

  isScanning.value = true
  isStopping.value = false
  selectedProjects.value.clear()
  projects.value = []
  scanProgress.value = { currentPath: '', foundCount: 0, currentSize: 0, currentSizeStr: '0 B', isComplete: false, isCancelled: false }

  try {
    const result: ScanResult = await ScanDirectories(scanPaths.value)
    projects.value = result.projects || []
    totalSize.value = result.totalSizeStr
  } catch (err) {
    console.error(err)
    projects.value = []
  } finally {
    isScanning.value = false
    isStopping.value = false
  }
}

async function stopScan() {
  isStopping.value = true
  await StopScan()
}

function toggleSelect(project: NodeProject) {
  if (selectedProjects.value.has(project.nodeModulesPath)) {
    selectedProjects.value.delete(project.nodeModulesPath)
  } else {
    selectedProjects.value.add(project.nodeModulesPath)
  }
  selectedProjects.value = new Set(selectedProjects.value)
}

function toggleSelectAll() {
  if (isAllSelected.value) {
    displayProjects.value.forEach(p => selectedProjects.value.delete(p.nodeModulesPath))
  } else {
    displayProjects.value.forEach(p => selectedProjects.value.add(p.nodeModulesPath))
  }
  selectedProjects.value = new Set(selectedProjects.value)
}

function selectByDays() {
  projects.value.forEach(p => {
    if (p.daysAgo >= filterDays.value) {
      selectedProjects.value.add(p.nodeModulesPath)
    }
  })
  selectedProjects.value = new Set(selectedProjects.value)
}

function deleteSelected() {
  if (selectedProjects.value.size === 0) return

  const count = selectedProjects.value.size
  const msg = t.value.confirmDelete.replace('{count}', String(count))
  
  showConfirm(msg, async () => {
    isDeleting.value = true
    deleteProgress.value = { current: 0, total: count, currentPath: '' }

    try {
      const paths = Array.from(selectedProjects.value)
      const result = await DeleteNodeModules(paths)
      
      if (result.success) {
        projects.value = projects.value.filter(p => !selectedProjects.value.has(p.nodeModulesPath))
        selectedProjects.value.clear()
        selectedProjects.value = new Set(selectedProjects.value)
        totalSize.value = formatSize(projects.value.reduce((sum, p) => sum + p.size, 0))
        showNotification('success', t.value.deleteSuccess.replace('{size}', result.freedSizeStr))
      } else {
        // 部分成功，也要更新列表
        projects.value = projects.value.filter(p => !selectedProjects.value.has(p.nodeModulesPath))
        selectedProjects.value.clear()
        selectedProjects.value = new Set(selectedProjects.value)
        totalSize.value = formatSize(projects.value.reduce((sum, p) => sum + p.size, 0))
        showNotification('error', `${t.value.deleteFailed}: ${result.message}`)
      }
    } catch (err) {
      console.error(err)
      showNotification('error', `${t.value.deleteError}: ${err}`)
    } finally {
      isDeleting.value = false
      deleteProgress.value = { current: 0, total: 0, currentPath: '' }
    }
  })
}

function deleteSingle(project: NodeProject) {
  showConfirm(t.value.confirmDeleteSingle, async () => {
    isDeleting.value = true
    deleteProgress.value = { current: 0, total: 1, currentPath: project.path }

    try {
      const result = await DeleteNodeModules([project.nodeModulesPath])
      if (result.success) {
        projects.value = projects.value.filter(p => p.nodeModulesPath !== project.nodeModulesPath)
        selectedProjects.value.delete(project.nodeModulesPath)
        selectedProjects.value = new Set(selectedProjects.value)
        totalSize.value = formatSize(projects.value.reduce((sum, p) => sum + p.size, 0))
        showNotification('success', t.value.deleteSuccess.replace('{size}', result.freedSizeStr))
      } else {
        showNotification('error', `${t.value.deleteFailed}: ${result.message}`)
      }
    } catch (err) {
      console.error(err)
      showNotification('error', `${t.value.deleteError}: ${err}`)
    } finally {
      isDeleting.value = false
      deleteProgress.value = { current: 0, total: 0, currentPath: '' }
    }
  })
}

async function openFolder(path: string) {
  try {
    await OpenInExplorer(path)
  } catch (err) {
    console.error(err)
  }
}

async function copyUSDT() {
  try {
    await navigator.clipboard.writeText(USDT_ADDRESS)
    copied.value = true
    setTimeout(() => { copied.value = false }, 2000)
  } catch (err) {
    console.error(err)
  }
}

function toggleSort(field: SortField) {
  if (sortField.value === field) {
    sortOrder.value = sortOrder.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortField.value = field
    sortOrder.value = 'desc'
  }
}

function formatSize(bytes: number): string {
  const KB = 1024, MB = KB * 1024, GB = MB * 1024
  if (bytes >= GB) return `${(bytes / GB).toFixed(1)} GB`
  if (bytes >= MB) return `${(bytes / MB).toFixed(1)} MB`
  if (bytes >= KB) return `${(bytes / KB).toFixed(1)} KB`
  return `${bytes} B`
}

function getDaysClass(days: number): string {
  if (days >= 180) return 'days-old'
  if (days >= 90) return 'days-warning'
  if (days >= 30) return 'days-moderate'
  return 'days-recent'
}

function shortenPath(path: string): string {
  if (path.length <= 50) return path
  const parts = path.split('/')
  if (parts.length <= 3) return path
  return `.../${parts.slice(-3).join('/')}`
}

onMounted(async () => {
  // 加载语言设置
  try {
    const lang = await GetLanguage()
    currentLang.value = (lang === 'zh' ? 'zh' : 'en') as Lang
  } catch (err) {
    console.error('Failed to load language:', err)
  }

  // 加载保存的路径
  try {
    const savedPaths = await LoadScanPaths()
    if (savedPaths && savedPaths.length > 0) {
      scanPaths.value = savedPaths
    }
  } catch (err) {
    console.error('Failed to load paths:', err)
  }

  // 监听扫描进度
  EventsOn('scan:progress', (progress: ScanProgress) => {
    scanProgress.value = progress
  })

  // 监听删除进度
  EventsOn('delete:progress', (progress: { current: number, total: number, path: string }) => {
    deleteProgress.value = {
      current: progress.current,
      total: progress.total,
      currentPath: progress.path
    }
  })
})

onUnmounted(() => {
  EventsOff('scan:progress')
  EventsOff('delete:progress')
})
</script>

<template>
  <div class="app">
    <!-- 通知 -->
    <Transition name="slide">
      <div v-if="notification.show" class="notification" :class="notification.type">
        <span v-if="notification.type === 'success'">✓</span>
        <span v-else>✕</span>
        {{ notification.message }}
      </div>
    </Transition>

    <!-- 确认弹窗 -->
    <div class="modal-overlay" v-if="confirmDialog.show" @click.self="handleCancel">
      <div class="modal confirm-modal">
        <div class="modal-header">
          <span>⚠️ {{ currentLang === 'zh' ? '确认' : 'Confirm' }}</span>
        </div>
        <div class="modal-body">
          <p class="confirm-message">{{ confirmDialog.message }}</p>
          <div class="confirm-btns">
            <button class="btn ghost" @click="handleCancel">{{ t.cancel }}</button>
            <button class="btn danger" @click="handleConfirm">{{ t.delete }}</button>
          </div>
        </div>
      </div>
    </div>

    <!-- 删除进度弹窗 -->
    <div class="modal-overlay" v-if="isDeleting && deleteProgress.total > 0">
      <div class="modal delete-modal">
        <div class="modal-header">
          <span>{{ t.deleteProgress }}</span>
        </div>
        <div class="modal-body">
          <div class="delete-progress-info">
            <span class="progress-num">{{ deleteProgress.current }} / {{ deleteProgress.total }}</span>
          </div>
          <div class="progress-bar">
            <div class="progress-fill" :style="{ width: (deleteProgress.current / deleteProgress.total * 100) + '%' }"></div>
          </div>
          <div class="progress-path">{{ shortenPath(deleteProgress.currentPath) }}</div>
        </div>
      </div>
    </div>

    <!-- 顶栏 -->
    <header class="topbar">
      <div class="topbar-left">
        <svg class="logo" width="24" height="24" viewBox="0 0 32 32" fill="none">
          <rect width="32" height="32" rx="6" fill="url(#g1)"/>
          <path d="M8 12L16 7L24 12V20L16 25L8 20V12Z" stroke="#fff" stroke-width="2" fill="none"/>
          <circle cx="16" cy="16" r="3" fill="#fff"/>
          <defs><linearGradient id="g1" x1="0" y1="0" x2="32" y2="32"><stop stop-color="#6366f1"/><stop offset="1" stop-color="#8b5cf6"/></linearGradient></defs>
        </svg>
        <span class="title">{{ t.title }}</span>
      </div>
      <div class="topbar-right">
        <template v-if="projects.length > 0">
          <span class="badge">{{ projects.length }} {{ t.projects }}</span>
          <span class="badge primary">{{ totalSize }}</span>
        </template>
        <button class="icon-btn settings-btn" @click="showSettings = !showSettings" :title="t.settings">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <circle cx="12" cy="12" r="3"/>
            <path d="M12 1v4M12 19v4M4.22 4.22l2.83 2.83M16.95 16.95l2.83 2.83M1 12h4M19 12h4M4.22 19.78l2.83-2.83M16.95 7.05l2.83-2.83"/>
          </svg>
        </button>
        <!-- 语言设置下拉 -->
        <div class="settings-dropdown" v-if="showSettings">
          <div class="settings-title">{{ t.language }}</div>
          <button class="lang-btn" :class="{ active: currentLang === 'zh' }" @click="switchLanguage('zh')">
            🇨🇳 中文
          </button>
          <button class="lang-btn" :class="{ active: currentLang === 'en' }" @click="switchLanguage('en')">
            🇺🇸 English
          </button>
        </div>
      </div>
    </header>

    <div class="content">
      <!-- 左侧面板 -->
      <aside class="sidebar">
        <!-- 路径 -->
        <div class="card">
          <div class="card-head">
            <span>{{ t.scanPaths }}</span>
            <button class="icon-btn" @click="addPath">+</button>
          </div>
          <div class="path-list">
            <div v-if="scanPaths.length === 0" class="empty-hint">{{ t.addPathHint }}</div>
            <div v-for="(p, i) in scanPaths" :key="p" class="path-item">
              <span class="path-text" :title="p">{{ shortenPath(p) }}</span>
              <button class="icon-btn sm del" @click="removePath(i)">×</button>
            </div>
          </div>
          <button class="btn primary full" @click="scan" :disabled="isScanning || scanPaths.length === 0">
            <span v-if="isScanning" class="spin-icon">⟳</span>
            {{ isScanning ? t.scanning : t.startScan }}
          </button>
        </div>

        <!-- 进度 -->
        <div class="card progress-card" v-if="isScanning">
          <div class="progress-header">
            <div class="progress-info">
              <div class="progress-stat">
                <span class="num">{{ scanProgress.foundCount }}</span>
                <span class="label">{{ t.found }}</span>
              </div>
              <div class="progress-stat">
                <span class="num">{{ scanProgress.currentSizeStr }}</span>
                <span class="label">{{ t.totalSize }}</span>
              </div>
            </div>
            <button class="btn stop-btn" @click="stopScan" :disabled="isStopping">
              <svg width="12" height="12" viewBox="0 0 24 24" fill="currentColor">
                <rect x="6" y="6" width="12" height="12" rx="2"/>
              </svg>
              {{ isStopping ? t.stopped : t.stopScan }}
            </button>
          </div>
          <div class="progress-path">{{ shortenPath(scanProgress.currentPath) }}</div>
        </div>

        <!-- 筛选 -->
        <div class="card" v-if="projects.length > 0">
          <div class="card-head"><span>{{ t.filter }}</span></div>
          <div class="filter-row">
            <span>{{ t.olderThan }}</span>
            <input type="number" v-model="filterDays" min="1" class="num-input"/>
            <span>{{ t.days }}</span>
            <button class="btn sm" @click="selectByDays">{{ t.select }}</button>
          </div>
          <div class="filter-stat">
            <span>{{ t.matchCount }}: <b>{{ filteredCount }}</b> {{ t.items }}</span>
            <span>{{ t.total }} <b>{{ filteredSize }}</b></span>
          </div>
          <label class="check-row">
            <input type="checkbox" v-model="showFilterOnly"/>
            <span>{{ t.showMatchOnly }}</span>
          </label>
        </div>

        <!-- 已选操作 -->
        <div class="card action-card" v-if="selectedCount > 0">
          <div class="action-info">
            <span class="action-count">{{ selectedCount }}</span>
            <span>{{ t.selected }} · {{ selectedSize }}</span>
          </div>
          <div class="action-btns">
            <button class="btn ghost" @click="selectedProjects.clear(); selectedProjects = new Set(selectedProjects)">{{ t.cancel }}</button>
            <button class="btn danger" @click="deleteSelected" :disabled="isDeleting">
              {{ isDeleting ? t.deleting : t.delete }}
            </button>
          </div>
        </div>

        <!-- 底部空白占位 -->
        <div class="sidebar-spacer"></div>

        <!-- 捐赠按钮 -->
        <div class="donate-trigger" @click="showDonate = true">
          <span class="heart-icon">❤️</span>
          <span>{{ t.donate }}</span>
        </div>
      </aside>

      <!-- 捐赠弹窗 -->
      <div class="modal-overlay" v-if="showDonate" @click.self="showDonate = false">
        <div class="modal donate-modal">
          <div class="modal-header">
            <span>{{ t.donateTitle }}</span>
            <button class="icon-btn sm" @click="showDonate = false">×</button>
          </div>
          <div class="modal-body">
            <!-- 微信支付 -->
            <div class="donate-section">
              <div class="donate-label">{{ t.wechatPay }}</div>
              <img src="./assets/images/wechat-pay.jpg" alt="WeChat Pay" class="wechat-qr"/>
            </div>
            
            <!-- USDT -->
            <div class="donate-section">
              <div class="donate-label">USDT (TRC20)</div>
              <div class="usdt-row">
                <code class="usdt-address">{{ USDT_ADDRESS }}</code>
                <button class="btn sm" @click="copyUSDT">
                  {{ copied ? t.copied : t.copyAddress }}
                </button>
              </div>
            </div>

            <!-- Telegram -->
            <div class="donate-section">
              <div class="donate-label">{{ t.contact }}</div>
              <div class="telegram-link" @click="OpenURL('https://t.me/' + TELEGRAM_ID)">
                <svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor">
                  <path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm4.64 6.8c-.15 1.58-.8 5.42-1.13 7.19-.14.75-.42 1-.68 1.03-.58.05-1.02-.38-1.58-.75-.88-.58-1.38-.94-2.23-1.5-.99-.65-.35-1.01.22-1.59.15-.15 2.71-2.48 2.76-2.69a.2.2 0 00-.05-.18c-.06-.05-.14-.03-.21-.02-.09.02-1.49.95-4.22 2.79-.4.27-.76.41-1.08.4-.36-.01-1.04-.2-1.55-.37-.63-.2-1.12-.31-1.08-.66.02-.18.27-.36.74-.55 2.92-1.27 4.86-2.11 5.83-2.51 2.78-1.16 3.35-1.36 3.73-1.36.08 0 .27.02.39.12.1.08.13.19.14.27-.01.06.01.24 0 .37z"/>
                </svg>
                <span>@{{ TELEGRAM_ID }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 项目列表 -->
      <main class="main">
        <div v-if="projects.length === 0 && !isScanning" class="empty-main">
          <div class="empty-icon">📦</div>
          <p>{{ t.emptyHint }}</p>
        </div>

        <div v-else class="table-wrap">
          <div class="table-head">
            <div class="col-check">
              <input type="checkbox" :checked="isAllSelected" @change="toggleSelectAll"/>
            </div>
            <div class="col-name sortable" @click="toggleSort('name')">
              {{ t.project }}
              <span class="sort-icon" v-if="sortField === 'name'">{{ sortOrder === 'asc' ? '↑' : '↓' }}</span>
            </div>
            <div class="col-folder">{{ t.folderName }}</div>
            <div class="col-days sortable" @click="toggleSort('days')">
              {{ t.daysCol }}
              <span class="sort-icon" v-if="sortField === 'days'">{{ sortOrder === 'asc' ? '↑' : '↓' }}</span>
            </div>
            <div class="col-size sortable" @click="toggleSort('size')">
              {{ t.size }}
              <span class="sort-icon" v-if="sortField === 'size'">{{ sortOrder === 'asc' ? '↑' : '↓' }}</span>
            </div>
            <div class="col-actions">{{ t.actions }}</div>
          </div>
          <div class="table-body">
            <div 
              v-for="p in displayProjects" 
              :key="p.nodeModulesPath"
              class="table-row"
              :class="{ selected: selectedProjects.has(p.nodeModulesPath) }"
              @click="toggleSelect(p)"
            >
              <div class="col-check" @click.stop>
                <input type="checkbox" :checked="selectedProjects.has(p.nodeModulesPath)" @change="toggleSelect(p)"/>
              </div>
              <div class="col-name">
                <div class="proj-name" :title="p.name">{{ p.name || p.folderName }}</div>
                <div class="proj-path" :title="p.path">{{ shortenPath(p.path) }}</div>
              </div>
              <div class="col-folder" :title="p.folderName">{{ p.folderName }}</div>
              <div class="col-days">
                <span class="days-tag" :class="getDaysClass(p.daysAgo)">{{ p.daysAgo }}{{ currentLang === 'zh' ? '天' : 'd' }}</span>
              </div>
              <div class="col-size">{{ p.sizeStr }}</div>
              <div class="col-actions" @click.stop>
                <button class="action-btn open" @click="openFolder(p.path)" :title="t.openFolder">
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                    <path d="M3 7v10a2 2 0 002 2h14a2 2 0 002-2V9a2 2 0 00-2-2h-6l-2-2H5a2 2 0 00-2 2z"/>
                  </svg>
                </button>
                <button class="action-btn delete" @click="deleteSingle(p)" :title="t.delete">
                  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                    <path d="M3 6h18M19 6v14a2 2 0 01-2 2H7a2 2 0 01-2-2V6m3 0V4a2 2 0 012-2h4a2 2 0 012 2v2"/>
                  </svg>
                </button>
              </div>
            </div>
          </div>
        </div>
      </main>
    </div>
  </div>
</template>

<style scoped>
* { box-sizing: border-box; }

.app {
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: #0d0d12;
  color: #ccc;
  font-family: system-ui, -apple-system, sans-serif;
  font-size: 13px;
}

/* 顶栏 */
.topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 16px;
  background: #16161e;
  border-bottom: 1px solid #252530;
  -webkit-app-region: drag;
  position: relative;
}

.topbar-left {
  display: flex;
  align-items: center;
  gap: 8px;
}

.logo { flex-shrink: 0; }

.title {
  font-size: 14px;
  font-weight: 600;
  color: #fff;
}

.topbar-right {
  display: flex;
  align-items: center;
  gap: 8px;
  -webkit-app-region: no-drag;
  position: relative;
}

.badge {
  padding: 3px 8px;
  background: #252530;
  border-radius: 4px;
  font-size: 12px;
  color: #888;
}

.badge.primary {
  background: rgba(139, 92, 246, 0.2);
  color: #a78bfa;
}

.settings-btn {
  background: transparent !important;
  color: #666;
}

.settings-btn:hover {
  color: #8b5cf6;
}

.settings-dropdown {
  position: absolute;
  top: 100%;
  right: 0;
  margin-top: 8px;
  background: #1a1a24;
  border: 1px solid #333;
  border-radius: 8px;
  padding: 8px;
  min-width: 140px;
  z-index: 100;
  box-shadow: 0 8px 24px rgba(0,0,0,0.4);
}

.settings-title {
  font-size: 11px;
  color: #666;
  padding: 4px 8px;
  margin-bottom: 4px;
}

.lang-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 8px 12px;
  background: transparent;
  border: none;
  border-radius: 6px;
  color: #aaa;
  font-size: 13px;
  cursor: pointer;
  text-align: left;
}

.lang-btn:hover {
  background: #252530;
}

.lang-btn.active {
  background: rgba(139, 92, 246, 0.2);
  color: #a78bfa;
}

/* 内容区 */
.content {
  display: flex;
  flex: 1;
  overflow: hidden;
}

/* 侧边栏 */
.sidebar {
  width: 240px;
  padding: 10px;
  background: #111116;
  border-right: 1px solid #252530;
  display: flex;
  flex-direction: column;
  gap: 10px;
  overflow-y: auto;
}

.card {
  background: #18181f;
  border-radius: 8px;
  border: 1px solid #252530;
}

.card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 10px;
  border-bottom: 1px solid #252530;
  font-size: 12px;
  color: #888;
}

.path-list {
  padding: 6px;
  max-height: 120px;
  overflow-y: auto;
}

.path-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 5px 8px;
  background: #0d0d12;
  border-radius: 4px;
  margin-bottom: 4px;
}

.path-text {
  flex: 1;
  font-size: 11px;
  color: #8b5cf6;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.empty-hint {
  padding: 16px;
  text-align: center;
  color: #555;
  font-size: 12px;
}

/* 按钮 */
.btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  padding: 7px 12px;
  font-size: 12px;
  font-weight: 500;
  border: none;
  border-radius: 5px;
  cursor: pointer;
  transition: all 0.15s;
}

.btn:disabled { opacity: 0.5; cursor: not-allowed; }

.btn.primary {
  background: linear-gradient(135deg, #6366f1, #8b5cf6);
  color: #fff;
}

.btn.primary:hover:not(:disabled) {
  filter: brightness(1.1);
}

.btn.full {
  width: calc(100% - 12px);
  margin: 6px;
}

.btn.sm { padding: 4px 8px; }

.btn.ghost {
  background: transparent;
  color: #888;
  border: 1px solid #333;
}

.btn.danger {
  background: linear-gradient(135deg, #ef4444, #f87171);
  color: #fff;
  flex: 1;
}

.btn.stop-btn {
  background: #ef4444;
  color: #fff;
  padding: 5px 10px;
  font-size: 11px;
}

.btn.stop-btn:hover:not(:disabled) {
  background: #dc2626;
}

.icon-btn {
  width: 22px;
  height: 22px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #252530;
  border: none;
  border-radius: 4px;
  color: #8b5cf6;
  font-size: 14px;
  cursor: pointer;
}

.icon-btn:hover { background: #333; }
.icon-btn.sm { width: 18px; height: 18px; font-size: 12px; }
.icon-btn.del { color: #666; }
.icon-btn.del:hover { color: #f87171; }

/* 进度卡片 */
.progress-card {
  background: linear-gradient(135deg, #1a1a25, #16161e);
  border-color: #3a3a5a;
  padding: 10px;
}

.progress-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
}

.progress-info {
  display: flex;
  gap: 16px;
}

.progress-stat {
  display: flex;
  flex-direction: column;
}

.progress-stat .num {
  font-size: 18px;
  font-weight: 700;
  color: #8b5cf6;
}

.progress-stat .label {
  font-size: 10px;
  color: #666;
}

.progress-path {
  margin-top: 8px;
  font-size: 10px;
  color: #555;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* 筛选 */
.filter-row {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 10px;
  font-size: 12px;
  color: #888;
}

.num-input {
  width: 50px;
  padding: 4px 6px;
  background: #0d0d12;
  border: 1px solid #333;
  border-radius: 4px;
  color: #fff;
  font-size: 12px;
  text-align: center;
}

.num-input:focus {
  outline: none;
  border-color: #8b5cf6;
}

.filter-stat {
  display: flex;
  justify-content: space-between;
  padding: 0 10px 8px;
  font-size: 11px;
  color: #666;
}

.filter-stat b { color: #8b5cf6; }

.check-row {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 0 10px 10px;
  font-size: 11px;
  color: #666;
  cursor: pointer;
}

.check-row input {
  width: 14px;
  height: 14px;
  accent-color: #8b5cf6;
}

/* 操作卡片 */
.action-card {
  background: linear-gradient(135deg, #1a1520, #18161e);
  border-color: #4a3060;
  padding: 10px;
}

.action-info {
  display: flex;
  align-items: baseline;
  gap: 4px;
  margin-bottom: 8px;
  font-size: 12px;
  color: #888;
}

.action-count {
  font-size: 20px;
  font-weight: 700;
  color: #f87171;
}

.action-btns {
  display: flex;
  gap: 6px;
}

/* 主区域 */
.main {
  flex: 1;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.empty-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: #444;
}

.empty-icon { font-size: 48px; margin-bottom: 8px; }

/* 表格 */
.table-wrap {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.table-head {
  display: flex;
  align-items: center;
  padding: 8px 12px;
  background: #16161e;
  border-bottom: 1px solid #252530;
  font-size: 11px;
  color: #555;
  text-transform: uppercase;
}

.table-head .sortable {
  cursor: pointer;
  user-select: none;
  display: flex;
  align-items: center;
  gap: 4px;
}

.table-head .sortable:hover {
  color: #8b5cf6;
}

.sort-icon {
  color: #8b5cf6;
  font-size: 10px;
}

.table-body {
  flex: 1;
  overflow-y: auto;
}

.table-row {
  display: flex;
  align-items: center;
  padding: 8px 12px;
  border-bottom: 1px solid #1a1a22;
  cursor: pointer;
  transition: background 0.1s;
}

.table-row:hover { background: #18181f; }
.table-row.selected { background: rgba(139, 92, 246, 0.1); }

.col-check {
  width: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.col-check input {
  width: 15px;
  height: 15px;
  accent-color: #8b5cf6;
  cursor: pointer;
}

.col-name {
  flex: 1;
  min-width: 0;
  padding-right: 12px;
}

.proj-name {
  font-weight: 600;
  color: #eee;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.proj-path {
  font-size: 11px;
  color: #555;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.col-folder {
  width: 100px;
  font-size: 11px;
  color: #666;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.col-days {
  width: 60px;
  text-align: center;
}

.days-tag {
  display: inline-block;
  padding: 2px 6px;
  border-radius: 8px;
  font-size: 11px;
  font-weight: 600;
}

.days-recent { background: rgba(74, 222, 128, 0.15); color: #4ade80; }
.days-moderate { background: rgba(250, 204, 21, 0.15); color: #facc15; }
.days-warning { background: rgba(251, 146, 60, 0.15); color: #fb923c; }
.days-old { background: rgba(248, 113, 113, 0.15); color: #f87171; }

.col-size {
  width: 70px;
  text-align: right;
  font-weight: 600;
  color: #8b5cf6;
}

.col-actions {
  width: 70px;
  display: flex;
  justify-content: flex-end;
  gap: 4px;
}

.action-btn {
  width: 26px;
  height: 26px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #252530;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.15s;
}

.action-btn.open {
  color: #8b5cf6;
}

.action-btn.open:hover {
  background: rgba(139, 92, 246, 0.2);
}

.action-btn.delete {
  color: #666;
}

.action-btn.delete:hover {
  background: rgba(239, 68, 68, 0.2);
  color: #f87171;
}

/* 动画 */
.spin-icon {
  display: inline-block;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

/* 滚动条 */
::-webkit-scrollbar { width: 6px; height: 6px; }
::-webkit-scrollbar-track { background: transparent; }
::-webkit-scrollbar-thumb { background: #333; border-radius: 3px; }
::-webkit-scrollbar-thumb:hover { background: #444; }

/* 侧边栏底部 */
.sidebar-spacer {
  flex: 1;
}

.donate-trigger {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 10px;
  margin-top: auto;
  color: #666;
  font-size: 12px;
  cursor: pointer;
  transition: all 0.2s;
  border-top: 1px solid #252530;
}

.donate-trigger:hover {
  color: #f87171;
  background: rgba(248, 113, 113, 0.1);
}

.heart-icon {
  font-size: 14px;
}

/* 弹窗 */
.modal-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.6);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 200;
}

.modal {
  background: #1a1a24;
  border: 1px solid #333;
  border-radius: 12px;
  min-width: 320px;
  max-width: 90%;
  box-shadow: 0 16px 48px rgba(0, 0, 0, 0.5);
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  border-bottom: 1px solid #333;
  font-weight: 600;
  color: #fff;
}

.modal-body {
  padding: 16px;
}

.donate-section {
  margin-bottom: 16px;
}

.donate-section:last-child {
  margin-bottom: 0;
}

.donate-label {
  font-size: 12px;
  color: #888;
  margin-bottom: 8px;
}

.wechat-qr {
  width: 200px;
  border-radius: 8px;
  background: #fff;
  padding: 8px;
}

.wechat-qr-placeholder {
  width: 160px;
  height: 160px;
  border-radius: 8px;
  background: linear-gradient(135deg, #1a1a24, #252530);
  border: 2px dashed #444;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: #666;
  font-size: 14px;
}

.wechat-qr-placeholder .qr-hint {
  font-size: 11px;
  color: #555;
  margin-top: 4px;
}

.usdt-row {
  display: flex;
  gap: 8px;
  align-items: center;
}

.usdt-address {
  flex: 1;
  padding: 8px 10px;
  background: #0d0d12;
  border-radius: 6px;
  font-size: 11px;
  color: #8b5cf6;
  word-break: break-all;
  font-family: monospace;
}

.telegram-link {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 8px 12px;
  background: #0d0d12;
  border-radius: 6px;
  color: #29b6f6;
  text-decoration: none;
  font-size: 13px;
  transition: all 0.2s;
}

.telegram-link:hover {
  background: rgba(41, 182, 246, 0.15);
}

/* 通知 */
.notification {
  position: fixed;
  top: 16px;
  right: 16px;
  padding: 12px 20px;
  border-radius: 8px;
  font-size: 13px;
  font-weight: 500;
  z-index: 300;
  display: flex;
  align-items: center;
  gap: 8px;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.4);
}

.notification.success {
  background: linear-gradient(135deg, #10b981, #059669);
  color: #fff;
}

.notification.error {
  background: linear-gradient(135deg, #ef4444, #dc2626);
  color: #fff;
}

.slide-enter-active,
.slide-leave-active {
  transition: all 0.3s ease;
}

.slide-enter-from,
.slide-leave-to {
  opacity: 0;
  transform: translateX(30px);
}

/* 确认弹窗 */
.confirm-modal {
  min-width: 320px;
}

.confirm-message {
  color: #ccc;
  font-size: 14px;
  line-height: 1.6;
  margin-bottom: 20px;
  white-space: pre-line;
}

.confirm-btns {
  display: flex;
  gap: 10px;
  justify-content: flex-end;
}

.confirm-btns .btn {
  min-width: 80px;
}

/* 删除进度弹窗 */
.delete-modal {
  min-width: 300px;
}

.delete-progress-info {
  text-align: center;
  margin-bottom: 12px;
}

.progress-num {
  font-size: 24px;
  font-weight: 700;
  color: #8b5cf6;
}

.progress-bar {
  height: 8px;
  background: #252530;
  border-radius: 4px;
  overflow: hidden;
  margin-bottom: 12px;
}

.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, #6366f1, #8b5cf6);
  border-radius: 4px;
  transition: width 0.3s ease;
}

.progress-path {
  font-size: 11px;
  color: #666;
  text-align: center;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
