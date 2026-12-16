<script setup lang="ts">
import { ref, computed, watch, onBeforeUnmount } from 'vue'
import { useShake } from '@/composables/useShake'
import { useSnackbar } from '@/composables/useSnackbar'
import { useDiceSound } from '@/composables/useDiceSound'
import DiceCup from './DiceCup.vue'

const snackbar = useSnackbar()

const started = ref(false)
const dice = ref<[number, number] | null>(null)
const lifted = ref(false)
// Dice appear as soon as the cup goes up, but only disappear once it is fully down again.
const diceVisible = ref(false)

watch(lifted, (isLifted) => {
  if (isLifted) diceVisible.value = true
})

function onCupTransitionEnd() {
  if (!lifted.value) diceVisible.value = false
}

const { shaking, start } = useShake(roll)

// The roll button plays the same cup animation as shaking for this long.
const BUTTON_ROLL_MS = 800
const buttonRolling = ref(false)
let buttonRollTimer: ReturnType<typeof setTimeout> | undefined

const rolling = computed(() => shaking.value || buttonRolling.value)

// Rolling with the cup up puts it back down.
const sound = useDiceSound()

watch(rolling, (isRolling) => {
  if (isRolling) {
    lifted.value = false
    sound.start()
  } else {
    sound.stop()
  }
})

// Meiern reads the higher die first, so show it on the left.
const sortedDice = computed(() => (dice.value ? [...dice.value].sort((a, b) => b - a) : []))

const hint = computed(() => {
  if (rolling.value) return 'Wird gewürfelt …'
  if (!dice.value) return 'Handy kräftig schütteln zum Würfeln'
  if (lifted.value) return 'Becher antippen zum Zudecken'
  return 'Becher antippen zum Anschauen'
})

function rollDie() {
  return Math.floor(Math.random() * 6) + 1
}

function roll() {
  dice.value = [rollDie(), rollDie()]
  lifted.value = false
  // New dice must never show before the cup is lifted again.
  diceVisible.value = false
  navigator.vibrate?.(80)
}

function rollByButton() {
  sound.unlock()
  buttonRolling.value = true
  buttonRollTimer = setTimeout(() => {
    buttonRolling.value = false
    roll()
  }, BUTTON_ROLL_MS)
}

function toggleCup() {
  // iOS suspends audio when the app goes to the background; any tap brings it back.
  sound.unlock()
  if (lifted.value) lifted.value = false
  else if (dice.value && !rolling.value) lifted.value = true
}

// Keep the screen on while the phone is passed around.
let wakeLock: WakeLockSentinel | null = null

async function requestWakeLock() {
  try {
    wakeLock = (await navigator.wakeLock?.request('screen')) ?? null
  } catch {
    // Not supported or refused; the game works without it.
  }
}

function onVisibilityChange() {
  if (document.visibilityState === 'visible' && started.value) requestWakeLock()
}

document.addEventListener('visibilitychange', onVisibilityChange)

onBeforeUnmount(() => {
  document.removeEventListener('visibilitychange', onVisibilityChange)
  clearTimeout(buttonRollTimer)
  wakeLock?.release()
})

async function startGame() {
  // Before the await: iOS only allows audio when started directly by the tap.
  sound.unlock()
  const result = await start()
  if (result === 'denied') {
    snackbar.error('Ohne Zugriff auf die Bewegungssensoren kann nur per Knopf gewürfelt werden.')
  } else if (result === 'unsupported') {
    snackbar.show({ text: 'Dieses Gerät hat keine Bewegungssensoren. Würfle per Knopf.' })
  }
  started.value = true
  requestWakeLock()
}
</script>

<template>
  <div>
    <h2 class="text-h5 font-weight-bold mb-4">Meiern</h2>

    <v-card v-if="!started" max-width="480" class="mx-auto">
      <v-card-text>
        <p class="mb-2">
          Unter dem Becher liegen zwei Würfel. Schüttle das Handy kräftig, um verdeckt zu würfeln.
        </p>
        <p>Tippe auf den Becher, um heimlich nachzuschauen, und nochmals, um ihn wieder zuzudecken.</p>
      </v-card-text>
      <v-card-actions>
        <v-spacer />
        <v-btn color="primary" prepend-icon="mdi-dice-multiple" @click="startGame">Spiel starten</v-btn>
      </v-card-actions>
    </v-card>

    <div v-else class="d-flex flex-column align-center">
      <div
        class="relative h-72 w-64 mt-36 cursor-pointer select-none [-webkit-tap-highlight-color:transparent]"
        @click="toggleCup"
      >
        <!-- Cup shadow: stays on the table, spreads and fades as the cup is lifted. -->
        <div
          :class="[
            'absolute bottom-1 inset-x-2 h-5 rounded-[50%] bg-black transition-[scale,opacity,filter] duration-300',
            lifted ? 'scale-125 opacity-10 blur-lg' : 'opacity-25 blur-[2px]',
            rolling ? 'animate-wiggle-shadow' : '',
          ]"
        />

        <!-- Not rendered while the cup is down, so nothing shows through while it wiggles. -->
        <div v-if="diceVisible" class="absolute bottom-4 inset-x-0 d-flex justify-center ga-2">
          <v-icon
            v-for="(value, i) in sortedDice"
            :key="i"
            :icon="`mdi-dice-${value}`"
            size="96"
          />
        </div>

        <div
          :class="[
            'absolute inset-0 transition-[translate] duration-300 origin-bottom',
            lifted ? '-translate-y-36' : '',
            rolling ? 'animate-wiggle' : '',
          ]"
          @transitionend="onCupTransitionEnd"
        >
          <DiceCup />
        </div>
      </div>

      <p class="text-body-1 text-medium-emphasis mt-6 text-center">{{ hint }}</p>

      <v-btn variant="text" prepend-icon="mdi-dice-multiple" class="mt-4" :disabled="rolling" @click="rollByButton">
        Per Knopf würfeln
      </v-btn>
    </div>
  </div>
</template>
