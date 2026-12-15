<script setup lang="ts">
import { ref } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/api'

const auth = useAuthStore()

const emit = defineEmits<{
  saved: []
  cancel: []
}>()

const formUrl = ref('')
const formName = ref('')
const formThumbnail = ref('')
const formDate = ref('')
const formProvider = ref('')
const formTags = ref<string[]>([])
const formTagInput = ref('')
const fetching = ref(false)
const saving = ref(false)
const error = ref('')

async function fetchMetadata() {
  if (!formUrl.value) return
  fetching.value = true
  error.value = ''
  try {
    const { data } = await api.post(
      '/galleries/fetch-metadata',
      { url: formUrl.value },
      { headers: { Authorization: `Bearer ${auth.token}` } },
    )
    formName.value = data.title || ''
    formThumbnail.value = data.thumbnail_url || ''
    formProvider.value = data.provider || ''
  } catch (err: any) {
    error.value = err.response?.data?.error || 'Metadaten konnten nicht abgerufen werden'
  } finally {
    fetching.value = false
  }
}

function addTag() {
  const tag = formTagInput.value.trim()
  if (tag && !formTags.value.includes(tag)) {
    formTags.value.push(tag)
  }
  formTagInput.value = ''
}

function removeTag(tag: string) {
  formTags.value = formTags.value.filter((t) => t !== tag)
}

async function save() {
  if (!formUrl.value || !formDate.value) {
    error.value = 'Link und Datum sind erforderlich'
    return
  }
  saving.value = true
  error.value = ''
  try {
    await api.post(
      '/galleries',
      {
        name: formName.value,
        thumbnail_url: formThumbnail.value,
        external_url: formUrl.value,
        provider: formProvider.value,
        tags: formTags.value,
        source_created_at: formDate.value,
      },
      { headers: { Authorization: `Bearer ${auth.token}` } },
    )
    emit('saved')
  } catch (err: any) {
    error.value = err.response?.data?.error || 'Galerie konnte nicht erstellt werden'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <v-card class="mb-6 pa-4">
    <v-card-title class="px-0 pt-0">Neue Galerie hinzufügen</v-card-title>

    <div class="d-flex flex-column flex-sm-row ga-2 mb-4">
      <v-text-field
        v-model="formUrl"
        label="Link zur Galerie"
        type="url"
        prepend-inner-icon="mdi-link"
        hide-details
        density="comfortable"
      />
      <v-btn
        variant="tonal"
        :loading="fetching"
        :disabled="!formUrl"
        class="align-self-start"
        @click="fetchMetadata"
      >
        Abrufen
      </v-btn>
    </div>

    <div v-if="formName || formThumbnail" class="d-flex flex-column flex-sm-row ga-4 mb-4">
      <v-img
        v-if="formThumbnail"
        :src="formThumbnail"
        max-height="200"
        max-width="300"
        cover
        rounded="md"
      />
      <div class="flex-grow-1 d-flex flex-column ga-2">
        <v-text-field v-model="formName" label="Titel" hide-details density="comfortable" />
        <v-text-field v-model="formThumbnail" label="Vorschaubild-URL" hide-details density="comfortable" />
        <v-text-field v-model="formDate" label="Datum der Galerie" type="date" hide-details density="comfortable" />
        <div class="d-flex ga-2 align-center">
          <v-text-field
            v-model="formTagInput"
            label="Tag eingeben"
            hide-details
            density="comfortable"
            @keydown.enter.prevent="addTag"
          />
          <v-btn icon="mdi-plus" size="small" variant="tonal" @click="addTag" />
        </div>
        <div v-if="formTags.length" class="d-flex flex-wrap ga-1">
          <v-chip
            v-for="tag in formTags"
            :key="tag"
            closable
            size="small"
            @click:close="removeTag(tag)"
          >
            {{ tag }}
          </v-chip>
        </div>
      </div>
    </div>

    <v-alert v-if="error" type="error" density="compact" class="mb-4">{{ error }}</v-alert>

    <div class="d-flex ga-2">
      <v-btn color="primary" :loading="saving" :disabled="!formUrl || !formDate" @click="save">
        Speichern
      </v-btn>
      <v-btn variant="text" @click="emit('cancel')">Abbrechen</v-btn>
    </div>
  </v-card>
</template>
