import { reactive } from 'vue'

const STORAGE_KEY = 'mytools:tabs'

let seq = 0
function newId() {
  seq += 1
  return `${Date.now().toString(36)}-${seq}-${Math.random().toString(36).slice(2, 6)}`
}

function createHomeTab() {
  return { id: newId(), path: '', titleKey: 'home' }
}

export const tabsState = reactive({
  tabs: [],
  activeId: null
})

function persist() {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify({
      tabs: tabsState.tabs,
      activeId: tabsState.activeId
    }))
  } catch (e) {
    // ignore storage errors
  }
}

export function initTabs() {
  if (tabsState.tabs.length) return tabsState

  try {
    const saved = JSON.parse(localStorage.getItem(STORAGE_KEY) || 'null')
    if (saved && Array.isArray(saved.tabs)) {
      const tabs = saved.tabs.filter(
        (t) => t && typeof t.id === 'string' && typeof t.path === 'string' && typeof t.titleKey === 'string'
      )
      if (tabs.length) {
        tabsState.tabs = tabs
        const active = tabs.find((t) => t.id === saved.activeId)
        tabsState.activeId = active ? active.id : tabs[0].id
        return tabsState
      }
    }
  } catch (e) {
    // ignore invalid storage
  }

  const tab = createHomeTab()
  tabsState.tabs = [tab]
  tabsState.activeId = tab.id
  persist()
  return tabsState
}

export function openTab(path, titleKey) {
  const tab = { id: newId(), path, titleKey }
  tabsState.tabs.push(tab)
  tabsState.activeId = tab.id
  persist()
  return tab
}

export function activateTab(id) {
  if (tabsState.activeId === id) return false
  if (!tabsState.tabs.some((t) => t.id === id)) return false
  tabsState.activeId = id
  persist()
  return true
}

export function getActiveTab() {
  return tabsState.tabs.find((t) => t.id === tabsState.activeId) || null
}

export function closeTab(id) {
  const index = tabsState.tabs.findIndex((t) => t.id === id)
  if (index === -1) return false

  const wasActive = tabsState.activeId === id
  tabsState.tabs.splice(index, 1)

  if (!tabsState.tabs.length) {
    const tab = createHomeTab()
    tabsState.tabs.push(tab)
    tabsState.activeId = tab.id
  } else if (wasActive) {
    const next = tabsState.tabs[Math.min(index, tabsState.tabs.length - 1)]
    tabsState.activeId = next.id
  }
  persist()
  return true
}

export function isTabActive(id) {
  return tabsState.activeId === id
}
