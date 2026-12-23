<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps({
  server: { type: Object, required: true }
})

const { t } = useI18n()

const data = ref({})

let task = null
onMounted(async () => {
  if (await props.server.canQuery()) {
    task = setInterval(async () => {
      data.value = await props.server.getQuery()
    }, 30000)
    data.value = await props.server.getQuery()
  }
})

onUnmounted(() => {
  if (task) clearInterval(task)
})
</script>

<template>
  <div class="query">
    <div v-for="(entry, key) in data" :key="key" :class="key">
      <span class="playerCountText">
        {{ t('servers.NumPlayersOnline', {current: entry.numPlayers, max: entry.maxPlayers}) }}
      </span>
      <progress
        class="playerCountBar"
        :value="entry.numPlayers"
        :max="entry.maxPlayers"
      />
      <div v-if="entry.map" class="map">{{ entry.map }}</div>
      <div v-if="(entry.players || []).length > 0" class="players">
        <div v-for="player in entry.players || []" :key="player" v-text="player" />
      </div>
    </div>
  </div>
</template>