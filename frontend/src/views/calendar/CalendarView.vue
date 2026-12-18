<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { errorMessage } from '@/api'
import { useEventsController } from '@/controllers/events'
import { useSnackbar } from '@/composables/useSnackbar'
import type { EventDetail, EventStatus } from '@/api'
import EventCard from './EventCard.vue'
import EventForm from './EventForm.vue'

const events = useEventsController()
const snackbar = useSnackbar()

const expanded = ref<number[]>([])
const showForm = ref(false)
const editingEvent = ref<EventDetail | null>(null)
const saving = ref(false)

function startCreate() {
  editingEvent.value = null
  showForm.value = true
}

function startEdit(event: EventDetail) {
  editingEvent.value = event
  showForm.value = true
}

function cancelForm() {
  showForm.value = false
  editingEvent.value = null
}

async function saveEvent(input: { title: string; date: string; description: string | null; location: string | null }) {
  saving.value = true
  try {
    await events.save(input, editingEvent.value?.id)
    cancelForm()
  } catch (err) {
    snackbar.error(errorMessage(err, 'Event konnte nicht gespeichert werden.'))
  } finally {
    saving.value = false
  }
}

async function deleteEvent(id: number) {
  if (!confirm('Event wirklich löschen?')) return
  try {
    await events.remove(id)
  } catch (err) {
    snackbar.error(errorMessage(err, 'Event konnte nicht gelöscht werden.'))
  }
}

async function respond(eventId: number, status: EventStatus) {
  try {
    await events.respond(eventId, status)
  } catch {
    snackbar.error('Antwort konnte nicht gespeichert werden.')
  }
}

function toggleExpand(id: number) {
  const index = expanded.value.indexOf(id)
  if (index === -1) {
    expanded.value.push(id)
  } else {
    expanded.value.splice(index, 1)
  }
}

function isExpanded(id: number) {
  return expanded.value.includes(id)
}

onMounted(events.load)
</script>

<template>
  <div>
    <div class="d-flex justify-space-between align-center mb-4 flex-wrap ga-2">
      <h2 class="text-h5 font-weight-bold">Kalender</h2>
      <v-btn color="primary" prepend-icon="mdi-plus" @click="startCreate">
        Neues Event
      </v-btn>
    </div>

    <EventForm
      v-if="showForm"
      :event="editingEvent"
      :saving="saving"
      @save="saveEvent"
      @cancel="cancelForm"
    />

    <!-- Pending response -->
    <div v-if="events.pendingEvents.length" class="mb-6">
      <div class="text-subtitle-2 text-medium-emphasis text-uppercase mb-3">Antwort ausstehend</div>
      <div class="d-flex flex-column ga-3">
        <EventCard
          v-for="event in events.pendingEvents"
          :key="event.id"
          :event="event"
          :expanded="isExpanded(event.id)"
          @toggle="toggleExpand(event.id)"
          @respond="respond(event.id, $event)"
          @edit="startEdit(event)"
          @delete="deleteEvent(event.id)"
        />
      </div>
    </div>

    <!-- Upcoming (answered) -->
    <div v-if="events.answeredEvents.length" class="mb-6">
      <div class="text-subtitle-2 text-medium-emphasis text-uppercase mb-3">Anstehend</div>
      <div class="d-flex flex-column ga-3">
        <EventCard
          v-for="event in events.answeredEvents"
          :key="event.id"
          :event="event"
          :expanded="isExpanded(event.id)"
          @toggle="toggleExpand(event.id)"
          @respond="respond(event.id, $event)"
          @edit="startEdit(event)"
          @delete="deleteEvent(event.id)"
        />
      </div>
    </div>

    <div v-if="!events.upcomingEvents.length && !showForm" class="text-center text-medium-emphasis pa-8">
      Keine anstehenden Events.
    </div>

    <!-- Past events -->
    <div v-if="events.pastEvents.length">
      <div class="text-subtitle-2 text-medium-emphasis text-uppercase mb-3">Vergangene Events</div>
      <div class="d-flex flex-column ga-3">
        <EventCard
          v-for="event in events.pastEvents"
          :key="event.id"
          :event="event"
          :expanded="isExpanded(event.id)"
          past
          @toggle="toggleExpand(event.id)"
          @respond="respond(event.id, $event)"
        />
      </div>
    </div>
  </div>
</template>
