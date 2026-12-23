<script setup>
import { ref, computed, inject, onMounted, watch } from 'vue'
import Btn from '@/components/ui/Btn.vue'
import Icon from '@/components/ui/Icon.vue'

const props = defineProps({
  server: { type: Object, required: true },
  targetDir: { type: String, default: 'mods' },
  providers: { type: Array, default: () => ['modrinth', 'curseforge'] },
  showLoader: { type: Boolean, default: true },
  showVersion: { type: Boolean, default: true },
  curseForgeGameId: { type: Number, default: 0 },
  recommendedMods: { type: Array, default: () => [] }
})

const toast = inject('toast')

const providerLabels = {
  modrinth: 'Modrinth',
  curseforge: 'CurseForge',
  thunderstore: 'Thunderstore',
  vintagestory: 'Vintage Story Mod DB'
}

const provider = ref(props.providers[0] || '')
const searchQuery = ref('')
const loader = ref('')
const gameVersion = ref('')
const loaderLocked = ref(false)
const versionLocked = ref(false)
const searching = ref(false)
const results = ref([])

const selectedMod = ref(null)
const versions = ref([])
const selectedVersionId = ref('')
const loadingVersions = ref(false)
const installingId = ref(null)
const uninstalling = ref(false)

const selectedVersion = computed(() =>
  versions.value.find((v) => v.id === selectedVersionId.value) || null
)

const installedMatch = computed(() => {
  if (!versions.value.length || !installedFiles.value.length) return null
  const versionFiles = new Set(versions.value.map((v) => v.fileName))
  return installedFiles.value.find((f) => versionFiles.has(f.name)) || null
})

const isSameVersionInstalled = computed(() =>
  !!(installedMatch.value && selectedVersion.value && installedMatch.value.name === selectedVersion.value.fileName)
)

const installedFiles = ref([])
const loadingInstalled = ref(false)
const installedFilter = ref('')
const uploading = ref(false)
const fileInput = ref(null)

function triggerUpload() {
  fileInput.value?.click()
}

async function handleFileUpload(event) {
  const files = Array.from(event.target.files || [])
  event.target.value = ''
  if (!files.length) return

  uploading.value = true
  try {
    for (const file of files) {
      const targetPath = `${props.targetDir}/${file.name}`
      const res = await fetch(`/api/servers/${props.server.id}/file/${encodeURIComponent(targetPath).replace(/%2F/g, '/')}`, {
        method: 'PUT',
        body: file
      })
      if (!res.ok) throw new Error(`HTTP ${res.status}`)
    }
    toast?.success?.(`${files.length} arquivo(s) enviado(s) para ${props.targetDir}/`)
    await loadInstalled()
  } catch (err) {
    toast?.error?.(`Erro ao enviar mod: ${err.message}`)
  } finally {
    uploading.value = false
  }
}

const filteredInstalled = computed(() => {
  const q = installedFilter.value.trim().toLowerCase()
  if (!q) return installedFiles.value
  return installedFiles.value.filter((f) => f.name.toLowerCase().includes(q))
})

async function loadInstalled() {
  loadingInstalled.value = true
  try {
    const res = await props.server.getFile(props.targetDir, true)
    const list = Array.isArray(res) ? res : (res?.files || [])
    installedFiles.value = list.filter((f) => f.isFile && f.name !== '..')
  } catch {
    installedFiles.value = []
  } finally {
    loadingInstalled.value = false
  }
}

async function searchMods() {
  searching.value = true
  selectedMod.value = null
  versions.value = []
  try {
    const params = new URLSearchParams({
      provider: provider.value,
      q: searchQuery.value.trim(),
      limit: '20'
    })
    if (loader.value.trim()) params.set('loader', loader.value.trim().toLowerCase())
    if (gameVersion.value.trim()) params.set('version', gameVersion.value.trim())
    if (provider.value === 'curseforge' && props.curseForgeGameId > 0) {
      params.set('gameId', String(props.curseForgeGameId))
    }

    const res = await fetch(`/api/mods/search?${params.toString()}`)
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    const data = await res.json()
    results.value = data.mods || []
  } catch (err) {
    toast?.error?.(`Erro ao buscar mods: ${err.message}`)
  } finally {
    searching.value = false
  }
}

