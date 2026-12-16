<script setup lang="ts">
import { useAuthStore } from '@/stores/auth'
import { api } from '@/api'
import type { EventDetail } from './types'
import UserAvatar from '@/components/UserAvatar.vue'

const props = defineProps<{
  event: EventDetail
  expanded: boolean
  past?: boolean
}>()

const emit = defineEmits<{
  toggle: []
  respond: [status: string]
  edit: []
  delete: []
}>()

const auth = useAuthStore()

const isBirthday = !!props.event.birthday_user_id

function canEdit() {
  if (isBirthday) return false
  return props.event.created_by === auth.user?.id || auth.isAdmin
}

function myRsvp(): string | null {
  const r = props.event.responses?.find((r) => r.user_id === auth.user?.id)
  return r ? r.status : null
}

function myRsvpIcon(): { icon: string; color: string } {
  const status = myRsvp()
  switch (status) {
    case 'accepted':
      return { icon: 'mdi-check-circle', color: 'success' }
    case 'declined':
      return { icon: 'mdi-close-circle', color: 'error' }
    case 'maybe':
      return { icon: 'mdi-help-circle', color: 'warning' }
    default:
      return { icon: 'mdi-calendar-question', color: 'info' }
  }
}

function rsvpCounts() {
  const responses = props.event.responses || []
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

function statusIcon(r: { status: string }) {
  return r.status === 'accepted' ? 'mdi-check' : r.status === 'maybe' ? 'mdi-help' : 'mdi-close'
}

function statusColor(r: { status: string }) {
  return r.status === 'accepted' ? 'success' : r.status === 'maybe' ? 'warning' : 'error'
}

function mapsUrl(location: string) {
  return `https://maps.google.com/?q=${encodeURIComponent(location)}`
}

async function downloadIcal() {
  const { data } = await api.get(`/events/${props.event.id}/ical`, {
    headers: { Authorization: `Bearer ${auth.token}` },
    responseType: 'blob',
  })
  const blob = new Blob([data], { type: 'text/calendar' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `event-${props.event.id}.ics`
  a.click()
  URL.revokeObjectURL(url)
}
</script>

<template>
  <v-card :variant="past ? 'tonal' : undefined">
    <v-card-item class="cursor-pointer" @click="emit('toggle')">
      <template #prepend>
        <v-icon
          v-if="isBirthday"
          color="warning"
          class="mr-3"
        >
          mdi-cake-variant
        </v-icon>
        <v-icon
          v-else-if="past"
          color="medium-emphasis"
          class="mr-3"
        >
          mdi-calendar-check
        </v-icon>
        <v-menu v-else location="bottom start">
          <template #activator="{ props: menuProps }">
            <v-icon
              v-bind="menuProps"
              :color="myRsvpIcon().color"
              class="mr-3 cursor-pointer"
              @click.stop
            >
              {{ myRsvpIcon().icon }}
            </v-icon>
          </template>
          <v-list density="compact">
            <v-list-item
              prepend-icon="mdi-check"
              title="Zusage"
              :active="myRsvp() === 'accepted'"
              @click="emit('respond', 'accepted')"
            />
            <v-list-item
              prepend-icon="mdi-help"
              title="Vielleicht"
              :active="myRsvp() === 'maybe'"
              @click="emit('respond', 'maybe')"
            />
            <v-list-item
              prepend-icon="mdi-close"
              title="Absage"
              :active="myRsvp() === 'declined'"
              @click="emit('respond', 'declined')"
            />
          </v-list>
        </v-menu>
      </template>
      <v-card-title :class="['text-body-1', { 'text-medium-emphasis': past }]">
        {{ event.title }}
      </v-card-title>
      <v-card-subtitle class="text-wrap">
        <span>
          <v-icon size="x-small" class="mr-1">mdi-clock</v-icon>{{ formatDate(event.date) }}
        </span>
        <span v-if="!isBirthday && formatTime(event.date)"> · {{ formatTime(event.date) }} Uhr</span>
        <br v-if="event.location" />
        <span v-if="event.location">
          <v-icon size="x-small" class="mr-1">mdi-map-marker</v-icon>{{ event.location }}
        </span>
      </v-card-subtitle>
      <template #append>
        <div class="d-flex align-center ga-2">
          <div v-if="!past && !isBirthday" class="d-flex ga-1">
            <v-chip v-if="rsvpCounts().accepted" size="x-small" color="success" variant="tonal">
              {{ rsvpCounts().accepted }}
              <v-icon end size="x-small">mdi-check</v-icon>
            </v-chip>
            <v-chip v-if="rsvpCounts().maybe" size="x-small" color="warning" variant="tonal">
              {{ rsvpCounts().maybe }}
              <v-icon end size="x-small">mdi-help</v-icon>
            </v-chip>
            <v-chip v-if="rsvpCounts().declined" size="x-small" color="error" variant="tonal">
              {{ rsvpCounts().declined }}
              <v-icon end size="x-small">mdi-close</v-icon>
            </v-chip>
          </div>
          <v-icon>{{ expanded ? 'mdi-chevron-up' : 'mdi-chevron-down' }}</v-icon>
        </div>
      </template>
    </v-card-item>

    <v-expand-transition>
      <div v-show="expanded">
        <v-divider />
        <v-card-text>
          <div v-if="!past" class="text-caption text-medium-emphasis mb-3">
            {{ isBirthday ? 'Automatisch generiert' : `Erstellt von ${event.creator_name}` }}
          </div>

          <!-- Response list -->
          <div v-if="!isBirthday && event.responses && event.responses.length" class="mb-3">
            <div class="text-caption text-medium-emphasis text-uppercase mb-1">Antworten</div>
            <div class="d-flex flex-wrap ga-1">
              <v-chip
                v-for="r in event.responses"
                :key="r.user_id"
                size="small"
                :color="statusColor(r)"
                variant="tonal"
              >
                <UserAvatar :name="r.user_name" :avatar="r.user_avatar" :size="20" class="ml-n1 mr-2" />
                {{ r.user_name }}
                <v-icon end size="x-small">{{ statusIcon(r) }}</v-icon>
              </v-chip>
            </div>
          </div>

          <div v-if="event.description" class="text-body-1 mb-3 whitespace-pre-line">{{ event.description }}</div>

          <template v-if="!past && !isBirthday">
            <!-- RSVP buttons -->
            <div class="d-flex ga-2 mb-4">
              <v-btn
                size="small"
                :variant="myRsvp() === 'accepted' ? 'flat' : 'outlined'"
                :color="myRsvp() === 'accepted' ? 'success' : undefined"
                prepend-icon="mdi-check"
                @click.stop="emit('respond', 'accepted')"
              >
                Zusage
              </v-btn>
              <v-btn
                size="small"
                :variant="myRsvp() === 'maybe' ? 'flat' : 'outlined'"
                :color="myRsvp() === 'maybe' ? 'warning' : undefined"
                prepend-icon="mdi-help"
                @click.stop="emit('respond', 'maybe')"
              >
                Vielleicht
              </v-btn>
              <v-btn
                size="small"
                :variant="myRsvp() === 'declined' ? 'flat' : 'outlined'"
                :color="myRsvp() === 'declined' ? 'error' : undefined"
                prepend-icon="mdi-close"
                @click.stop="emit('respond', 'declined')"
              >
                Absage
              </v-btn>
            </div>
          </template>

          <!-- Actions -->
          <div class="d-flex flex-wrap ga-2">
            <v-btn size="small" variant="text" prepend-icon="mdi-calendar-export" @click.stop="downloadIcal">
              Zum Kalender hinzufügen
            </v-btn>
            <v-btn
              v-if="event.location"
              size="small"
              variant="text"
              prepend-icon="mdi-map-marker-path"
              :href="mapsUrl(event.location)"
              target="_blank"
              rel="noopener noreferrer"
              @click.stop
            >
              Routenplaner
            </v-btn>
            <template v-if="!past && canEdit()">
              <v-btn size="small" variant="text" prepend-icon="mdi-pencil" @click.stop="emit('edit')">
                Bearbeiten
              </v-btn>
              <v-btn size="small" variant="text" color="error" prepend-icon="mdi-delete" @click.stop="emit('delete')">
                Löschen
              </v-btn>
            </template>
          </div>
        </v-card-text>
      </div>
    </v-expand-transition>
  </v-card>
</template>
