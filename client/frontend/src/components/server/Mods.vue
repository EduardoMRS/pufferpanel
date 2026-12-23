<script setup>
import { ref, inject, onMounted } from 'vue'
import Btn from '@/components/ui/Btn.vue'
import Icon from '@/components/ui/Icon.vue'

const props = defineProps({
  server: { type: Object, required: true },
  targetDir: { type: String, default: 'mods' },
  providers: { type: Array, default: () => ['modrinth', 'curseforge'] }
})

const toast = inject('toast')

const provider = ref(props.providers[0] || 'modrinth')
const searchQuery = ref('')
const loader = ref('')
const gameVersion = ref('')
const searching = ref(false)
const results = ref([])

const selectedMod = ref(null)
const versions = ref([])
const loadingVersions = ref(false)
const installingId = ref(null)

const installedFiles = ref([])
const loadingInstalled = ref(false)

async function loadInstalled() {
  loadingInstalled.value = true
  try {
    const res = await props.server.getFile(props.targetDir, true)
    const list = Array.isArray(res) ? res : (res?.files || [])
    installedFiles.value = list.filter((f) => !f.isFile === false && f.name !== '..')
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
    if (loader.value.trim()) params.set('loader', loader.value.trim())
    if (gameVersion.value.trim()) params.set('version', gameVersion.value.trim())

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
  try {
    const params = new URLSearchParams()
    if (loader.value.trim()) params.set('loader', loader.value.trim())
    if (gameVersion.value.trim()) params.set('version', gameVersion.value.trim())

    const res = await fetch(`/api/mods/${mod.provider}/${mod.id}/versions?${params.toString()}`)
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    const data = await res.json()
    versions.value = data.versions || []
  } catch (err) {
    toast?.error?.(`Erro ao carregar versões: ${err.message}`)
  } finally {
    loadingVersions.value = false
  }
}

async function installVersion(version) {
  installingId.value = version.id
  try {
    const res = await fetch(`/api/servers/${props.server.id}/mods/install`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        targetDir: props.targetDir,
        fileName: version.fileName,
        url: version.downloadUrl
      })
    })
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    toast?.success?.(`Mod ${version.fileName} instalado em ${props.targetDir}/`)
    await loadInstalled()
  } catch (err) {
    toast?.error?.(`Erro ao instalar: ${err.message}`)
  } finally {
    installingId.value = null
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

onMounted(() => {
  loadInstalled()
})
</script>

<template>
  <div class="mods-manager">
    <h2>Mods ({{ targetDir }}/)</h2>

    <form class="mods-search" @submit.prevent="searchMods">
      <select v-model="provider" class="mods-provider">
        <option v-for="p in providers" :key="p" :value="p">
          {{ p === 'curseforge' ? 'CurseForge' : 'Modrinth' }}
        </option>
      </select>
      <input v-model="searchQuery" type="text" :placeholder="`Pesquisar mod no ${provider === 'curseforge' ? 'CurseForge' : 'Modrinth'}...`" />
      <input v-model="loader" type="text" placeholder="Loader (fabric, forge, paper...)" />
      <input v-model="gameVersion" type="text" placeholder="Versão (ex: 1.21.1)" />
      <btn type="submit" color="primary" :disabled="searching">
        <icon name="search" />{{ searching ? 'Buscando...' : 'Buscar' }}
      </btn>
    </form>

    <div v-if="results.length > 0" class="mods-results">
      <div v-for="mod in results" :key="mod.id" class="mod-card">
        <img v-if="mod.iconUrl" :src="mod.iconUrl" :alt="mod.title" class="mod-icon" />
        <div class="mod-info">
          <h3>{{ mod.title }}</h3>
          <p>{{ mod.description }}</p>
          <small>por {{ mod.author }} · {{ mod.downloads }} downloads</small>
        </div>
        <btn variant="text" color="primary" @click="openVersions(mod)">Versões</btn>
      </div>
    </div>

    <div v-if="selectedMod" class="mod-versions">
      <h3>Versões de {{ selectedMod.title }}</h3>
      <div v-if="loadingVersions">Carregando versões...</div>
      <div v-else-if="versions.length === 0">Nenhuma versão compatível encontrada.</div>
      <div v-else class="version-list">
        <div v-for="v in versions" :key="v.id" class="version-row">
          <div>
            <strong>{{ v.versionNumber }}</strong> — {{ v.fileName }}
            <small v-if="v.loaders?.length">({{ v.loaders.join(', ') }})</small>
          </div>
          <btn
            color="primary"
            :disabled="installingId === v.id"
            @click="installVersion(v)"
          >
            {{ installingId === v.id ? 'Instalando...' : 'Instalar' }}
          </btn>
        </div>
      </div>
    </div>

    <div class="mods-installed">
      <h3>Instalados em {{ targetDir }}/</h3>
      <div v-if="loadingInstalled">Carregando...</div>
      <div v-else-if="installedFiles.length === 0">Nenhum mod instalado ainda.</div>
      <div v-else class="installed-list">
        <div v-for="file in installedFiles" :key="file.name" class="installed-row">
          <span>{{ file.name }}</span>
          <btn color="error" variant="text" @click="removeInstalled(file)">
            <icon name="remove" />Remover
          </btn>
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
}

.mods-results,
.version-list,
.installed-list {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.mod-card {
  display: flex;
  align-items: center;
  gap: 1rem;
  padding: 0.9rem;
  border-radius: 8px;
  border: 1px solid rgba(255, 255, 255, 0.08);
}

.mod-icon {
  width: 48px;
  height: 48px;
  border-radius: 6px;
  object-fit: cover;
}

.mod-info {
  flex: 1;
  h3 {
    margin: 0 0 0.25rem;
    font-size: 1rem;
  }
  p {
    margin: 0 0 0.25rem;
    font-size: 0.9rem;
    opacity: 0.85;
  }
}

.version-row,
.installed-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0.6rem 0.9rem;
  border-radius: 6px;
  border: 1px solid rgba(255, 255, 255, 0.08);
}
</style>
