<template>
    <aside class="sidebar" :class="{ collapsed }">
        <nav class="sidebar-nav">
            <div v-for="group in groups" :key="group.key" class="nav-group">
                <div class="nav-group-title">{{ $t(group.titleKey) }}</div>
                <a
                    v-for="item in group.items"
                    :key="item.path"
                    :href="'/' + currentLang + item.path"
                    class="nav-item"
                    :class="{ active: isActive(item.path) }"
                    :title="collapsed ? $t(item.nameKey) : undefined"
                    @click.prevent="openTool(item)"
                >
                    <el-icon :size="16"><component :is="item.icon" /></el-icon>
                    <span class="nav-item-label">{{ $t(item.nameKey) }}</span>
                </a>
            </div>
        </nav>

        <div class="sidebar-footer">
            <button
                class="lang-btn collapse-btn"
                :title="collapsed ? $t('sidebar.expand') : $t('sidebar.collapse')"
                @click="toggleCollapse"
            >
                <el-icon :size="14">
                    <Expand v-if="collapsed" />
                    <Fold v-else />
                </el-icon>
                <span>{{ collapsed ? $t('sidebar.expand') : $t('sidebar.collapse') }}</span>
            </button>
            <el-dropdown trigger="click" popper-class="theme-dropdown" @command="changeTheme">
                <button class="lang-btn">
                    <el-icon :size="14">
                        <Sunny v-if="themeMode === 'light'" />
                        <Moon v-else-if="themeMode === 'dark'" />
                        <Monitor v-else />
                    </el-icon>
                    <span>{{ themeLabel }}</span>
                    <el-icon :size="12" class="caret"><ArrowDown /></el-icon>
                </button>
                <template #dropdown>
                    <el-dropdown-menu>
                        <el-dropdown-item
                            v-for="item in themeOptions"
                            :key="item.value"
                            :command="item.value"
                            :class="{ 'is-current': item.value === themeMode }"
                        >
                            <el-icon :size="14" class="theme-item-icon">
                                <Sunny v-if="item.value === 'light'" />
                                <Moon v-else-if="item.value === 'dark'" />
                                <Monitor v-else />
                            </el-icon>
                            {{ item.label }}
                        </el-dropdown-item>
                    </el-dropdown-menu>
                </template>
            </el-dropdown>

            <el-dropdown trigger="click" popper-class="lang-dropdown" @command="changeLocale">
                <button class="lang-btn">
                    <el-icon :size="14"><Sort /></el-icon>
                    <span>{{ currentLabel }}</span>
                    <el-icon :size="12" class="caret"><ArrowDown /></el-icon>
                </button>
                <template #dropdown>
                    <el-dropdown-menu>
                        <el-dropdown-item
                            v-for="item in options"
                            :key="item.value"
                            :command="item.value"
                            :class="{ 'is-current': item.value === currentLang }"
                        >
                            {{ item.label }}
                        </el-dropdown-item>
                    </el-dropdown-menu>
                </template>
            </el-dropdown>
        </div>
    </aside>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
    Sort,
    ArrowDown,
    Setting,
    HomeFilled,
    Document,
    DocumentCopy,
    DataAnalysis,
    Key,
    Link,
    AlarmClock,
    Timer,
    Switch,
    Connection,
    Grid,
    DocumentChecked,
    Filter,
    EditPen,
    Sunny,
    Moon,
    Monitor,
    Fold,
    Expand
} from '@element-plus/icons-vue'
import { getThemeMode, setThemeMode, THEME_MODES } from '@/theme'
import { openTab } from '@/tabs'

const route = useRoute()
const router = useRouter()
const i18n = useI18n()
const currentLang = computed(() => route.params.lang || i18n.locale.value)

const groups = [
    {
        key: 'home',
        titleKey: 'home',
        items: [
            { path: '', icon: HomeFilled, nameKey: 'home' }
        ]
    },
    {
        key: 'dev',
        titleKey: 'devTool',
        items: [
            { path: '/json', icon: Document, nameKey: 'json.name' },
            { path: '/xml', icon: DocumentCopy, nameKey: 'xml.name' },
            { path: '/sql', icon: DataAnalysis, nameKey: 'sql.name' },
            { path: '/base64', icon: Key, nameKey: 'base64.name' },
            { path: '/url', icon: Link, nameKey: 'url.name' },
            { path: '/linuxCron', icon: AlarmClock, nameKey: 'linuxCron.name' },
            { path: '/javaCron', icon: Timer, nameKey: 'javaCron.name' },
            { path: '/camelCaseToUnderline', icon: Switch, nameKey: 'camel.name' },
            { path: '/hibernateToSql', icon: Connection, nameKey: 'hibernate.name' },
            { path: '/qrcode', icon: Grid, nameKey: 'qrcode.name' }
        ]
    },
    {
        key: 'text',
        titleKey: 'textTool',
        items: [
            { path: '/text-diff', icon: DocumentChecked, nameKey: 'diff.name' },
            { path: '/text-deduplicates', icon: Filter, nameKey: 'deduplicates.name' },
            { path: '/text-edit', icon: EditPen, nameKey: 'text.name' }
        ]
    }
]

