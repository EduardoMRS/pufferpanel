<script setup>
import { ref, computed, inject, onMounted, onUnmounted, nextTick } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/ui/Icon.vue'
import Loader from '@/components/ui/Loader.vue'

const api = inject('api')
const { t } = useI18n()

const servers = ref([])
const searchQuery = ref('')
const statusFilter = ref('all')
let lastPage = 0
let loadingPage = false
const allServersLoaded = ref(false)
const loaderRef = ref(null)
const firstEntry = ref(null)
let interval = null

const filteredServers = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return servers.value.filter(s => {
    if (statusFilter.value === 'online' && s.online !== 'online') return false
    if (statusFilter.value === 'offline' && s.online !== 'offline') return false
    if (q) {
      const hay = `${s.name || ''} ${s.type || ''} ${s.node?.name || ''}`.toLowerCase()
      if (!hay.includes(q)) return false
    }
    return true
  })
})

const onlineCount = computed(() => servers.value.filter(s => s.online === 'online').length)

function addServers(newServers) {
  newServers.map(server => servers.value.push(server))
  refreshServerStatus()
}

function extractPlayerStats(queryData) {
  if (!queryData || typeof queryData !== 'object') return null
  const firstEntry = Object.values(queryData).find(v => v && typeof v === 'object')
  if (!firstEntry) return null
  if (typeof firstEntry.maxPlayers !== 'number' && typeof firstEntry.numPlayers !== 'number') return null
  return {
    online: firstEntry.numPlayers ?? 0,
    max: firstEntry.maxPlayers ?? 0,
    map: firstEntry.map || ''
  }
}

async function refreshServerStatus() {
  servers.value.map(async s => {
    if (s.canGetStatus) {
      if (s.online === undefined) s.online = 'loading'
      try {
        s.online = await api.server.getStatus(s.id)
      } catch {
        s.online = undefined
      }
      if (s.online === 'online') {
        try {
          const query = await api.server.getQuery(s.id)
          s.playerStats = extractPlayerStats(query)
        } catch {
          s.playerStats = null
        }
      } else {
        s.playerStats = null
      }
    }
  })
}

function isLoaderVisible() {
  if (!loaderRef.value) return false
  const vw = window.innerWidth || document.documentElement.clientWidth
  const vh = window.innerHeight || document.documentElement.clientHeight
  const rect = loaderRef.value.$el.getBoundingClientRect()
  return rect.top >= 0 && rect.left >= 0 && rect.bottom <= vh && rect.right <= vw
}

async function loadPage(page = 1) {
  loadingPage = true
  const data = await api.server.list(page)
  addServers(data.servers)
  lastPage = data.paging.page
  allServersLoaded.value = data.paging.page * data.paging.pageSize >= (data.paging.total || 0)
  nextTick(() => {
    loadingPage = false
    if (!allServersLoaded.value && isLoaderVisible()) loadPage(lastPage + 1)
  })
}

function onScroll() {
  if (!loadingPage && isLoaderVisible()) loadPage(lastPage + 1)
}

onMounted(() => {
  interval = setInterval(refreshServerStatus, 30 * 1000)
  nextTick(() => {
    loadPage()
    window.addEventListener('scroll', onScroll)
  })
})

onUnmounted(() => {
  clearInterval(interval)
  window.removeEventListener('scroll', onScroll)
})

function getServerAddress(server) {
  let ip = server.node.publicHost
  if (server.ip && server.ip !== '0.0.0.0') {
    ip = server.ip
  }
  return ip + (server.port ? ':' + server.port : '')
}

function setFirstEntry(ref) {
  if (!firstEntry.value) firstEntry.value = ref
}

function focusList() {
  firstEntry.value.$el.focus()
}
function statusLabel(status) {
  if (status === 'online') return 'Online'
  if (status === 'offline') return 'Offline'
  if (status === 'installing') return 'Instalando'
  if (status === 'loading') return '...'
  return ''
}
</script>

