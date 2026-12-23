<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import Icon from '@/components/ui/Icon.vue'

const servers = ref([])
const loading = ref(true)
const error = ref(null)
const lastUpdated = ref(null)
const searchQuery = ref('')
const selectedType = ref('all')
const expandedPlayers = ref({})
let timer = null

const gameTypes = computed(() => {
  const types = new Set(servers.value.map(s => s.type).filter(Boolean))
  return Array.from(types).sort()
})

const filteredServers = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return servers.value.filter(s => {
    if (selectedType.value !== 'all' && s.type !== selectedType.value) return false
    if (q) {
      const hay = `${s.name || ''} ${s.type || ''} ${s.version || ''}`.toLowerCase()
      if (!hay.includes(q)) return false
    }
    return true
  })
})

const totalPlayersOnline = computed(() =>
  servers.value.reduce((acc, s) => acc + (s.playersOnline || 0), 0)
)

const totalMaxPlayers = computed(() =>
  servers.value.reduce((acc, s) => acc + (s.maxPlayers || 0), 0)
)

function gameIcon(server) {
  const icon = (server.icon || server.type || '').toLowerCase()
  if (icon.includes('minecraft') || icon.includes('cube')) return 'cube'
  if (icon.includes('hytale') || icon.includes('gamepad')) return 'gamepad-variant'
  if (icon.includes('rust') || icon.includes('ark') || icon.includes('valheim')) return 'sword-cross'
  if (icon.includes('cs') || icon.includes('source') || icon.includes('tf2')) return 'crosshairs-gps'
  return 'server'
}

function playerPercent(server) {
  if (!server.maxPlayers || server.maxPlayers <= 0) return 0
  return Math.min(100, Math.round(((server.playersOnline || 0) / server.maxPlayers) * 100))
}

function togglePlayers(id) {
  expandedPlayers.value = {
    ...expandedPlayers.value,
    [id]: !expandedPlayers.value[id]
  }
}

async function loadStatus() {
  try {
    const res = await fetch('/api/public/servers')
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    const data = await res.json()
    servers.value = data.servers || []
    error.value = null
    lastUpdated.value = new Date()
  } catch (err) {
    error.value = err.message || 'Erro ao carregar status dos servidores'
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadStatus()
  timer = setInterval(loadStatus, 30000)
})

onUnmounted(() => {
  if (timer) clearInterval(timer)
})
</script>

<template>
  <div class="public-status">
    <header class="public-status-header">
      <div class="header-main">
        <h1>Servidores Online</h1>
        <p>
          Atualizado automaticamente a cada 30 segundos
          <span v-if="lastUpdated"> · Última leitura às {{ lastUpdated.toLocaleTimeString() }}</span>
        </p>
      </div>
      <div class="header-stats">
        <div class="stat-box">
          <span class="stat-value">{{ servers.length }}</span>
          <span class="stat-label">Ativos</span>
        </div>
        <div class="stat-box">
          <span class="stat-value">
            {{ totalPlayersOnline }}<span v-if="totalMaxPlayers > 0" class="stat-sub">/{{ totalMaxPlayers }}</span>
          </span>
          <span class="stat-label">Jogadores</span>
        </div>
        <button type="button" class="refresh-btn" :disabled="loading" @click="loadStatus">
          <icon name="refresh" :spin="loading" /> Atualizar
        </button>
      </div>
    </header>

    <div v-if="servers.length > 0" class="status-toolbar">
      <input
        v-model="searchQuery"
        type="search"
        class="status-search"
        placeholder="Filtrar servidor por nome ou jogo..."
      />
      <div v-if="gameTypes.length > 1" class="type-filters">
        <button
          type="button"
          :class="['type-pill', { active: selectedType === 'all' }]"
          @click="selectedType = 'all'"
        >
          Todos
        </button>
        <button
          v-for="type in gameTypes"
          :key="type"
          type="button"
          :class="['type-pill', { active: selectedType === type }]"
          @click="selectedType = type"
        >
          {{ type }}
        </button>
      </div>
    </div>

    <div v-if="loading && servers.length === 0" class="status-state">Carregando servidores...</div>
    <div v-else-if="error" class="status-state error">{{ error }}</div>
    <div v-else-if="servers.length === 0" class="status-state">
      Nenhum servidor público ativo no momento.
    </div>
    <div v-else-if="filteredServers.length === 0" class="status-state">
      Nenhum servidor encontrado com o filtro atual.
    </div>

    <div v-else class="status-grid">
      <article v-for="server in filteredServers" :key="server.id" class="status-card">
        <div class="status-card-header">
          <div class="game-icon">
            <icon :name="gameIcon(server)" />
          </div>
          <div class="title-group">
            <h2>{{ server.name }}</h2>
            <div class="status-card-meta">
              <span class="badge">{{ server.type }}</span>
              <span v-if="server.version" class="version">v{{ server.version }}</span>
            </div>
          </div>
          <span class="status-pill online">
            <span class="status-dot" /> Online
          </span>
        </div>

        <div class="status-players">
          <div class="players-row">
            <span v-if="server.maxPlayers > 0">
              {{ server.playersOnline || 0 }} / {{ server.maxPlayers }} jogadores
            </span>
            <span v-else>Servidor ativo</span>
            <span v-if="server.maxPlayers > 0" class="players-pct">{{ playerPercent(server) }}%</span>
          </div>
          <div v-if="server.maxPlayers > 0" class="players-bar">
            <div class="players-bar-fill" :style="{ width: playerPercent(server) + '%' }" />
          </div>
        </div>

        <div v-if="server.players && server.players.length > 0" class="players-expand">
          <button type="button" class="players-toggle" @click="togglePlayers(server.id)">
            {{ expandedPlayers[server.id] ? 'Ocultar jogadores' : `Ver jogadores (${server.players.length})` }}
          </button>
          <ul v-if="expandedPlayers[server.id]" class="players-list">
            <li v-for="player in server.players" :key="player">{{ player }}</li>
          </ul>
        </div>
      </article>
    </div>
  </div>
