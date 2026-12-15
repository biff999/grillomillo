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

// Form state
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

// Tag editing state for existing galleries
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

function removeFormTag(index: number) {
  formTags.value.splice(index, 1)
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

function removeEditTag(index: number) {
  editTags.value.splice(index, 1)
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
    <div class="page-header">
      <h2>Galerie</h2>
      <button v-if="auth.isAdmin && !showForm" class="btn-add" @click="showForm = true">
        + Galerie hinzufügen
      </button>
    </div>

    <!-- Admin add form -->
    <div v-if="auth.isAdmin && showForm" class="add-form">
      <h3>Neue Galerie hinzufügen</h3>

      <div class="fetch-row">
        <input
          v-model="formUrl"
          type="url"
          placeholder="Link zur Galerie einfügen"
          required
        />
        <button @click="fetchMetadata" :disabled="fetching || !formUrl">
          {{ fetching ? 'Wird abgerufen...' : 'Abrufen' }}
        </button>
      </div>

      <!-- Preview after fetch -->
      <div v-if="formName || formThumbnail" class="preview">
        <img
          v-if="formThumbnail"
          :src="formThumbnail"
          alt="Vorschau"
          class="preview-img"
        />
        <div class="preview-fields">
          <label>
            Titel
            <input v-model="formName" type="text" placeholder="Titel der Galerie" />
          </label>
          <label>
            Vorschaubild-URL
            <input v-model="formThumbnail" type="url" placeholder="URL zum Vorschaubild" />
          </label>
          <label>
            Datum der Galerie
            <input v-model="formDate" type="date" required />
          </label>
          <label>
            Tags
            <div class="tag-input-row">
              <input
                v-model="formTagInput"
                type="text"
                placeholder="Tag eingeben"
                @keydown.enter.prevent="addFormTag"
              />
              <button type="button" class="btn-tag-add" @click="addFormTag">+</button>
            </div>
          </label>
          <div v-if="formTags.length" class="tag-list">
            <span v-for="(tag, i) in formTags" :key="i" class="tag">
              {{ tag }}
              <button class="tag-remove" @click="removeFormTag(i)">&times;</button>
            </span>
          </div>
        </div>
      </div>

      <p v-if="error" class="error">{{ error }}</p>

      <div class="form-actions">
        <button class="btn-save" @click="saveGallery" :disabled="saving || !formUrl || !formDate">
          {{ saving ? 'Wird gespeichert...' : 'Speichern' }}
        </button>
        <button class="btn-cancel" @click="resetForm">Abbrechen</button>
      </div>
    </div>

    <!-- Gallery grid -->
    <div v-if="galleries.length" class="gallery-grid">
      <div v-for="gallery in galleries" :key="gallery.id" class="gallery-card">
        <a :href="gallery.external_url" target="_blank" rel="noopener" class="card-link">
          <div class="card-img-wrapper">
            <img
              v-if="gallery.thumbnail_url"
              :src="gallery.thumbnail_url"
              :alt="gallery.name"
              class="card-img"
            />
            <div v-else class="card-img-placeholder"></div>
          </div>
          <div class="card-body">
            <div class="card-title">{{ gallery.name }}</div>
            <div class="card-date">{{ formatDate(gallery.source_created_at) }}</div>
            <div v-if="parseTags(gallery.tags).length" class="card-tags">
              <span v-for="tag in parseTags(gallery.tags)" :key="tag" class="tag tag-display">
                {{ tag }}
              </span>
            </div>
          </div>
        </a>

        <!-- Tag editing inline (admin) -->
        <div v-if="auth.isAdmin && editingTagsId === gallery.id" class="card-tag-edit" @click.stop>
          <div class="tag-input-row">
            <input
              v-model="editTagInput"
              type="text"
              placeholder="Tag eingeben"
              @keydown.enter.prevent="addEditTag"
            />
            <button type="button" class="btn-tag-add" @click="addEditTag">+</button>
          </div>
          <div v-if="editTags.length" class="tag-list">
            <span v-for="(tag, i) in editTags" :key="i" class="tag">
              {{ tag }}
              <button class="tag-remove" @click="removeEditTag(i)">&times;</button>
            </span>
          </div>
          <div class="tag-edit-actions">
            <button class="btn-save-sm" @click="saveEditTags">Speichern</button>
            <button class="btn-cancel-sm" @click="cancelEditTags">Abbrechen</button>
          </div>
        </div>

        <!-- Admin actions -->
        <div v-if="auth.isAdmin" class="card-actions">
          <button
            v-if="editingTagsId !== gallery.id"
            class="card-action-btn"
            @click.prevent="startEditTags(gallery)"
            title="Tags bearbeiten"
          >
            #
          </button>
          <button
            class="card-action-btn card-delete"
            @click.prevent="deleteGallery(gallery.id)"
            title="Löschen"
          >
            &times;
          </button>
        </div>
      </div>
    </div>

    <p v-else class="empty">Noch keine Galerien vorhanden.</p>
  </div>
</template>

<style scoped>
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: var(--space-xl);
  flex-wrap: wrap;
  gap: var(--space-md);
}

.page-header h2 {
  margin: 0;
}

.btn-add {
  padding: var(--space-sm) var(--space-lg);
  background: var(--color-btn-bg);
  color: var(--color-btn-text);
  border: none;
  border-radius: var(--radius-md);
  cursor: pointer;
  font-family: var(--font-family);
  font-weight: var(--font-weight-semibold);
  font-size: var(--font-size-sm);
}

.btn-add:hover {
  background: var(--color-btn-bg-hover);
}

/* Add form */
.add-form {
  background: var(--color-bg-surface);
  padding: var(--space-lg);
  border-radius: var(--radius-lg);
  margin-bottom: var(--space-2xl);
}

.add-form h3 {
  margin: 0 0 var(--space-lg);
}

.fetch-row {
  display: flex;
  flex-direction: column;
  gap: var(--space-sm);
}

.fetch-row input {
  padding: var(--space-md);
  border: 1px solid var(--color-input-border);
  border-radius: var(--radius-md);
  font-size: var(--font-size-base);
  font-family: var(--font-family);
  background: var(--color-input-bg);
  color: var(--color-input-text);
}

.fetch-row button {
  padding: var(--space-md);
  background: var(--color-bg-hover);
  color: var(--color-text);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  cursor: pointer;
  font-family: var(--font-family);
  font-weight: var(--font-weight-semibold);
}

.fetch-row button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

/* Preview */
.preview {
  margin-top: var(--space-lg);
  display: flex;
  flex-direction: column;
  gap: var(--space-lg);
}

.preview-img {
  width: 100%;
  max-height: 200px;
  object-fit: cover;
  border-radius: var(--radius-md);
}

.preview-fields {
  display: flex;
  flex-direction: column;
  gap: var(--space-md);
}

.preview-fields label {
  display: flex;
  flex-direction: column;
  gap: var(--space-xs);
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}

.preview-fields input {
  padding: var(--space-md);
  border: 1px solid var(--color-input-border);
  border-radius: var(--radius-md);
  font-size: var(--font-size-base);
  font-family: var(--font-family);
  background: var(--color-input-bg);
  color: var(--color-input-text);
}

/* Tag input */
.tag-input-row {
  display: flex;
  gap: var(--space-xs);
}

.tag-input-row input {
  flex: 1;
  padding: var(--space-sm) var(--space-md);
  border: 1px solid var(--color-input-border);
  border-radius: var(--radius-md);
  font-size: var(--font-size-sm);
  font-family: var(--font-family);
  background: var(--color-input-bg);
  color: var(--color-input-text);
}

.btn-tag-add {
  padding: var(--space-sm) var(--space-md);
  background: var(--color-bg-hover);
  color: var(--color-text);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  cursor: pointer;
  font-size: var(--font-size-base);
  font-family: var(--font-family);
  line-height: 1;
}

.tag-list {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-xs);
  margin-top: var(--space-xs);
}

