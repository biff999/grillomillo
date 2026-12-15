<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/api'

const auth = useAuthStore()

interface Gallery {
  id: number
  name: string
  thumbnail_url: string
  external_url: string
  provider: string
  tags: string
  source_created_at: string
}

const galleries = ref<Gallery[]>([])
const showForm = ref(false)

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

const editingTagsId = ref<number | null>(null)
const editTags = ref<string[]>([])
const editTagInput = ref('')

async function fetchGalleries() {
  const { data } = await api.get('/galleries', {
    headers: { Authorization: `Bearer ${auth.token}` },
  })
  galleries.value = data || []
}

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

function addFormTag() {
  const tag = formTagInput.value.trim()
  if (tag && !formTags.value.includes(tag)) {
    formTags.value.push(tag)
  }
  formTagInput.value = ''
}

function removeFormTag(tag: string) {
  formTags.value = formTags.value.filter((t) => t !== tag)
}

async function saveGallery() {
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
    resetForm()
    await fetchGalleries()
  } catch (err: any) {
    error.value = err.response?.data?.error || 'Galerie konnte nicht erstellt werden'
  } finally {
    saving.value = false
  }
}

async function deleteGallery(id: number) {
  if (!confirm('Galerie wirklich löschen?')) return
  await api.delete(`/galleries/${id}`, {
    headers: { Authorization: `Bearer ${auth.token}` },
  })
  await fetchGalleries()
}

function startEditTags(gallery: Gallery) {
  editingTagsId.value = gallery.id
  editTags.value = gallery.tags ? gallery.tags.split(',') : []
  editTagInput.value = ''
}

function addEditTag() {
  const tag = editTagInput.value.trim()
  if (tag && !editTags.value.includes(tag)) {
    editTags.value.push(tag)
  }
  editTagInput.value = ''
}

function removeEditTag(tag: string) {
  editTags.value = editTags.value.filter((t) => t !== tag)
}

async function saveEditTags() {
  if (editingTagsId.value === null) return
  await api.put(
    `/galleries/${editingTagsId.value}/tags`,
    { tags: editTags.value },
    { headers: { Authorization: `Bearer ${auth.token}` } },
  )
  editingTagsId.value = null
  await fetchGalleries()
}

function cancelEditTags() {
  editingTagsId.value = null
}

function resetForm() {
  showForm.value = false
  formUrl.value = ''
  formName.value = ''
  formThumbnail.value = ''
  formDate.value = ''
  formProvider.value = ''
  formTags.value = []
  formTagInput.value = ''
  error.value = ''
}

function parseTags(tags: string): string[] {
  return tags ? tags.split(',').filter(Boolean) : []
}

function formatDate(dateStr: string) {
  return new Date(dateStr).toLocaleDateString('de-DE', {
    year: 'numeric',
    month: 'long',
  })
}

onMounted(fetchGalleries)
</script>

<template>
  <div>
    <div class="d-flex justify-space-between align-center mb-4 flex-wrap ga-2">
      <h2 class="text-h5 font-weight-bold">Galerie</h2>
      <v-btn v-if="auth.isAdmin && !showForm" color="primary" prepend-icon="mdi-plus" @click="showForm = true">
        Galerie hinzufügen
      </v-btn>
    </div>

    <!-- Admin add form -->
    <v-card v-if="auth.isAdmin && showForm" class="mb-6 pa-4">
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
          @click="fetchMetadata"
          class="align-self-start"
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
              @keydown.enter.prevent="addFormTag"
            />
            <v-btn icon="mdi-plus" size="small" variant="tonal" @click="addFormTag" />
          </div>
          <div v-if="formTags.length" class="d-flex flex-wrap ga-1">
            <v-chip
              v-for="tag in formTags"
              :key="tag"
              closable
              size="small"
              @click:close="removeFormTag(tag)"
            >
              {{ tag }}
            </v-chip>
          </div>
        </div>
      </div>

      <v-alert v-if="error" type="error" density="compact" class="mb-4">{{ error }}</v-alert>

      <div class="d-flex ga-2">
        <v-btn color="primary" :loading="saving" :disabled="!formUrl || !formDate" @click="saveGallery">
          Speichern
        </v-btn>
        <v-btn variant="text" @click="resetForm">Abbrechen</v-btn>
      </div>
    </v-card>

    <!-- Gallery grid -->
    <v-row v-if="galleries.length">
      <v-col v-for="gallery in galleries" :key="gallery.id" cols="12" sm="6" lg="4">
        <v-card class="gallery-card">
          <a :href="gallery.external_url" target="_blank" rel="noopener" class="text-decoration-none">
            <v-img
              v-if="gallery.thumbnail_url"
              :src="gallery.thumbnail_url"
              :alt="gallery.name"
              height="180"
              cover
            />
            <div v-else class="bg-surface-variant" style="height: 180px" />
            <v-card-item>
              <v-card-title class="text-body-1 font-weight-medium">{{ gallery.name }}</v-card-title>
              <v-card-subtitle>{{ formatDate(gallery.source_created_at) }}</v-card-subtitle>
            </v-card-item>
            <v-card-text v-if="parseTags(gallery.tags).length" class="pt-0">
              <v-chip v-for="tag in parseTags(gallery.tags)" :key="tag" size="x-small" class="mr-1 mb-1">
                {{ tag }}
              </v-chip>
            </v-card-text>
          </a>

          <!-- Inline tag editing -->
          <v-card-text v-if="auth.isAdmin && editingTagsId === gallery.id" @click.stop>
            <div class="d-flex ga-2 align-center mb-2">
              <v-text-field
                v-model="editTagInput"
                label="Tag eingeben"
                hide-details
                density="compact"
                @keydown.enter.prevent="addEditTag"
              />
              <v-btn icon="mdi-plus" size="x-small" variant="tonal" @click="addEditTag" />
            </div>
            <div v-if="editTags.length" class="d-flex flex-wrap ga-1 mb-2">
              <v-chip
                v-for="tag in editTags"
                :key="tag"
                closable
                size="small"
                @click:close="removeEditTag(tag)"
              >
                {{ tag }}
              </v-chip>
            </div>
            <div class="d-flex ga-2">
              <v-btn size="small" color="primary" @click="saveEditTags">Speichern</v-btn>
              <v-btn size="small" variant="text" @click="cancelEditTags">Abbrechen</v-btn>
            </div>
          </v-card-text>

          <!-- Admin actions -->
          <v-card-actions v-if="auth.isAdmin">
            <v-btn
              v-if="editingTagsId !== gallery.id"
              icon="mdi-tag-outline"
              size="small"
              variant="text"
              @click.prevent="startEditTags(gallery)"
              title="Tags bearbeiten"
            />
            <v-spacer />
            <v-btn
              icon="mdi-delete-outline"
              size="small"
              variant="text"
              color="error"
              @click.prevent="deleteGallery(gallery.id)"
              title="Löschen"
            />
          </v-card-actions>
        </v-card>
      </v-col>
    </v-row>

    <p v-else class="text-medium-emphasis">Noch keine Galerien vorhanden.</p>
  </div>
</template>

<style scoped>
.gallery-card a {
  color: inherit;
}
</style>