</template>

<style scoped lang="scss">
.public-status {
  max-width: 1120px;
  margin: 0 auto;
  padding: 2rem 1rem 3rem;
}

.public-status-header {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 1rem;
  margin-bottom: 1.5rem;
  h1 {
    margin: 0 0 0.25rem;
    font-size: 1.85rem;
  }
  p {
    margin: 0;
    opacity: 0.7;
    font-size: 0.9rem;
  }
}

.header-stats {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.stat-box {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 0.5rem 0.95rem;
  border-radius: 10px;
  background: var(--background-darker, #1e1e2e);
  border: 1px solid rgba(255, 255, 255, 0.08);
  .stat-value {
    font-size: 1.25rem;
    font-weight: 700;
    line-height: 1.2;
  }
  .stat-sub {
    font-size: 0.85rem;
    opacity: 0.65;
    font-weight: 500;
  }
  .stat-label {
    font-size: 0.72rem;
    text-transform: uppercase;
    opacity: 0.65;
    letter-spacing: 0.03em;
  }
}

.refresh-btn {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  padding: 0.55rem 0.9rem;
  border-radius: 8px;
  border: 1px solid rgba(255, 255, 255, 0.14);
  background: transparent;
  color: inherit;
  cursor: pointer;
  font-weight: 500;
  &:hover:not(:disabled) {
    border-color: var(--primary, #3b82f6);
  }
  &:disabled {
    opacity: 0.5;
    cursor: default;
  }
}

.status-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.75rem;
  margin-bottom: 1.5rem;
}

.status-search {
  flex: 1;
  min-width: 220px;
  max-width: 360px;
  padding: 0.55rem 0.85rem;
  border-radius: 8px;
  border: 1px solid rgba(255, 255, 255, 0.12);
  background: var(--background-darker, #1e1e2e);
  color: inherit;
}

.type-filters {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
}

.type-pill {
  padding: 0.35rem 0.75rem;
  border-radius: 999px;
  border: 1px solid rgba(255, 255, 255, 0.12);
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
}

.status-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 1rem;
}

.status-card {
  padding: 1.25rem;
  border-radius: 12px;
  background: var(--background-darker, #1e1e2e);
  border: 1px solid rgba(255, 255, 255, 0.08);
  transition: transform 0.15s ease, border-color 0.15s ease;
  &:hover {
    transform: translateY(-2px);
    border-color: rgba(59, 130, 246, 0.45);
  }
}

.status-card-header {
  display: flex;
  align-items: flex-start;
  gap: 0.75rem;
}

.game-icon {
  width: 40px;
  height: 40px;
  border-radius: 10px;
  background: rgba(59, 130, 246, 0.15);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.25rem;
  flex-shrink: 0;
}

.title-group {
  flex: 1;
  min-width: 0;
  h2 {
    margin: 0;
    font-size: 1.08rem;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
}

.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.35rem;
  padding: 0.2rem 0.55rem;
  border-radius: 999px;
  font-size: 0.72rem;
  font-weight: 600;
  flex-shrink: 0;
  &.online {
    color: #4ade80;
    background: rgba(34, 197, 94, 0.15);
  }
}

.status-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: currentColor;
}

.status-card-meta {
  display: flex;
  align-items: center;
  gap: 0.45rem;
  margin-top: 0.25rem;
  font-size: 0.8rem;
  opacity: 0.8;
  .badge {
    padding: 0.1rem 0.4rem;
    border-radius: 4px;
    background: rgba(255, 255, 255, 0.08);
  }
}

.status-players {
  margin-top: 1rem;
  .players-row {
    display: flex;
    justify-content: space-between;
    font-size: 0.9rem;
    font-weight: 600;
    margin-bottom: 0.35rem;
  }
  .players-pct {
    opacity: 0.65;
    font-weight: 500;
  }
}

.players-bar {
  height: 6px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.08);
  overflow: hidden;
  .players-bar-fill {
    height: 100%;
    border-radius: 999px;
    background: #22c55e;
    transition: width 0.3s ease;
  }
}

.players-expand {
  margin-top: 0.85rem;
  border-top: 1px solid rgba(255, 255, 255, 0.08);
  padding-top: 0.65rem;
}

.players-toggle {
  padding: 0;
  border: none;
  background: transparent;
  color: #60a5fa;
  font-size: 0.82rem;
  font-weight: 500;
  cursor: pointer;
  &:hover {
    text-decoration: underline;
  }
}

.players-list {
  list-style: none;
  margin: 0.5rem 0 0;
  padding: 0;
  display: flex;
  flex-wrap: wrap;
  gap: 0.35rem;
  li {
    padding: 0.15rem 0.5rem;
    border-radius: 6px;
    font-size: 0.78rem;
    background: rgba(255, 255, 255, 0.07);
  }
}

.status-state {
  padding: 2.5rem;
  text-align: center;
  opacity: 0.8;
  &.error {
    color: #ef4444;
  }
}
</style>
