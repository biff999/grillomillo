import { onBeforeUnmount } from 'vue'

function random(min: number, max: number) {
  return min + Math.random() * (max - min)
}

/**
 * Synthesized rattle of dice in a cup (Web Audio, no sound files).
 * `unlock()` must be called from a tap first: browsers, iOS in particular,
 * keep audio muted until the user has interacted with the page.
 */
export function useDiceSound() {
  let ctx: AudioContext | null = null
  let noise: AudioBuffer | null = null
  let rattleTimer: ReturnType<typeof setTimeout> | undefined

  function unlock() {
    if (!ctx) {
      ctx = new AudioContext()
      noise = ctx.createBuffer(1, Math.round(ctx.sampleRate * 0.1), ctx.sampleRate)
      const data = noise.getChannelData(0)
      for (let i = 0; i < data.length; i++) data[i] = Math.random() * 2 - 1
    }
    if (ctx.state !== 'running') ctx.resume().catch(() => {})
  }

  /** One die hitting the cup wall or the table. */
  function clack(delay = 0, volume = 1) {
    if (!ctx || !noise || ctx.state !== 'running') return
    const t = ctx.currentTime + delay
    const length = random(0.03, 0.07)

    const out = ctx.createGain()
    out.gain.setValueAtTime(0.0001, t)
    out.gain.exponentialRampToValueAtTime(random(0.4, 0.9) * volume, t + 0.002)
    out.gain.exponentialRampToValueAtTime(0.0001, t + length)
    out.connect(ctx.destination)

    // Body of the hit: band-passed noise, muffled a bit by the leather.
    const src = ctx.createBufferSource()
    src.buffer = noise
    const filter = ctx.createBiquadFilter()
    filter.type = 'bandpass'
    filter.frequency.value = random(1200, 3200)
    filter.Q.value = random(3, 8)
    src.connect(filter).connect(out)
    src.start(t, random(0, 0.03), length)

    // Short tone for the hard "click" of the die's edge.
    const osc = ctx.createOscillator()
    osc.frequency.value = random(1800, 3400)
    const oscGain = ctx.createGain()
    oscGain.gain.value = 0.15
    osc.connect(oscGain).connect(out)
    osc.start(t)
    osc.stop(t + length)
  }

  function rattle() {
    clack()
    if (Math.random() < 0.5) clack(random(0.005, 0.025)) // the second die
    rattleTimer = setTimeout(rattle, random(35, 110))
  }

  function start() {
    clearTimeout(rattleTimer)
    rattle()
  }

  /** Ends the rattle with the dice settling on the table. */
  function stop() {
    clearTimeout(rattleTimer)
    rattleTimer = undefined
    clack(0.03, 0.8)
    clack(random(0.1, 0.16), 0.5)
    clack(random(0.2, 0.3), 0.25)
  }

  onBeforeUnmount(() => {
    clearTimeout(rattleTimer)
    ctx?.close()
  })

  return { unlock, start, stop }
}
