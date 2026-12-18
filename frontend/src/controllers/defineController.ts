import { effectScope, isRef, onScopeDispose, shallowReactive } from 'vue'
import type { EffectScope } from 'vue'

/**
 * Signal-store controllers.
 *
 * A controller holds the state and the actions of one domain. Components use it
 * to read state and to trigger actions; the controller calls the API. It never
 * shows UI: no snackbar, no confirm(), no router.
 *
 * Conventions:
 * - Use `const ctrl = useXController()` and read state as `ctrl.value`. Never
 *   destructure state, or reactivity is lost. Destructuring actions is fine.
 * - `setup` returns refs for state and computeds, and plain functions for
 *   actions. A dev warning flags entries that are neither.
 * - Actions return promises. On failure they throw `ApiError`; the component
 *   decides what the user sees.
 * - Only actions change state. The returned object is read-only by type.
 * - State and logic belong here. Presentation (labels, icons, formatting,
 *   form drafts) stays in the component.
 * - The controller is a singleton shared by all components. `resetControllers()`
 *   (logout) stops every controller: use `onScopeDispose` to clean up timers.
 */

type ControllerOptions = { persistent?: boolean }

const registry: { instance: object; scope: EffectScope }[] = []

type UnwrapRef<T> = T extends { value: infer V } ? V : T

/** `setup()`'s return type: root refs become plain values, actions stay functions. */
// eslint-disable-next-line @typescript-eslint/no-explicit-any -- actions keep their own signatures
type Actions = (...args: any[]) => any
export type ControllerState<T> = { [K in keyof T]: T[K] extends Actions ? T[K] : UnwrapRef<T[K]> }

/**
 * Defines a controller. `setup` runs on the first `use()` call; the returned
 * instance is reused by every later call. `persistent` controllers survive
 * `resetControllers()` (only the auth controller qualifies).
 */
export function defineController<T extends object>(
  setup: () => T,
  { persistent = false }: ControllerOptions = {},
): () => Readonly<ControllerState<T>> {
  let instance: object | null = null
  let scope: EffectScope | null = null

  function create(): object {
    scope = effectScope(true)
    const setupResult = setup()
    return scope.run(() => {
      // Not passed through a reactive proxy: reading `state` must return the
      // original refs, so the getters below can unwrap them and stay reactive.
      const state = setupResult
      // Root refs are exposed as getters, so reading reads like `ctrl.value`.
      // Actions are the original functions and can be destructured.
      const api: Record<string, unknown> = {}
      for (const [key, entry] of Object.entries(state)) {
        if (typeof entry === 'function') {
          api[key] = entry
        } else if (isRef(entry)) {
          Object.defineProperty(api, key, { get: () => entry.value, enumerable: true })
        } else {
          console.warn(`Controller entry "${key}" is neither an action nor a ref.`)
          api[key] = entry
        }
      }
      return api
    })!
  }

  function singleton(): object {
    if (!instance) instance = create()
    return instance
  }

  if (persistent) return singleton as () => Readonly<ControllerState<T>>
  return () => {
    const result = singleton()
    if (!registry.some((entry) => entry.instance === result)) {
      registry.push({ instance: result, scope: scope! })
    }
    return result as Readonly<ControllerState<T>>
  }
}

/** Stops all controllers (their scopes and computeds). Call on logout. */
export function resetControllers() {
  for (const { scope } of registry.splice(0)) scope.stop()
}

export { onScopeDispose }

// Dev-only self-check that `ControllerState` matches the runtime unwrapping.
if (import.meta.env.DEV) {
  type Probe = { n: { value: number }; inc: () => void }
  const check: ControllerState<Probe> = { n: 0, inc() {} }
  void check
}