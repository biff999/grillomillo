<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/api'

const auth = useAuthStore()

interface EventResponse {
  event_id: number
  user_id: number
  user_name: string
  status: 'accepted' | 'declined' | 'maybe'
}

interface EventDetail {
  id: number
  title: string
  date: string
  description?: string
  location?: string
  created_by: number
  creator_name: string
  created_at: string
  responses: EventResponse[]
}

const events = ref<EventDetail[]>([])
const expanded = ref<number[]>([])
const showForm = ref(false)
const editingId = ref<number | null>(null)

const formTitle = ref('')
const formDate = ref('')
const formTime = ref('')
const formDescription = ref('')
const formLocation = ref('')
const saving = ref(false)
const error = ref('')

const upcomingEvents = computed(() =>
  events.value.filter((e) => new Date(e.date) >= new Date(new Date().toDateString())),
)

const pastEvents = computed(() =>
  events.value.filter((e) => new Date(e.date) < new Date(new Date().toDateString())),
)

function canEdit(event: EventDetail) {
  return event.created_by === auth.user?.id || auth.isAdmin
}

function myRsvp(event: EventDetail): string | null {
  const r = event.responses?.find((r) => r.user_id === auth.user?.id)
  return r ? r.status : null
}

function myRsvpIcon(event: EventDetail): { icon: string; color: string } {
  const status = myRsvp(event)
  switch (status) {
    case 'accepted':
      return { icon: 'mdi-check-circle', color: 'success' }
    case 'declined':
      return { icon: 'mdi-close-circle', color: 'error' }
    case 'maybe':
      return { icon: 'mdi-help-circle', color: 'warning' }
    default:
      return { icon: 'mdi-calendar-blank', color: 'medium-emphasis' }
  }
}

function rsvpCounts(event: EventDetail) {
  const responses = event.responses || []
  return {
    accepted: responses.filter((r) => r.status === 'accepted').length,
    declined: responses.filter((r) => r.status === 'declined').length,
    maybe: responses.filter((r) => r.status === 'maybe').length,
  }
}

function formatDate(dateStr: string) {
  const d = new Date(dateStr)
  return d.toLocaleDateString('de-DE', { weekday: 'short', day: '2-digit', month: '2-digit', year: 'numeric' })
}

function formatTime(dateStr: string) {
  const d = new Date(dateStr)
  if (d.getHours() === 0 && d.getMinutes() === 0) return ''
  return d.toLocaleTimeString('de-DE', { hour: '2-digit', minute: '2-digit' })
}

function isPast(dateStr: string) {
  return new Date(dateStr) < new Date(new Date().toDateString())
}

async function loadEvents() {
  const { data } = await api.get('/events', {
    headers: { Authorization: `Bearer ${auth.token}` },
  })
  events.value = data || []
}

function startCreate() {
  editingId.value = null
  formTitle.value = ''
  formDate.value = ''
  formTime.value = ''
  formDescription.value = ''
  formLocation.value = ''
  error.value = ''
  showForm.value = true
}

function startEdit(event: EventDetail) {
  editingId.value = event.id
  const d = new Date(event.date)
  formTitle.value = event.title
  formDate.value = d.toISOString().slice(0, 10)
  const h = d.getHours()
  const m = d.getMinutes()
  formTime.value = h === 0 && m === 0 ? '' : `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}`
  formDescription.value = event.description || ''
  formLocation.value = event.location || ''
  error.value = ''
  showForm.value = true
}

function cancelForm() {
  showForm.value = false
  editingId.value = null
}