function isActive(path) {
    const target = '/' + currentLang.value + path
    const current = route.path.replace(/\/+$/, '') || '/'
    return current === target || (path === '' && (current === '/' + currentLang.value || current === '/'))
}

function openTool(item) {
    const tab = openTab(item.path, item.nameKey)
    router.push({
        path: '/' + currentLang.value + item.path,
        query: { tab: tab.id }
    })
}

const collapsed = ref(localStorage.getItem('sidebarCollapsed') === '1')

function toggleCollapse() {
    collapsed.value = !collapsed.value
    localStorage.setItem('sidebarCollapsed', collapsed.value ? '1' : '0')
}

const options = [
    { value: 'en', label: 'English' },
    { value: 'zh', label: '中文简体' },
    { value: 'ja', label: '日本語' },
    { value: 'ko', label: '한국어' },
    { value: 'es', label: 'Español' },
    { value: 'vi', label: 'Tiếng Việt' }
]

const currentLabel = computed(() => {
    const found = options.find((item) => item.value === currentLang.value)
    return found ? found.label : 'English'
})

function changeLocale(v) {
    localStorage.setItem('language', v)
    const newPath = route.path.replace(/^\/[^/]*/, '/' + v)
    router.push({ path: newPath, query: route.query })
    i18n.locale.value = v
}

const themeMode = ref(getThemeMode())

const themeOptions = computed(() =>
    THEME_MODES.map((value) => ({
        value,
        label: i18n.t('theme.' + value)
    }))
)

const themeLabel = computed(() =>
    i18n.t('theme.' + themeMode.value)
)

function changeTheme(v) {
    themeMode.value = v
    setThemeMode(v)
}
</script>

<style scoped>
.sidebar {
    width: 224px;
    flex-shrink: 0;
    height: 100vh;
    display: flex;
    flex-direction: column;
    background: var(--el-bg-color);
    border-right: 1px solid var(--el-border-color-light);
    transition: width 0.18s ease;
}

.sidebar.collapsed {
    width: 60px;
}

.sidebar.collapsed .nav-group-title {
    visibility: hidden;
    height: 0;
    margin: 0;
    padding: 0;
    overflow: hidden;
}

.sidebar.collapsed .nav-item {
    justify-content: center;
    padding: 8px 0;
    gap: 0;
}

.sidebar.collapsed .nav-item-label {
    display: none;
}

.sidebar.collapsed .sidebar-footer {
    padding: 8px 6px;
}

.sidebar.collapsed .lang-btn {
    justify-content: center;
    padding: 6px 0;
}

.sidebar.collapsed .lang-btn span,
.sidebar.collapsed .lang-btn .caret {
    display: none;
}

.sidebar-brand {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 16px 16px 12px;
    cursor: pointer;
    user-select: none;
}

.brand-name {
    font-size: 15px;
    font-weight: 700;
    color: var(--el-text-color-primary);
    letter-spacing: 0.3px;
}

.sidebar-nav {
    flex: 1;
    overflow-y: auto;
    padding: 0 8px 12px;
}

.sidebar-nav::-webkit-scrollbar {
    width: 6px;
}

.sidebar-nav::-webkit-scrollbar-thumb {
    background: var(--el-border-color);
    border-radius: 3px;
}

.nav-group {
    margin-top: 12px;
}

.nav-group-title {
    font-size: 11px;
    font-weight: 600;
    color: var(--el-text-color-secondary);
    text-transform: uppercase;
    letter-spacing: 0.5px;
    padding: 0 10px;
    margin-bottom: 4px;
}

.nav-item {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px 10px;
    margin-bottom: 2px;
    border-radius: 6px;
    color: var(--el-text-color-primary);
    font-size: 13.5px;
    text-decoration: none;
    transition: background-color 0.12s, color 0.12s;
}

.nav-item:hover {
    background: var(--el-fill-color-light);
}

.nav-item.active {
    background: var(--el-color-primary-light-9);
    color: var(--el-color-primary);
    font-weight: 600;
}

.nav-item-label {
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
}

.sidebar-footer {
    border-top: 1px solid var(--el-border-color-lighter);
    padding: 10px 12px;
    display: flex;
    flex-direction: column;
    gap: 4px;
}

.lang-btn {
    display: flex;
    align-items: center;
    gap: 6px;
    width: 100%;
    padding: 6px 10px;
    border: none;
    border-radius: 6px;
    background: transparent;
    color: var(--el-text-color-regular);
    font-size: 13px;
    cursor: pointer;
    transition: background-color 0.12s;
}

.lang-btn:hover {
    background: var(--el-fill-color-light);
}

.lang-btn .caret {
    margin-left: auto;
    color: var(--el-text-color-placeholder);
}

.theme-item-icon {
    margin-right: 6px;
}
</style>
