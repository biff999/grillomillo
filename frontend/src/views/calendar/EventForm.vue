<script setup lang="ts">
import { ref, watch } from 'vue'
import type { EventDetail } from './types'

const props = defineProps<{
  event?: EventDetail | null
  saving: boolean
}>()

const emit = defineEmits<{
  save: [payload: { title: string; date: string; description: string | null; location: string | null }]
  cancel: []
}>()

const formTitle = ref('')
const formDate = ref('')
const formTime = ref('')
const formDescription = ref('')
const formLocation = ref('')
const error = ref('')

watch(
  () => props.event,
  (event) => {
    if (event) {
      const d = new Date(event.date)
      formTitle.value = event.title
      formDate.value = d.toISOString().slice(0, 10)
      const h = d.getHours()
      const m = d.getMinutes()
      formTime.value = h === 0 && m === 0 ? '' : `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}`
      formDescription.value = event.description || ''
      formLocation.value = event.location || ''
    } else {
      formTitle.value = ''
      formDate.value = ''
      formTime.value = ''
      formDescription.value = ''
      formLocation.value = ''
    }
    error.value = ''
  },
  { immediate: true },
)

function submit() {
  if (!formTitle.value.trim() || !formDate.value) {
    error.value = 'Titel und Datum sind erforderlich.'
    return
  }
  const dateStr = formTime.value ? `${formDate.value}T${formTime.value}` : formDate.value
  emit('save', {
    title: formTitle.value.trim(),
    date: dateStr,
    description: formDescription.value.trim() || null,
    location: formLocation.value.trim() || null,
  })
}
</script>

<template>
  <v-card class="mb-6 pa-4">
    <v-card-title class="px-0 pt-0">
      {{ event ? 'Event bearbeiten' : 'Neues Event' }}
    </v-card-title>
    <v-form @submit.prevent="submit">
      <v-text-field
        v-model="formTitle"
        label="Titel"
        prepend-inner-icon="mdi-format-title"
        required
        class="mb-1"
      />
      <v-row>
        <v-col cols="12" sm="6">
          <v-text-field
            v-model="formDate"
            label="Datum"
            type="date"
            prepend-inner-icon="mdi-calendar"
            required
          />
        </v-col>
        <v-col cols="12" sm="6">
          <v-text-field
            v-model="formTime"
            label="Uhrzeit (optional)"
            type="time"
            prepend-inner-icon="mdi-clock-outline"
          />
        </v-col>
      </v-row>
      <v-text-field
        v-model="formLocation"
        label="Ort (optional)"
        prepend-inner-icon="mdi-map-marker-outline"
        class="mb-1"
      />
      <v-textarea
        v-model="formDescription"
        label="Beschreibung (optional)"
        prepend-inner-icon="mdi-text"
        rows="3"
        auto-grow
        class="mb-1"
      />
      <v-alert v-if="error" type="error" density="compact" class="mb-3">{{ error }}</v-alert>
      <div class="d-flex ga-2">
        <v-btn type="submit" color="primary" :loading="saving">
          {{ event ? 'Speichern' : 'Erstellen' }}
        </v-btn>
        <v-btn variant="text" @click="emit('cancel')">Abbrechen</v-btn>
      </div>
    </v-form>
  </v-card>
</template>