async function saveEvent() {
  if (!formTitle.value.trim() || !formDate.value) {
    error.value = 'Titel und Datum sind erforderlich.'
    return
  }
  saving.value = true
  error.value = ''

  const dateStr = formTime.value ? `${formDate.value}T${formTime.value}` : formDate.value

  const payload = {
    title: formTitle.value.trim(),
    date: dateStr,
    description: formDescription.value.trim() || null,
    location: formLocation.value.trim() || null,
  }

  try {
    if (editingId.value) {
      await api.put(`/events/${editingId.value}`, payload, {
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

    <!-- Create/Edit form -->
    <v-card v-if="showForm" class="mb-6 pa-4">
      <v-card-title class="px-0 pt-0">
        {{ editingId ? 'Event bearbeiten' : 'Neues Event' }}
      </v-card-title>
      <v-form @submit.prevent="saveEvent">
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
            {{ editingId ? 'Speichern' : 'Erstellen' }}
          </v-btn>
          <v-btn variant="text" @click="cancelForm">Abbrechen</v-btn>
        </div>
      </v-form>
    </v-card>

    <!-- Upcoming events -->
    <div v-if="upcomingEvents.length" class="mb-6">
      <div class="text-subtitle-2 text-medium-emphasis text-uppercase mb-3">Anstehend</div>
      <div class="d-flex flex-column ga-3">
        <v-card v-for="event in upcomingEvents" :key="event.id">
          <v-card-item class="cursor-pointer" @click="toggleExpand(event.id)">
            <template #prepend>
              <v-icon :color="myRsvpIcon(event).color">{{ myRsvpIcon(event).icon }}</v-icon>
            </template>
            <v-card-title class="text-body-1">{{ event.title }}</v-card-title>
            <v-card-subtitle class="text-wrap">
              {{ formatDate(event.date) }}
              <span v-if="formatTime(event.date)"> · {{ formatTime(event.date) }} Uhr</span>
              <br v-if="event.location" />
              <span v-if="event.location">
                <v-icon size="x-small" class="mr-1">mdi-map-marker</v-icon>{{ event.location }}
              </span>
            </v-card-subtitle>
            <template #append>
              <div class="d-flex align-center ga-2">
                <div class="d-flex ga-1">
                  <v-chip v-if="rsvpCounts(event).accepted" size="x-small" color="success" variant="tonal">
                    {{ rsvpCounts(event).accepted }}
                    <v-icon end size="x-small">mdi-check</v-icon>
                  </v-chip>
                  <v-chip v-if="rsvpCounts(event).maybe" size="x-small" color="warning" variant="tonal">
                    {{ rsvpCounts(event).maybe }}
                    <v-icon end size="x-small">mdi-help</v-icon>
                  </v-chip>
                  <v-chip v-if="rsvpCounts(event).declined" size="x-small" color="error" variant="tonal">
                    {{ rsvpCounts(event).declined }}
                    <v-icon end size="x-small">mdi-close</v-icon>
                  </v-chip>
                </div>
                <v-icon>{{ isExpanded(event.id) ? 'mdi-chevron-up' : 'mdi-chevron-down' }}</v-icon>
              </div>
            </template>
          </v-card-item>

          <v-expand-transition>
            <div v-show="isExpanded(event.id)">
              <v-divider />
              <v-card-text>
                <p v-if="event.description" class="mb-3" style="white-space: pre-line">{{ event.description }}</p>
                <p v-if="event.location" class="text-body-2 text-medium-emphasis mb-3">
                  <v-icon size="small" class="mr-1">mdi-map-marker</v-icon>{{ event.location }}
                </p>
                <div class="text-caption text-medium-emphasis mb-3">
                  Erstellt von {{ event.creator_name }}
                </div>

                <!-- RSVP buttons -->
                <div class="d-flex ga-2 mb-4">
                  <v-btn
                    size="small"
                    :variant="myRsvp(event) === 'accepted' ? 'flat' : 'outlined'"
                    :color="myRsvp(event) === 'accepted' ? 'success' : undefined"
                    prepend-icon="mdi-check"
                    @click.stop="respond(event.id, 'accepted')"
                  >
                    Zusage
                  </v-btn>
                  <v-btn
                    size="small"
                    :variant="myRsvp(event) === 'maybe' ? 'flat' : 'outlined'"
                    :color="myRsvp(event) === 'maybe' ? 'warning' : undefined"
                    prepend-icon="mdi-help"
                    @click.stop="respond(event.id, 'maybe')"
                  >
                    Vielleicht
                  </v-btn>
                  <v-btn
                    size="small"
                    :variant="myRsvp(event) === 'declined' ? 'flat' : 'outlined'"
                    :color="myRsvp(event) === 'declined' ? 'error' : undefined"
                    prepend-icon="mdi-close"
                    @click.stop="respond(event.id, 'declined')"
                  >
                    Absage
                  </v-btn>
                </div>

                <!-- Response list -->
                <div v-if="event.responses && event.responses.length" class="mb-3">
                  <div class="text-caption text-medium-emphasis text-uppercase mb-1">Antworten</div>
                  <div class="d-flex flex-wrap ga-1">
                    <v-chip
                      v-for="r in event.responses"
                      :key="r.user_id"
                      size="small"
                      :color="r.status === 'accepted' ? 'success' : r.status === 'maybe' ? 'warning' : 'error'"
                      variant="tonal"
                    >
                      <v-icon start size="x-small">
                        {{ r.status === 'accepted' ? 'mdi-check' : r.status === 'maybe' ? 'mdi-help' : 'mdi-close' }}
                      </v-icon>
                      {{ r.user_name }}
                    </v-chip>
                  </div>
                </div>

                <!-- Edit/Delete -->
                <div v-if="canEdit(event)" class="d-flex ga-2">
                  <v-btn size="small" variant="text" prepend-icon="mdi-pencil" @click.stop="startEdit(event)">
                    Bearbeiten
                  </v-btn>
                  <v-btn size="small" variant="text" color="error" prepend-icon="mdi-delete" @click.stop="deleteEvent(event.id)">
                    Löschen
                  </v-btn>
                </div>
              </v-card-text>
            </div>
          </v-expand-transition>
        </v-card>
      </div>
    </div>

    <div v-else-if="!showForm" class="text-center text-medium-emphasis pa-8">
      Keine anstehenden Events.
    </div>

    <!-- Past events -->
    <div v-if="pastEvents.length">
      <div class="text-subtitle-2 text-medium-emphasis text-uppercase mb-3">Vergangene Events</div>
      <div class="d-flex flex-column ga-3">
        <v-card v-for="event in pastEvents" :key="event.id" variant="tonal">
          <v-card-item class="cursor-pointer" @click="toggleExpand(event.id)">
            <template #prepend>
              <v-icon color="medium-emphasis">mdi-calendar-check</v-icon>
            </template>
            <v-card-title class="text-body-1 text-medium-emphasis">{{ event.title }}</v-card-title>
            <v-card-subtitle class="text-wrap">
              {{ formatDate(event.date) }}
              <span v-if="formatTime(event.date)"> · {{ formatTime(event.date) }} Uhr</span>
              <br v-if="event.location" />
              <span v-if="event.location">
                <v-icon size="x-small" class="mr-1">mdi-map-marker</v-icon>{{ event.location }}
              </span>
            </v-card-subtitle>
            <template #append>
              <v-icon>{{ isExpanded(event.id) ? 'mdi-chevron-up' : 'mdi-chevron-down' }}</v-icon>
            </template>
          </v-card-item>

          <v-expand-transition>
            <div v-show="isExpanded(event.id)">
              <v-divider />
              <v-card-text>
                <p v-if="event.description" class="mb-2" style="white-space: pre-line">{{ event.description }}</p>
                <p v-if="event.location" class="text-body-2 text-medium-emphasis mb-2">
                  <v-icon size="small" class="mr-1">mdi-map-marker</v-icon>{{ event.location }}
                </p>
                <div v-if="event.responses && event.responses.length" class="d-flex flex-wrap ga-1">
                  <v-chip
                    v-for="r in event.responses"
                    :key="r.user_id"
                    size="small"
                    :color="r.status === 'accepted' ? 'success' : r.status === 'maybe' ? 'warning' : 'error'"
                    variant="tonal"
                  >
                    <v-icon start size="x-small">
                      {{ r.status === 'accepted' ? 'mdi-check' : r.status === 'maybe' ? 'mdi-help' : 'mdi-close' }}
                    </v-icon>
                    {{ r.user_name }}
                  </v-chip>
                </div>
              </v-card-text>
            </div>
          </v-expand-transition>
        </v-card>
      </div>
    </div>
  </div>
</template>

<style scoped>
.cursor-pointer {
  cursor: pointer;
}
</style>