.tag {
  display: inline-flex;
  align-items: center;
  gap: var(--space-xs);
  background: var(--color-bg-hover);
  color: var(--color-text);
  padding: var(--space-xs) var(--space-sm);
  border-radius: var(--radius-sm);
  font-size: var(--font-size-xs);
}

.tag-display {
  background: rgba(255, 255, 255, 0.08);
}

.tag-remove {
  background: none;
  border: none;
  color: var(--color-text-muted);
  cursor: pointer;
  font-size: var(--font-size-sm);
  padding: 0;
  line-height: 1;
}

.tag-remove:hover {
  color: var(--color-error);
}

.error {
  color: var(--color-error);
  margin: var(--space-sm) 0 0;
}

.form-actions {
  display: flex;
  gap: var(--space-sm);
  margin-top: var(--space-lg);
}

.btn-save {
  padding: var(--space-md) var(--space-xl);
  background: var(--color-btn-bg);
  color: var(--color-btn-text);
  border: none;
  border-radius: var(--radius-md);
  cursor: pointer;
  font-family: var(--font-family);
  font-weight: var(--font-weight-semibold);
}

.btn-save:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.btn-save:hover:not(:disabled) {
  background: var(--color-btn-bg-hover);
}

.btn-cancel {
  padding: var(--space-md) var(--space-xl);
  background: none;
  color: var(--color-text-muted);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  cursor: pointer;
  font-family: var(--font-family);
}

