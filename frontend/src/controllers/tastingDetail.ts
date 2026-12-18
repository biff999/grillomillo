import { ref, computed } from 'vue'
import { api } from '@/api'
import type { TastingDetail } from '@/api'
import { defineController } from './defineController'
import { useAuthController } from './auth'

const VOTING_DAYS = 7

export interface ParticipantStat {
  user_id: number
  user_name: string
  user_avatar: string | null
  total: number
  count: number
  votes: { item_name: string; score: number }[]
}

export interface ItemStat {
  id: number
  name: string
  avg: number
  min: number
  max: number
  rank: number
}

/**
 * The tasting currently open in the detail view. One instance per opened
 * tasting; `open(id)` switches it to another one (e.g. another route param).
 */
export const useTastingDetailController = defineController(() => {
  const auth = useAuthController()

  const tasting = ref<TastingDetail | null>(null)
  const myVotes = ref<Record<number, number>>({})

  const isCreator = computed(() => tasting.value?.created_by === auth.user?.id)
  const isParticipant = computed(
    () => tasting.value?.participants.some((p) => p.user_id === auth.user?.id) ?? false,
  )
  const isLocked = computed(() => tasting.value?.locked ?? false)
  const isWriting = computed(() => pendingWrites > 0)

  const participantStats = computed<ParticipantStat[]>(() => {
    if (!tasting.value?.items) return []
    const stats: Record<number, ParticipantStat> = {}
    for (const item of tasting.value.items) {
      if (!item.votes) continue
      for (const vote of item.votes) {
        if (!stats[vote.user_id]) {
          stats[vote.user_id] = {
            user_id: vote.user_id,
            user_name: vote.user_name,
            user_avatar: vote.user_avatar,
            total: 0,
            count: 0,
            votes: [],
          }
        }
        stats[vote.user_id]!.total += vote.score
        stats[vote.user_id]!.count++
        stats[vote.user_id]!.votes.push({ item_name: item.name, score: vote.score })
      }
    }
    return Object.values(stats).sort((a, b) => b.total - a.total)
  })

  const itemStats = computed<ItemStat[]>(() => {
    if (!tasting.value?.items) return []
    return [...tasting.value.items]
      .map((item) => {
        const scores = (item.votes || []).map((v) => v.score)
        return {
          id: item.id,
          name: item.name,
          avg: item.avg_score,
          min: scores.length ? Math.min(...scores) : 0,
          max: scores.length ? Math.max(...scores) : 0,
          rank: item.rank,
        }
      })
      .sort((a, b) => a.rank - b.rank)
  })

  const daysLeft = computed(() => {
    if (!tasting.value) return 0
    const created = new Date(tasting.value.created_at)
    const deadline = new Date(created.getTime() + VOTING_DAYS * 24 * 60 * 60 * 1000)
    return Math.max(0, Math.ceil((deadline.getTime() - Date.now()) / (24 * 60 * 60 * 1000)))
  })

  let tastingId = 0

  /**
   * Write requests in flight. Polling pauses while any is running, and a poll
   * that started before a write is discarded so it can't undo optimistic state.
   */
  let pendingWrites = 0
  let writeSeq = 0

  function apply(data: TastingDetail) {
    tasting.value = data
    for (const item of data.items ?? []) {
      const myVote = item.votes?.find((v) => v.user_id === auth.user?.id)
      if (myVote) myVotes.value[item.id] = myVote.score
    }
  }

  function fetch(): Promise<TastingDetail> {
    return api.tastings.get(tastingId)
  }

  /** Loads `id` (or reloads the current tasting). Throws if it can't be loaded. */
  async function open(id?: number) {
    if (id !== undefined && id !== tastingId) {
      tastingId = id
      tasting.value = null
      myVotes.value = {}
    }
    const data = await fetch()
    apply(data)
  }

  /** Poll refresh. Discarded when a write started in the meantime. */
  async function refresh() {
    const seq = writeSeq
    const data = await fetch()
    if (pendingWrites === 0 && seq === writeSeq) apply(data)
  }

  /**
   * Runs a write, then reloads the tasting. With several writes in flight, only
   * the last one to finish reloads, so earlier reloads can't overwrite the
   * optimistic state of later writes. Rethrows the request's error.
   */
  async function write(request: () => Promise<void>) {
    pendingWrites++
    writeSeq++
    try {
      await request()
    } finally {
      pendingWrites--
    }
    if (pendingWrites === 0) {
      await fetch().then(apply, () => {
        // The reload failed; polling will retry it.
      })
    }
  }

  async function addItem(name: string, price: number | null) {
    await write(() => api.tastings.addItem(tastingId, name, price))
  }

  async function removeItem(itemId: number) {
    await write(() => api.tastings.removeItem(tastingId, itemId))
  }

  async function join() {
    await write(() => api.tastings.join(tastingId))
  }

  async function rate(itemId: number, score: number) {
    myVotes.value[itemId] = score
    await write(() => api.tastings.vote(tastingId, [{ item_id: itemId, score }]))
  }

  return {
    tasting,
    myVotes,
    isCreator,
    isParticipant,
    isLocked,
    isWriting,
    participantStats,
    itemStats,
    daysLeft,
    open,
    refresh,
    addItem,
    removeItem,
    join,
    rate,
  }
})
