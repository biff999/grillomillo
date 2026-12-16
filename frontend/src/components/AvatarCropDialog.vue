<script setup lang="ts">
import { ref, computed, watch, onBeforeUnmount } from 'vue'
import { cropToJpeg } from '@/utils/avatarImage'

// Lets the user pick a square section of an image: drag to move, zoom with
// the slider, mouse wheel or pinch. Open while `file` is set.
const props = defineProps<{
  file: File | null
  loading?: boolean
}>()

const emit = defineEmits<{
  cancel: []
  confirm: [blob: Blob]
  error: []
}>()

const MAX_ZOOM = 4

const src = ref('')
const imgEl = ref<HTMLImageElement | null>(null)
const viewport = ref<HTMLElement | null>(null)
const natural = ref({ w: 0, h: 0 })
const viewportSize = ref(0)
const zoom = ref(1)
// Point of the image (in image pixels) shown at the center of the viewport.
const center = ref({ x: 0, y: 0 })

const ready = computed(() => natural.value.w > 0 && viewportSize.value > 0)

// Viewport pixels per image pixel. At zoom 1 the short side fills the viewport.
const scale = computed(() =>
  ready.value ? (viewportSize.value / Math.min(natural.value.w, natural.value.h)) * zoom.value : 1,
)

watch(
  () => props.file,
  (file) => {
    if (src.value) URL.revokeObjectURL(src.value)
    src.value = file ? URL.createObjectURL(file) : ''
    natural.value = { w: 0, h: 0 }
    zoom.value = 1
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  if (src.value) URL.revokeObjectURL(src.value)
})

// The viewport is a responsive square; track its rendered width.
watch(viewport, (el, _, onCleanup) => {
  if (!el) return
  const observer = new ResizeObserver(() => (viewportSize.value = el.clientWidth))
  observer.observe(el)
  onCleanup(() => observer.disconnect())
})

function onLoad() {
  const img = imgEl.value!
  natural.value = { w: img.naturalWidth, h: img.naturalHeight }
  center.value = { x: img.naturalWidth / 2, y: img.naturalHeight / 2 }
}

const clamp = (v: number, lo: number, hi: number) => Math.min(Math.max(v, lo), hi)

// Keep the viewport fully covered by the image.
function clampCenter(c: { x: number; y: number }) {
  const half = viewportSize.value / scale.value / 2
  return {
    x: clamp(c.x, half, natural.value.w - half),
    y: clamp(c.y, half, natural.value.h - half),
  }
}

function setZoom(z: number) {
  zoom.value = clamp(z, 1, MAX_ZOOM)
}

watch([zoom, viewportSize], () => {
  if (ready.value) center.value = clampCenter(center.value)
})

const imgStyle = computed(() => {
  const s = scale.value
  const half = viewportSize.value / 2
  return {
    width: `${natural.value.w * s}px`,
    height: `${natural.value.h * s}px`,
    transform: `translate(${half - center.value.x * s}px, ${half - center.value.y * s}px)`,
  }
})

// Pointer handling: one pointer pans, two pointers pinch-zoom.
const pointers = new Map<number, { x: number; y: number }>()
let pinch: { dist: number; zoom: number } | null = null

function pointerDistance() {
  const [a, b] = [...pointers.values()]
  return Math.hypot(a!.x - b!.x, a!.y - b!.y)
}

function onPointerDown(e: PointerEvent) {
  if (!ready.value) return
  ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
  pointers.set(e.pointerId, { x: e.clientX, y: e.clientY })
  pinch = pointers.size === 2 ? { dist: pointerDistance(), zoom: zoom.value } : null
}

function onPointerMove(e: PointerEvent) {
  const prev = pointers.get(e.pointerId)
  if (!prev) return
  const pos = { x: e.clientX, y: e.clientY }
  pointers.set(e.pointerId, pos)

  if (pointers.size === 1) {
    center.value = clampCenter({
      x: center.value.x - (pos.x - prev.x) / scale.value,
      y: center.value.y - (pos.y - prev.y) / scale.value,
    })
  } else if (pointers.size === 2 && pinch && pinch.dist > 0) {
    setZoom((pinch.zoom * pointerDistance()) / pinch.dist)
  }
}

function onPointerUp(e: PointerEvent) {
  pointers.delete(e.pointerId)
  pinch = pointers.size === 2 ? { dist: pointerDistance(), zoom: zoom.value } : null
}

function onWheel(e: WheelEvent) {
  if (ready.value) setZoom(zoom.value * (e.deltaY < 0 ? 1.1 : 1 / 1.1))
}

async function confirm() {
  const side = viewportSize.value / scale.value
  try {
    const blob = await cropToJpeg(imgEl.value!, center.value.x - side / 2, center.value.y - side / 2, side)
    emit('confirm', blob)
  } catch {
    emit('error')
  }
}
</script>

<template>
  <v-dialog :model-value="!!file" max-width="400" persistent>
    <v-card title="Bildausschnitt wählen">
      <v-card-text>
        <div
          ref="viewport"
          class="position-relative overflow-hidden rounded-lg w-100 aspect-square bg-surface-variant touch-none select-none cursor-grab active:cursor-grabbing"
          @pointerdown="onPointerDown"
          @pointermove="onPointerMove"
          @pointerup="onPointerUp"
          @pointercancel="onPointerUp"
          @wheel.prevent="onWheel"
        >
          <img
            v-show="ready"
            ref="imgEl"
            :src="src"
            alt=""
            draggable="false"
            class="position-absolute top-0 left-0 max-w-none pointer-events-none"
            :style="imgStyle"
            @load="onLoad"
            @error="emit('error')"
          />
          <!-- Round mask: everything outside the circle is dimmed -->
          <div
            v-if="ready"
            class="position-absolute inset-0 rounded-circle pointer-events-none shadow-[0_0_0_9999px_rgb(0_0_0/0.5)]"
          />
          <div v-else class="d-flex align-center justify-center fill-height">
            <v-progress-circular indeterminate />
          </div>
        </div>

        <v-slider
          :model-value="zoom"
          :min="1"
          :max="MAX_ZOOM"
          :step="0.01"
          :disabled="!ready"
          prepend-icon="mdi-magnify-minus-outline"
          append-icon="mdi-magnify-plus-outline"
          hide-details
          class="mt-4"
          @update:model-value="setZoom"
          @click:prepend="setZoom(zoom / 1.25)"
          @click:append="setZoom(zoom * 1.25)"
        />
        <div class="text-caption text-medium-emphasis mt-2">
          Bild verschieben, um es auszurichten. Zoomen mit dem Regler oder zwei Fingern.
        </div>
      </v-card-text>

      <v-card-actions>
        <v-spacer />
        <v-btn variant="text" :disabled="loading" @click="emit('cancel')">Abbrechen</v-btn>
        <v-btn color="primary" variant="flat" :loading="loading" :disabled="!ready" @click="confirm">
          Übernehmen
        </v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>