.btn-cancel:hover {
  color: var(--color-text);
  border-color: var(--color-border-hover);
}

/* Gallery grid */
.gallery-grid {
  display: grid;
  grid-template-columns: 1fr;
  gap: var(--space-lg);
}

.gallery-card {
  position: relative;
  background: var(--color-bg-surface);
  border-radius: var(--radius-lg);
  overflow: hidden;
}

.card-link {
  display: block;
  text-decoration: none;
  color: var(--color-text);
  transition: transform 0.15s, box-shadow 0.15s;
}

.gallery-card:hover .card-link {
  box-shadow: var(--shadow-card);
}

.card-img-wrapper {
  aspect-ratio: 16 / 9;
  overflow: hidden;
}

.card-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.card-img-placeholder {
  width: 100%;
  height: 100%;
  background: var(--color-bg-hover);
}

.card-body {
  padding: var(--space-md) var(--space-lg);
}

.card-title {
  font-weight: var(--font-weight-semibold);
  font-size: var(--font-size-base);
  margin-bottom: var(--space-xs);
}

.card-date {
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}

.card-tags {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-xs);
  margin-top: var(--space-sm);
}

/* Admin actions */
.card-actions {
  position: absolute;
  top: var(--space-sm);
  right: var(--space-sm);
  display: flex;
  gap: var(--space-xs);
  opacity: 0;
  transition: opacity 0.15s;
}

.gallery-card:hover .card-actions {
  opacity: 1;
}

.card-action-btn {
  background: rgba(0, 0, 0, 0.6);
  color: #fff;
  border: none;
  width: 28px;
  height: 28px;
  border-radius: 50%;
  font-size: var(--font-size-base);
  line-height: 1;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
}

.card-action-btn:hover {
  background: rgba(0, 0, 0, 0.8);
}

/* Inline tag editing */
.card-tag-edit {
  padding: var(--space-md) var(--space-lg) var(--space-lg);
  border-top: 1px solid var(--color-border);
}

.tag-edit-actions {
  display: flex;
  gap: var(--space-sm);
  margin-top: var(--space-sm);
}

.btn-save-sm {
  padding: var(--space-xs) var(--space-md);
  background: var(--color-btn-bg);
  color: var(--color-btn-text);
  border: none;
  border-radius: var(--radius-sm);
  cursor: pointer;
  font-family: var(--font-family);
  font-size: var(--font-size-sm);
}

.btn-save-sm:hover {
  background: var(--color-btn-bg-hover);
}

.btn-cancel-sm {
  padding: var(--space-xs) var(--space-md);
  background: none;
  color: var(--color-text-muted);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-sm);
  cursor: pointer;
  font-family: var(--font-family);
  font-size: var(--font-size-sm);
}

.btn-cancel-sm:hover {
  color: var(--color-text);
}

.empty {
  color: var(--color-text-muted);
}

@media (min-width: 640px) {
  .gallery-grid {
    grid-template-columns: repeat(2, 1fr);
  }

  .fetch-row {
    flex-direction: row;
  }

  .fetch-row input {
    flex: 1;
  }

  .preview {
    flex-direction: row;
  }

  .preview-img {
    width: 240px;
    max-height: none;
  }

  .preview-fields {
    flex: 1;
  }
}

@media (min-width: 1024px) {
  .gallery-grid {
    grid-template-columns: repeat(3, 1fr);
  }

  .add-form {
    padding: var(--space-xl);
  }
}
</style>
