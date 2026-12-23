<script setup>
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Btn from '@/components/ui/Btn.vue'
import Icon from '@/components/ui/Icon.vue'
import Overlay from '@/components/ui/Overlay.vue'
import TextField from '@/components/ui/TextField.vue'
import Status from './Status.vue'
import Controls from './Controls.vue'

const props = defineProps({
  server: { type: Object, required: true }
})

const { t } = useI18n()
const edit = ref(false)
const name = ref(props.server.name)

async function updateName() {
  await props.server.updateName(name.value)
  edit.value = false
}
</script>

<template>
  <h1 class="server-header">
    <Status :server="server" />
    <span class="name">
      {{ server.name }}
    </span>
    <span v-if="server.type" class="server-type-chip">{{ server.type }}</span>
    <router-link
      v-if="server.public"
      :to="{ name: 'PublicStatus' }"
      class="server-public-chip"
      title="Visível no portal público /status"
    >
      <icon name="stats" /> Público
    </router-link>
    <btn v-if="server.hasScope('server.name.edit')" class="rename" variant="icon" :tooltip="t('servers.EditName')" @click="edit = !edit"><icon name="edit" /></btn>
    <controls :server="server" />
  </h1>
  <overlay v-model="edit" :title="t('servers.EditName')" closable class="server-name">
    <text-field v-model="name" />
    <btn color="primary" @click="updateName()"><icon name="save" />{{ t('common.Save') }}</btn>
  </overlay>
</template>

<style scoped lang="scss">
.server-type-chip {
  font-size: 0.72rem;
  font-weight: 600;
  padding: 0.15rem 0.5rem;
  border-radius: 6px;
  background: rgba(255, 255, 255, 0.08);
  opacity: 0.85;
  vertical-align: middle;
}

.server-public-chip {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
  font-size: 0.72rem;
  font-weight: 600;
  padding: 0.15rem 0.5rem;
  border-radius: 999px;
  color: #60a5fa;
  background: rgba(59, 130, 246, 0.16);
  text-decoration: none;
  vertical-align: middle;
  &:hover {
    background: rgba(59, 130, 246, 0.28);
  }
}
</style>
