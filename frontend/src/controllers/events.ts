import { ref, computed } from 'vue'
import { api } from '@/api'
import type { EventDetail, EventInput, EventStatus } from '@/api'
import { saveBlob } from '@/utils/download'
import { defineController } from './defineController'
import { useAuthController } from './auth'

/** Events shown in the "past" section: birthdays stay for 30 days afterwards. */
const PAST_DAYS = 30
const UPCOMING_DAYS = 30

function daysFromToday(offset: number): Date {
  const date = new Date(new Date().toDateString())
  date.setDate(date.getDate() + offset)
  return date
}

export const useEventsController = defineController(() => {
  const auth = useAuthController()

  const events = ref<EventDetail[]>([])

  const today = computed(() => new Date(new Date().toDateString()))
  const inThirtyDays = computed(() => daysFromToday(UPCOMING_DAYS))
  const thirtyDaysAgo = computed(() => daysFromToday(-PAST_DAYS))

  const upcomingEvents = computed(() =>
    events.value.filter((e) => new Date(e.date) >= today.value),
  )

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
        (e.birthday_user_id && new Date(e.date) < inThirtyDays.value) ||
        (!e.birthday_user_id &&
          e.responses?.some((r) => r.user_id === auth.user?.id)),
    ),
  )

  const pastEvents = computed(() =>
    events.value.filter((e) => {
      const date = new Date(e.date)
      if (date >= today.value) return false
      return !e.birthday_user_id || date >= daysFromToday(-PAST_DAYS)
    }),
  )

  async function load() {
    events.value = await api.events.getAll()
  }

  /** Creates the event, or updates `id` when given. */
  async function save(input: EventInput, id?: number) {
    if (id) {
      await api.events.update(id, input)
    } else {
      await api.events.create(input)
    }
    await load()
  }

  async function remove(id: number) {
    await api.events.remove(id)
    await load()
  }

  async function respond(eventId: number, status: EventStatus) {
    const updated = await api.events.respond(eventId, status)
    const index = events.value.findIndex((e) => e.id === eventId)
    if (index !== -1) events.value[index] = updated
  }

  async function downloadIcal(event: EventDetail) {
    const blob = await api.events.getIcal(event.id)
    saveBlob(new Blob([blob], { type: 'text/calendar' }), `event-${event.id}.ics`)
  }

  return {
    events,
    upcomingEvents,
    pendingEvents,
    answeredEvents,
    pastEvents,
    load,
    save,
    remove,
    respond,
    downloadIcal,
  }
})