async function openVersions(mod) {
  selectedMod.value = mod
  loadingVersions.value = true
  versions.value = []
  selectedVersionId.value = ''
  try {
    const params = new URLSearchParams()
    if (loader.value.trim()) params.set('loader', loader.value.trim().toLowerCase())
    if (gameVersion.value.trim()) params.set('version', gameVersion.value.trim())
    if (mod.provider === 'curseforge' && props.curseForgeGameId > 0) {
      params.set('gameId', String(props.curseForgeGameId))
    }

    const res = await fetch(`/api/mods/${mod.provider}/${mod.id}/versions?${params.toString()}`)
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    const data = await res.json()
    versions.value = data.versions || []
    if (versions.value.length > 0) {
      const match = installedFiles.value.find((f) => versions.value.some((v) => v.fileName === f.name))
      const matchedVer = match ? versions.value.find((v) => v.fileName === match.name) : null
      selectedVersionId.value = (matchedVer || versions.value[0]).id
    }
  } catch (err) {
    toast?.error?.(`Erro ao carregar versões: ${err.message}`)
  } finally {
    loadingVersions.value = false
  }
}

async function replaceVersion() {
  if (!selectedVersion.value) return
  if (installedMatch.value && installedMatch.value.name !== selectedVersion.value.fileName) {
    await removeInstalled(installedMatch.value)
  }
  await installVersion(selectedVersion.value)
}

async function uninstallFromModal() {
  if (!installedMatch.value) return
  uninstalling.value = true
  try {
    await removeInstalled(installedMatch.value)
  } finally {
    uninstalling.value = false
  }
}

async function installSingleFile(fileName, url) {
  const res = await fetch(`/api/servers/${props.server.id}/mods/install`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      targetDir: props.targetDir,
      fileName,
      url
    })
  })
  if (!res.ok) throw new Error(`HTTP ${res.status}`)
}

async function installVersion(version) {
  installingId.value = version.id
  try {
    await installSingleFile(version.fileName, version.downloadUrl)

    let depsInstalled = 0
    if (selectedMod.value?.provider === 'modrinth' && version.dependencies?.length) {
      const existing = new Set(installedFiles.value.map((f) => f.name))
      existing.add(version.fileName)
      for (const dep of version.dependencies) {
        if (!dep.projectId) continue
        try {
          const params = new URLSearchParams()
          if (loader.value.trim()) params.set('loader', loader.value.trim().toLowerCase())
          if (gameVersion.value.trim()) params.set('version', gameVersion.value.trim())
          const depRes = await fetch(`/api/mods/modrinth/${dep.projectId}/versions?${params.toString()}`)
          if (!depRes.ok) continue
          const depData = await depRes.json()
          const depVer = (depData.versions || [])[0]
          if (depVer && !existing.has(depVer.fileName)) {
            await installSingleFile(depVer.fileName, depVer.downloadUrl)
            existing.add(depVer.fileName)
            depsInstalled += 1
          }
        } catch {
          // continue installing remaining dependencies
        }
      }
    }

    const depMsg = depsInstalled > 0 ? ` (+${depsInstalled} dependência(s))` : ''
    toast?.success?.(`Mod ${version.fileName} instalado em ${props.targetDir}/${depMsg}`)
    await loadInstalled()
  } catch (err) {
    toast?.error?.(`Erro ao instalar: ${err.message}`)
  } finally {
    installingId.value = null
  }
}

