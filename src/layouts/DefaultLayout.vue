<template>
  <div class="app-shell">
    <Nav />
    <div class="app-main">
      <div class="tab-bar">
        <div class="tab-list">
          <div
            v-for="tab in tabsState.tabs"
            :key="tab.id"
            class="tab-item"
            :class="{ active: tab.id === tabsState.activeId }"
            :title="$t(tab.titleKey)"
            @click="selectTab(tab)"
            @click.middle.prevent="closeTabAndSync(tab)"
          >
            <span class="tab-title">{{ $t(tab.titleKey) }}</span>
            <el-icon class="tab-close" @click.stop="closeTabAndSync(tab)">
              <Close />
            </el-icon>
          </div>
        </div>
      </div>
      <div class="app-content">
        <div
          v-for="tab in tabsState.tabs"
          v-show="tab.id === tabsState.activeId"
          :key="tab.id"
          class="tab-pane"
        >
          <component :is="pageComponents[tab.path] || pageComponents['']" />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { defineAsyncComponent, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Close } from '@element-plus/icons-vue'
import Nav from '@/components/Nav.vue'
import {
  tabsState,
  initTabs,
  openTab,
  activateTab,
  getActiveTab,
  closeTab
} from '@/tabs'

const route = useRoute()
const router = useRouter()
const i18n = useI18n()

const pageComponents = {
  '': defineAsyncComponent(() => import('@/pages/Index.vue')),
  '/json': defineAsyncComponent(() => import('@/pages/format/Json.vue')),
  '/xml': defineAsyncComponent(() => import('@/pages/format/Xml.vue')),
  '/sql': defineAsyncComponent(() => import('@/pages/format/Sql.vue')),
  '/base64': defineAsyncComponent(() => import('@/pages/encode/Base64.vue')),
  '/url': defineAsyncComponent(() => import('@/pages/encode/Url.vue')),
  '/linuxCron': defineAsyncComponent(() => import('@/pages/format/LinuxCron.vue')),
  '/javaCron': defineAsyncComponent(() => import('@/pages/format/JavaCron.vue')),
  '/camelCaseToUnderline': defineAsyncComponent(() => import('@/pages/format/CamelCaseToUnderline.vue')),
  '/hibernateToSql': defineAsyncComponent(() => import('@/pages/format/HibernateToSql.vue')),
  '/qrcode': defineAsyncComponent(() => import('@/pages/qrcode/QRCode.vue')),
  '/text-diff': defineAsyncComponent(() => import('@/pages/text/text-diff.vue')),
  '/text-deduplicates': defineAsyncComponent(() => import('@/pages/text/text-deduplicates.vue')),
  '/text-edit': defineAsyncComponent(() => import('@/pages/text/Editor.vue'))
}

function currentLang() {
  return route.params.lang || i18n.locale.value
}

function routeForTab(tab) {
  return {
    path: '/' + currentLang() + tab.path,
    query: { tab: tab.id }
  }
}

function goTab(tab) {
  router.push(routeForTab(tab))
}

function selectTab(tab) {
  if (tab.id === tabsState.activeId) return
  activateTab(tab.id)
  goTab(tab)
}

function closeTabAndSync(tab) {
  const wasActive = tab.id === tabsState.activeId
  const activeBefore = tabsState.activeId
  closeTab(tab.id)
  const active = getActiveTab()
  if (!active) return
  if (wasActive || active.id !== activeBefore || route.query.tab === tab.id) {
    goTab(active)
  }
}

// 根据地址栏中的 tab 参数同步激活状态（支持浏览器前进/后退）
watch(
  () => route.query.tab,
  (id) => {
    if (!id) return
    if (tabsState.tabs.some((t) => t.id === id)) {
      activateTab(id)
    } else {
      const lang = currentLang()
      const path = route.path.replace(new RegExp('^/' + lang), '') || ''
      const titleKey = route.meta && route.meta.title ? route.meta.title : 'home'
      const tab = openTab(path, titleKey)
      router.replace(routeForTab(tab))
    }
  }
)

onMounted(() => {
  initTabs()
  let active = getActiveTab()
  if (!active) {
    active = openTab('', 'home')
  }
  router.replace(routeForTab(active))
})
</script>

<style scoped>
.app-shell {
  display: flex;
  height: 100vh;
  overflow: hidden;
}

.app-main {
  flex: 1;
  min-width: 0;
  height: 100vh;
  display: flex;
  flex-direction: column;
}

.tab-bar {
  flex-shrink: 0;
  height: 38px;
  display: flex;
  align-items: stretch;
  background: var(--el-bg-color);
  border-bottom: 1px solid var(--el-border-color-light);
}

.tab-list {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: stretch;
  overflow-x: auto;
  overflow-y: hidden;
}

.tab-list::-webkit-scrollbar {
  height: 4px;
}

.tab-list::-webkit-scrollbar-thumb {
  background: var(--el-border-color);
  border-radius: 2px;
}

.tab-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 0 10px 0 14px;
  min-width: 96px;
  max-width: 220px;
  border-right: 1px solid var(--el-border-color-lighter);
  color: var(--el-text-color-regular);
  font-size: 13px;
  cursor: pointer;
  user-select: none;
  white-space: nowrap;
  transition: background-color 0.12s, color 0.12s;
}

.tab-item:hover {
  background: var(--el-fill-color-light);
}

.tab-item.active {
  color: var(--el-color-primary);
  background: var(--el-color-primary-light-9);
  font-weight: 600;
}

.tab-title {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  flex: 1;
  min-width: 0;
}

.tab-close {
  flex-shrink: 0;
  font-size: 13px;
  border-radius: 50%;
  padding: 2px;
  color: var(--el-text-color-secondary);
  opacity: 0.7;
  transition: background-color 0.12s, color 0.12s, opacity 0.12s;
}

.tab-close:hover {
  opacity: 1;
  color: var(--el-color-danger);
  background: var(--el-color-danger-light-9);
}

.app-content {
  flex: 1;
  min-height: 0;
  overflow: hidden;
  background: var(--el-bg-color-page);
}

.tab-pane {
  height: 100%;
  overflow-y: auto;
}
</style>
