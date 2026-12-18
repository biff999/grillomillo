<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useAuthController } from '@/controllers/auth'
import { useGalleriesController } from '@/controllers/galleries'
import GalleryCard from './GalleryCard.vue'
import GalleryForm from './GalleryForm.vue'

const auth = useAuthController()
const galleries = useGalleriesController()

const showForm = ref(false)

function onSaved() {
  showForm.value = false
}

onMounted(galleries.load)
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

    <v-row v-if="galleries.galleries.length">
      <v-col v-for="gallery in galleries.galleries" :key="gallery.id" cols="12" sm="6" lg="4">
        <GalleryCard :gallery="gallery" />
      </v-col>
    </v-row>

    <p v-else class="text-medium-emphasis">Noch keine Galerien vorhanden.</p>
  </div>
</template>
