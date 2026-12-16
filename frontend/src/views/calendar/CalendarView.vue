<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/api'
import type { EventDetail } from './types'
import EventCard from './EventCard.vue'
import EventForm from './EventForm.vue'

const auth = useAuthStore()

const events = ref<EventDetail[]>([])
const expanded = ref<number[]>([])
const showForm = ref(false)
const editingEvent = ref<EventDetail | null>(null)
const saving = ref(false)
const error = ref('')

const today = computed(() => new Date(new Date().toDateString()))

const upcomingEvents = computed(() =>
  events.value.filter((e) => new Date(e.date) >= today.value),
)

const thirtyDaysFromNow = computed(() => {
  const d = new Date(today.value)
  d.setDate(d.getDate() + 30)
  return d
})

const pendingEvents = computed(() =>
  upcomingEvents.value.filter(
    (e) =>
      !e.birthday_user_id &&
      !e.responses?.some((r) => r.user_id === auth.user?.id),
  ),
)

const answeredEvents = computed(() =>
  upcomingEvents.value.filter(
    (e) =>
      (e.birthday_user_id && new Date(e.date) < thirtyDaysFromNow.value) ||
      (!e.birthday_user_id &&
        e.responses?.some((r) => r.user_id === auth.user?.id)),
  ),
)

const thirtyDaysAgo = computed(() => {
  const d = new Date(today.value)
  d.setDate(d.getDate() - 30)
  return d
})

const pastEvents = computed(() =>
  events.value.filter((e) => {
    const date = new Date(e.date)
    if (date >= today.value) return false
    return !e.birthday_user_id || date >= thirtyDaysAgo.value
  }),
)

async function loadEvents() {
  const { data } = await api.get('/events', {
    headers: { Authorization: `Bearer ${auth.token}` },
  })
  events.value = data || []
}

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

async function saveEvent(payload: { title: string; date: string; description: string | null; location: string | null }) {
  saving.value = true
  error.value = ''
  try {
    if (editingEvent.value) {
      await api.put(`/events/${editingEvent.value.id}`, payload, {
        headers: { Authorization: `Bearer ${auth.token}` },
      })
    } else {
      await api.post('/events', payload, {
        headers: { Authorization: `Bearer ${auth.token}` },
      })
    }
    cancelForm()
    await loadEvents()
  } catch (err: any) {
    error.value = err.response?.data?.error || 'Event konnte nicht gespeichert werden.'
  } finally {
    saving.value = false
  }
}

async function deleteEvent(id: number) {
  if (!confirm('Event wirklich löschen?')) return
  await api.delete(`/events/${id}`, {
    headers: { Authorization: `Bearer ${auth.token}` },
  })
  await loadEvents()
}

async function respond(eventId: number, status: string) {
  try {
    const { data } = await api.put(
      `/events/${eventId}/respond`,
      { status },
      { headers: { Authorization: `Bearer ${auth.token}` } },
    )
    const idx = events.value.findIndex((e) => e.id === eventId)
    if (idx !== -1) {
      events.value[idx] = data
    }
  } catch {
    error.value = 'Antwort konnte nicht gespeichert werden.'
  }
}

function toggleExpand(id: number) {
  const idx = expanded.value.indexOf(id)
  if (idx === -1) {
    expanded.value.push(id)
  } else {
    expanded.value.splice(idx, 1)
  }
}

function isExpanded(id: number) {
  return expanded.value.includes(id)
}

onMounted(loadEvents)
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

    <v-alert v-if="error" type="error" density="compact" closable class="mb-4" @click:close="error = ''">
      {{ error }}
    </v-alert>

    <!-- Pending response -->
    <div v-if="pendingEvents.length" class="mb-6">
      <div class="text-subtitle-2 text-medium-emphasis text-uppercase mb-3">Antwort ausstehend</div>
      <div class="d-flex flex-column ga-3">
        <EventCard
          v-for="event in pendingEvents"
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
    <div v-if="answeredEvents.length" class="mb-6">
      <div class="text-subtitle-2 text-medium-emphasis text-uppercase mb-3">Anstehend</div>
      <div class="d-flex flex-column ga-3">
        <EventCard
          v-for="event in answeredEvents"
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

    <div v-if="!upcomingEvents.length && !showForm" class="text-center text-medium-emphasis pa-8">
      Keine anstehenden Events.
    </div>

    <!-- Past events -->
    <div v-if="pastEvents.length">
      <div class="text-subtitle-2 text-medium-emphasis text-uppercase mb-3">Vergangene Events</div>
      <div class="d-flex flex-column ga-3">
        <EventCard
          v-for="event in pastEvents"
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
