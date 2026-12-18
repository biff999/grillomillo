<script setup lang="ts">
import { ref } from 'vue'
import { errorMessage } from '@/api'
import type { Gallery } from '@/api'
import { useAuthController } from '@/controllers/auth'
import { useGalleriesController } from '@/controllers/galleries'
import { useSnackbar } from '@/composables/useSnackbar'

const props = defineProps<{
  gallery: Gallery
}>()

const auth = useAuthController()
const galleries = useGalleriesController()
const snackbar = useSnackbar()

const editingTags = ref(false)
const editTags = ref<string[]>([])
const editTagInput = ref('')

function parseTags(tags: string): string[] {
  return tags ? tags.split(',').filter(Boolean) : []
}

function formatDate(dateStr: string) {
  return new Date(dateStr).toLocaleDateString('de-DE', {
    year: 'numeric',
    month: 'long',
  })
}

function startEditTags() {
  editingTags.value = true
  editTags.value = props.gallery.tags ? props.gallery.tags.split(',') : []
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
  try {
    await galleries.updateTags(props.gallery.id, editTags.value)
    editingTags.value = false
  } catch (err) {
    snackbar.error(errorMessage(err, 'Tags konnten nicht gespeichert werden.'))
  }
}

async function deleteGallery() {
  if (!confirm('Galerie wirklich löschen?')) return
  try {
    await galleries.remove(props.gallery.id)
  } catch (err) {
    snackbar.error(errorMessage(err, 'Galerie konnte nicht gelöscht werden.'))
  }
}
</script>

<template>
  <v-card>
    <v-card
      :href="gallery.external_url"
      target="_blank"
      rel="noopener"
      variant="flat"
      rounded="0"
    >
      <v-img
        v-if="gallery.thumbnail_url"
        :src="gallery.thumbnail_url"
        :alt="gallery.name"
        height="180"
        cover
      />
      <div v-else class="bg-surface-variant h-45" />
      <v-card-item>
        <v-card-title class="text-body-1 font-weight-medium">{{ gallery.name }}</v-card-title>
        <v-card-subtitle>{{ formatDate(gallery.source_created_at) }}</v-card-subtitle>
      </v-card-item>
      <v-card-text v-if="parseTags(gallery.tags).length" class="pt-0">
        <v-chip v-for="tag in parseTags(gallery.tags)" :key="tag" size="x-small" class="mr-1 mb-1">
          {{ tag }}
        </v-chip>
      </v-card-text>
    </v-card>

    <!-- Inline tag editing -->
    <v-card-text v-if="auth.isAdmin && editingTags" @click.stop>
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
        <v-btn size="small" variant="text" @click="editingTags = false">Abbrechen</v-btn>
      </div>
    </v-card-text>

    <!-- Admin actions -->
    <v-card-actions v-if="auth.isAdmin">
      <v-btn
        v-if="!editingTags"
        icon="mdi-tag-outline"
        size="small"
        variant="text"
        color="on-surface-variant"
        title="Tags bearbeiten"
        @click.prevent="startEditTags"
      />
      <v-spacer />
      <v-btn
        icon="mdi-delete-outline"
        size="small"
        variant="text"
        color="error"
        title="Löschen"
        @click.prevent="deleteGallery"
      />
    </v-card-actions>
  </v-card>
</template>
