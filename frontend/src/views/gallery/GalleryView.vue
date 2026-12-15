<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/api'
import type { Gallery } from './types'
import GalleryCard from './GalleryCard.vue'
import GalleryForm from './GalleryForm.vue'

const auth = useAuthStore()

const galleries = ref<Gallery[]>([])
const showForm = ref(false)

async function fetchGalleries() {
  const { data } = await api.get('/galleries', {
    headers: { Authorization: `Bearer ${auth.token}` },
  })
  galleries.value = data || []
}

function onSaved() {
  showForm.value = false
  fetchGalleries()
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

    <GalleryForm
      v-if="auth.isAdmin && showForm"
      @saved="onSaved"
      @cancel="showForm = false"
    />

    <v-row v-if="galleries.length">
      <v-col v-for="gallery in galleries" :key="gallery.id" cols="12" sm="6" lg="4">
        <GalleryCard
          :gallery="gallery"
          @deleted="fetchGalleries"
          @updated="fetchGalleries"
        />
      </v-col>
    </v-row>

    <p v-else class="text-medium-emphasis">Noch keine Galerien vorhanden.</p>
  </div>
</template>