async function toggleInstalled(file) {
  const isDisabled = file.name.endsWith('.disabled')
  const newName = isDisabled ? file.name.slice(0, -'.disabled'.length) : `${file.name}.disabled`
  const oldPath = `${props.targetDir}/${file.name}`
  const newPath = `${props.targetDir}/${newName}`
  try {
    const res = await fetch(`/api/servers/${props.server.id}/file/${encodeURIComponent(oldPath).replace(/%2F/g, '/')}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ target: newPath })
    })
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    toast?.success?.(isDisabled ? `Mod ${newName} ativado` : `Mod ${file.name} desativado`)
    await loadInstalled()
  } catch (err) {
    toast?.error?.(`Erro ao ${isDisabled ? 'ativar' : 'desativar'}: ${err.message}`)
  }
}

async function removeInstalled(file) {
  try {
    const res = await fetch(`/api/servers/${props.server.id}/file/${props.targetDir}/${encodeURIComponent(file.name)}`, {
      method: 'DELETE'
    })
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    toast?.success?.(`Mod ${file.name} removido`)
    await loadInstalled()
  } catch (err) {
    toast?.error?.(`Erro ao remover: ${err.message}`)
  }
}

function detectServerDefaults(rawData) {
  const source = rawData || props.server?.data || {}
  const data = source.data && typeof source.data === 'object' ? source.data : source
  const v = data.version?.value ?? data.mcversion?.value ?? data.gameVersion?.value
  if (typeof v === 'string' && v.trim() && v.toLowerCase() !== 'latest') {
    gameVersion.value = v.trim()
    versionLocked.value = true
  }
  const l = data.modlauncher?.value ?? data.loader?.value ?? data.modloader?.value
  if (typeof l === 'string' && l.trim()) {
    loader.value = l.trim().toLowerCase()
    loaderLocked.value = true
  }
}

watch(
  () => props.server?.data,
  (val) => {
    if (val) detectServerDefaults(val)
  },
  { deep: true, immediate: true }
)

onMounted(async () => {
  if (typeof props.server?.getData === 'function') {
    try {
      const res = await props.server.getData()
      detectServerDefaults(res)
    } catch {
      // ignore if user lacks data scope
    }
  } else {
    detectServerDefaults()
  }
  loadInstalled()
})
</script>

<template>
  <div class="mods-manager">
    <h2>Mods ({{ targetDir }}/)</h2>

    <form v-if="providers.length > 0" class="mods-search" @submit.prevent="searchMods">
      <select v-model="provider" class="mods-provider">
        <option v-for="p in providers" :key="p" :value="p">
          {{ providerLabels[p] || p }}
        </option>
      </select>
      <input v-model="searchQuery" type="text" :placeholder="`Pesquisar mod no ${providerLabels[provider] || provider}...`" />
      <input
        v-if="showLoader"
        v-model="loader"
        type="text"
        :readonly="loaderLocked"
        :class="{ 'is-readonly': loaderLocked }"
        placeholder="Loader (fabric, forge, paper...)"
      />
      <input
        v-if="showVersion"
        v-model="gameVersion"
        type="text"
        :readonly="versionLocked"
        :class="{ 'is-readonly': versionLocked }"
        placeholder="Versão (ex: 1.21.1)"
      />
      <btn type="submit" color="primary" :disabled="searching">
        <icon name="search" />{{ searching ? 'Buscando...' : 'Buscar' }}
      </btn>
    </form>

    <div v-if="recommendedMods.length > 0" class="mods-recommended">
      <h3>Recomendados</h3>
      <div class="mods-results">
        <div v-for="mod in recommendedMods" :key="mod.id" class="mod-card">
          <div class="mod-card-header">
            <div class="mod-icon mod-icon-placeholder">
              <icon name="stats" />
            </div>
            <div class="mod-info">
              <h3 :title="mod.title">{{ mod.title }}</h3>
              <small>{{ mod.provider === 'curseforge' ? 'CurseForge' : 'Modrinth' }} · ID {{ mod.id }}</small>
            </div>
          </div>
          <p class="mod-desc" :title="mod.description">{{ mod.description }}</p>
          <div class="mod-card-footer">
            <btn variant="text" color="primary" @click="openVersions(mod)">Versões / Instalar</btn>
          </div>
        </div>
      </div>
    </div>

    <div v-if="results.length > 0" class="mods-results">
      <div v-for="mod in results" :key="mod.id" class="mod-card">
        <div class="mod-card-header">
          <img v-if="mod.iconUrl" :src="mod.iconUrl" :alt="mod.title" class="mod-icon" />
          <div v-else class="mod-icon mod-icon-placeholder">
            <icon name="cube" />
          </div>
          <div class="mod-info">
            <h3 :title="mod.title">{{ mod.title }}</h3>
            <small>{{ mod.author }} · {{ mod.downloads }} ↓</small>
          </div>
        </div>
        <p class="mod-desc" :title="mod.description">{{ mod.description }}</p>
        <div class="mod-card-footer">
          <btn variant="text" color="primary" @click="openVersions(mod)">Versões</btn>
        </div>
      </div>
    </div>

    <div v-if="selectedMod" class="mod-modal-backdrop" @click.self="selectedMod = null">
      <div class="mod-modal">
        <div class="mod-modal-header">
          <div class="mod-modal-title">
            <img v-if="selectedMod.iconUrl" :src="selectedMod.iconUrl" :alt="selectedMod.title" class="mod-icon" />
            <div v-else class="mod-icon mod-icon-placeholder">
              <icon name="cube" />
            </div>
            <div>
              <h3>{{ selectedMod.title }}</h3>
              <small>por {{ selectedMod.author }} · {{ selectedMod.downloads }} downloads</small>
            </div>
          </div>
          <btn variant="icon" @click="selectedMod = null">
            <icon name="close" />
          </btn>
        </div>
        <div class="mod-modal-body">
          <p class="mod-modal-desc">{{ selectedMod.description }}</p>
          <div v-if="loader || gameVersion" class="mod-modal-filter">
            Compatibilidade: <strong>{{ [loader, gameVersion].filter(Boolean).join(' · ') }}</strong>
          </div>
          <div v-if="installedMatch" class="mod-modal-installed">
            Instalado atualmente: <strong>{{ installedMatch.name }}</strong>
          </div>

          <div v-if="loadingVersions" class="mod-modal-state">Carregando versões compatíveis...</div>
          <div v-else-if="versions.length === 0" class="mod-modal-state">
            Nenhuma versão compatível encontrada com o loader/versão selecionado.
          </div>
          <div v-else class="mod-version-picker">
            <label for="mod-version-select">Versão a instalar</label>
            <select id="mod-version-select" v-model="selectedVersionId">
              <option v-for="v in versions" :key="v.id" :value="v.id">
                {{ v.versionNumber }} — {{ v.fileName }}
                {{ v.loaders?.length ? `(${v.loaders.join(', ')})` : '' }}
              </option>
            </select>
            <small v-if="selectedVersion?.gameVersions?.length">
              Versões do jogo: {{ selectedVersion.gameVersions.join(', ') }}
            </small>
          </div>
        </div>
        <div class="mod-modal-footer">
          <btn variant="text" @click="selectedMod = null">Cancelar</btn>
          <btn
            v-if="installedMatch"
            color="error"
            variant="text"
            :disabled="uninstalling || installingId !== null"
            @click="uninstallFromModal"
          >
            {{ uninstalling ? 'Desinstalando...' : 'Desinstalar' }}
          </btn>
          <btn
            v-if="installedMatch && !isSameVersionInstalled"
            color="primary"
            :disabled="!selectedVersion || installingId !== null || uninstalling"
            @click="replaceVersion"
          >
            {{ installingId ? 'Trocando...' : 'Trocar versão' }}
          </btn>
          <btn
            v-else-if="!installedMatch"
            color="primary"
            :disabled="!selectedVersion || installingId !== null"
            @click="installVersion(selectedVersion)"
          >
            {{ installingId ? 'Instalando...' : 'Instalar' }}
          </btn>
        </div>
      </div>
    </div>

    <div class="mods-installed">
      <div class="installed-header">
        <h3>Instalados em {{ targetDir }}/ ({{ installedFiles.length }})</h3>
        <div class="installed-actions">
          <input
            ref="fileInput"
            type="file"
            multiple
            style="display: none"
            @change="handleFileUpload"
          />
          <btn variant="text" color="primary" :disabled="uploading" @click="triggerUpload">
            <icon name="upload" />{{ uploading ? 'Enviando...' : 'Enviar arquivo' }}
          </btn>
          <input
            v-model="installedFilter"
            type="text"
            class="installed-search"
            placeholder="Filtrar mods instalados..."
          />
          <btn variant="text" :disabled="loadingInstalled" @click="loadInstalled">
            <icon name="refresh" />Atualizar
          </btn>
        </div>
      </div>
      <div v-if="loadingInstalled">Carregando...</div>
      <div v-else-if="installedFiles.length === 0">Nenhum mod instalado ainda.</div>
      <div v-else-if="filteredInstalled.length === 0">Nenhum mod encontrado para "{{ installedFilter }}".</div>
      <div v-else class="installed-list">
        <div v-for="file in filteredInstalled" :key="file.name" class="installed-row" :class="{ 'is-disabled': file.name.endsWith('.disabled') }">
          <div class="installed-name-wrap">
            <span class="installed-name">{{ file.name }}</span>
            <span v-if="file.name.endsWith('.disabled')" class="disabled-badge">Desativado</span>
          </div>
          <div class="installed-row-actions">
            <btn variant="text" @click="toggleInstalled(file)">
              {{ file.name.endsWith('.disabled') ? 'Ativar' : 'Desativar' }}
            </btn>
            <btn color="error" variant="text" @click="removeInstalled(file)">
              <icon name="remove" />Remover
            </btn>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped lang="scss">
.mods-manager {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}

.mods-search {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  select,
  input {
    padding: 0.5rem 0.75rem;
    border-radius: 6px;
    border: 1px solid rgba(255, 255, 255, 0.15);
    background: transparent;
    color: inherit;
    flex: 1;
    min-width: 160px;
  }
  select.mods-provider {
    flex: 0 0 auto;
    min-width: 130px;
  }
  input.is-readonly {
    opacity: 0.7;
    cursor: not-allowed;
    background: rgba(255, 255, 255, 0.04);
  }
}

.mods-results {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 0.75rem;
}

.version-list,
.installed-list {
  display: flex;
  flex-direction: column;
  gap: 0.45rem;
}

.mod-card {
  display: flex;
  flex-direction: column;
  gap: 0.55rem;
  padding: 0.85rem;
  border-radius: 8px;
  border: 1px solid rgba(255, 255, 255, 0.08);
  min-width: 0;
}

.mod-card-header {
  display: flex;
  align-items: center;
  gap: 0.7rem;
  min-width: 0;
}

.mod-icon {
  width: 44px;
  height: 44px;
  border-radius: 6px;
  object-fit: cover;
  flex-shrink: 0;
}

.mod-icon-placeholder {
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(255, 255, 255, 0.06);
  opacity: 0.7;
}

.mod-info {
  flex: 1;
  min-width: 0;
  h3 {
    margin: 0;
    font-size: 0.9rem;
    line-height: 1.25;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  small {
    font-size: 0.72rem;
    opacity: 0.65;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    display: block;
  }
}

.mod-desc {
  margin: 0;
  font-size: 0.78rem;
  opacity: 0.78;
  line-height: 1.3;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.mod-card-footer {
  display: flex;
  justify-content: flex-end;
  margin-top: auto;
}

.mod-modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 1000;
  background: rgba(0, 0, 0, 0.65);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 1rem;
}

.mod-modal {
  width: 100%;
  max-width: 640px;
  max-height: 80vh;
  display: flex;
  flex-direction: column;
  border-radius: 10px;
  border: 1px solid rgba(255, 255, 255, 0.12);
  background: var(--bg-color, #1e1e24);
  overflow: hidden;
}

.mod-modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  padding: 0.85rem 1rem;
  border-bottom: 1px solid rgba(255, 255, 255, 0.08);
  h3 {
    margin: 0;
    font-size: 1rem;
  }
  small {
    opacity: 0.7;
    font-size: 0.75rem;
  }
}

.mod-modal-title {
  display: flex;
  align-items: center;
  gap: 0.65rem;
  min-width: 0;
}

.mod-modal-body {
  padding: 1rem;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.mod-modal-desc {
  margin: 0;
  font-size: 0.9rem;
  line-height: 1.45;
  opacity: 0.88;
}

.mod-modal-filter,
.mod-modal-installed {
  font-size: 0.82rem;
  padding: 0.45rem 0.65rem;
  border-radius: 6px;
  background: rgba(255, 255, 255, 0.05);
}

.mod-modal-state {
  font-size: 0.88rem;
  opacity: 0.75;
}

.mod-version-picker {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  label {
    font-size: 0.85rem;
    font-weight: 600;
  }
  select {
    padding: 0.5rem 0.7rem;
    border-radius: 6px;
    border: 1px solid rgba(255, 255, 255, 0.15);
    background: transparent;
    color: inherit;
    width: 100%;
  }
  small {
    font-size: 0.75rem;
    opacity: 0.65;
  }
}

.mod-modal-footer {
  display: flex;
  justify-content: flex-end;
  align-items: center;
  gap: 0.5rem;
  padding: 0.75rem 1rem;
  border-top: 1px solid rgba(255, 255, 255, 0.08);
}

.version-info {
  display: flex;
  flex-direction: column;
  gap: 0.15rem;
  min-width: 0;
  small {
    opacity: 0.65;
    font-size: 0.75rem;
  }
}

.installed-header {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 0.5rem;
  margin-bottom: 0.5rem;
  h3 {
    margin: 0;
  }
}

.installed-actions {
  display: flex;
  align-items: center;
  gap: 0.4rem;
}

.installed-search {
  padding: 0.35rem 0.6rem;
  border-radius: 6px;
  border: 1px solid rgba(255, 255, 255, 0.15);
  background: transparent;
  color: inherit;
  min-width: 200px;
}

.installed-name-wrap {
  display: flex;
  align-items: center;
  gap: 0.45rem;
  min-width: 0;
}

.installed-name {
  font-size: 0.88rem;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.installed-row.is-disabled .installed-name {
  opacity: 0.55;
  text-decoration: line-through;
}

.disabled-badge {
  font-size: 0.7rem;
  padding: 0.1rem 0.4rem;
  border-radius: 4px;
  background: rgba(255, 193, 7, 0.18);
  color: #ffc107;
  flex-shrink: 0;
}

.installed-row-actions {
  display: flex;
  align-items: center;
  gap: 0.25rem;
  flex-shrink: 0;
}

.version-row,
.installed-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 0.5rem;
  padding: 0.4rem 0.7rem;
  border-radius: 6px;
  border: 1px solid rgba(255, 255, 255, 0.08);
}
</style>