<template>
  <div class="serverlist">
    <div class="serverlist-header">
      <h1 v-text="t('servers.Servers')" />
      <div class="serverlist-controls">
        <input
          v-model="searchQuery"
          type="search"
          class="serverlist-search"
          placeholder="Buscar por nome, jogo ou node..."
        />
        <div class="serverlist-filters">
          <button
            type="button"
            :class="['filter-pill', { active: statusFilter === 'all' }]"
            @click="statusFilter = 'all'"
          >
            Todos ({{ servers.length }})
          </button>
          <button
            type="button"
            :class="['filter-pill', 'online', { active: statusFilter === 'online' }]"
            @click="statusFilter = 'online'"
          >
            Online ({{ onlineCount }})
          </button>
          <button
            type="button"
            :class="['filter-pill', 'offline', { active: statusFilter === 'offline' }]"
            @click="statusFilter = 'offline'"
          >
            Offline ({{ servers.length - onlineCount }})
          </button>
        </div>
        <router-link :to="{ name: 'PublicStatus' }" class="status-portal-link" title="Ver portal público de status">
          <icon name="stats" /> Status Público
        </router-link>
      </div>
    </div>

    <div v-hotkey="'l'" class="list" @hotkey="focusList()">
      <div v-for="server in filteredServers" :key="server.id" :class="['list-item', 'server-wrapper', `server-wrapper-${(server.icon || 'none')}`]">
        <router-link :ref="setFirstEntry" :to="{ name: 'ServerView', params: { id: server.id } }">
          <div
            :class="['server', `server-${(server.icon || 'none')}`]"
            :data-online="server.online"
          >
            <div class="server-card-top">
              <span class="title" :title="server.name">{{server.name}}</span>
              <div class="server-badges">
                <span v-if="server.public" class="server-badge public" title="Visível no portal /status">Público</span>
                <span v-if="statusLabel(server.online)" :class="['server-badge', server.online]">
                  <span class="dot" />{{ statusLabel(server.online) }}
                </span>
              </div>
            </div>
            <span class="type">{{server.type}}</span>
            <span class="subline">{{getServerAddress(server)}} @ {{server.node.name}}</span>
            <div v-if="server.playerStats" class="server-players">
              <icon name="users" />
              <span v-if="server.playerStats.max > 0">
                {{ server.playerStats.online }} / {{ server.playerStats.max }} jogadores
              </span>
              <span v-else>{{ server.playerStats.online }} online</span>
              <span v-if="server.playerStats.map" class="server-map">· {{ server.playerStats.map }}</span>
            </div>
          </div>
        </router-link>
      </div>
      <div v-if="!allServersLoaded" class="list-item">
        <loader ref="loaderRef" small />
      </div>
      <div v-if="$api.auth.hasScope('server.create')" class="list-item">
        <router-link v-hotkey="'c'" :to="{ name: 'ServerCreate' }">
          <div class="createLink"><icon name="plus" />{{ t('servers.Add') }}</div>
        </router-link>
      </div>
    </div>
  </div>
</template>

<style scoped lang="scss">
.serverlist-header {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  margin-bottom: 1rem;
  h1 {
    margin: 0;
  }
}

.serverlist-controls {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem;
}

.serverlist-search {
  padding: 0.45rem 0.75rem;
  border-radius: 6px;
  border: 1px solid rgba(255, 255, 255, 0.14);
  background: rgba(0, 0, 0, 0.2);
  color: inherit;
  min-width: 220px;
}

.serverlist-filters {
  display: flex;
  gap: 0.3rem;
}

.filter-pill {
  padding: 0.35rem 0.65rem;
  border-radius: 999px;
  border: 1px solid rgba(255, 255, 255, 0.14);
  background: transparent;
  color: inherit;
  font-size: 0.8rem;
  cursor: pointer;
  opacity: 0.8;
  &:hover,
  &.active {
    opacity: 1;
    background: var(--primary, #3b82f6);
    border-color: var(--primary, #3b82f6);
    color: #fff;
  }
  &.online.active {
    background: #16a34a;
    border-color: #16a34a;
  }
  &.offline.active {
    background: #64748b;
    border-color: #64748b;
  }
}

.status-portal-link {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.35rem 0.75rem;
  border-radius: 6px;
  border: 1px solid rgba(255, 255, 255, 0.14);
  font-size: 0.85rem;
  text-decoration: none;
  color: inherit;
  &:hover {
    border-color: var(--primary, #3b82f6);
  }
}

.server-card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
}

.server-badges {
  display: flex;
  align-items: center;
  gap: 0.35rem;
  flex-shrink: 0;
}

.server-badge {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  padding: 0.12rem 0.45rem;
  border-radius: 999px;
  font-size: 0.7rem;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.02em;
  background: rgba(148, 163, 184, 0.18);
  .dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: currentColor;
  }
  &.online {
    color: #4ade80;
    background: rgba(34, 197, 94, 0.15);
  }
  &.offline {
    color: #94a3b8;
    background: rgba(148, 163, 184, 0.14);
  }
  &.installing {
    color: #facc15;
    background: rgba(234, 179, 8, 0.15);
  }
  &.public {
    color: #60a5fa;
    background: rgba(59, 130, 246, 0.16);
  }
}

.server-players {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
  margin-top: 0.35rem;
  font-size: 0.8rem;
  font-weight: 600;
  opacity: 0.9;
  .server-map {
    font-weight: 400;
    opacity: 0.75;
  }
}
</style>
