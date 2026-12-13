import { useCallback, useEffect, useRef, useState } from 'react'

interface DraftReceipt {
  scope: string
  signature: string
  savedAt: number
  error?: string
}

export function useDraftAutosave<T>(scope: string, value: T, write: (scope: string, value: T) => Promise<number>) {
  const signature = JSON.stringify(value)
  const latest = useRef({ scope, value, write })
  latest.current = { scope, value, write }
  const confirmed = useRef<DraftReceipt>({ scope: '', signature: '', savedAt: 0 })
  const [receipt, setReceipt] = useState(confirmed.current)
  const pending = useRef<{ scope: string; signature: string; promise: Promise<boolean> } | undefined>(undefined)
  const tail = useRef(Promise.resolve())
  const changeSince = useRef(0)

  const adopt = useCallback((key: string, restored: T, savedAt = 0) => {
    const next = { scope: key, signature: JSON.stringify(restored), savedAt }
    confirmed.current = next
    changeSince.current = 0
    setReceipt(next)
  }, [])

  const flush = useCallback((override?: T) => {
    const current = latest.current
    if (!current.scope) return Promise.resolve(true)
    const next = override === undefined ? current.value : override
    const sig = JSON.stringify(next)
    const queued = pending.current
    if (queued?.scope === current.scope && queued.signature === sig) return queued.promise
    const last = confirmed.current
    if (!queued && last.scope === current.scope && last.signature === sig && !last.error) return Promise.resolve(true)

    const promise = tail.current.then(async () => {
      try {
        const savedAt = await current.write(current.scope, next)
        if (latest.current.scope === current.scope) {
          const ack = { scope: current.scope, signature: sig, savedAt }
          confirmed.current = ack
          setReceipt(ack)
        }
        return true
      } catch (error) {
        if (latest.current.scope === current.scope) {
          const message = (error as { message?: string })?.message ?? String(error)
          const ack = { ...confirmed.current, error: message }
          confirmed.current = ack
          setReceipt(ack)
        }
        return false
      }
    }).finally(() => {
      if (pending.current?.promise === promise) pending.current = undefined
    })
    pending.current = { scope: current.scope, signature: sig, promise }
    tail.current = promise.then(() => {})
    return promise
  }, [])

  const dirty = !!scope && (receipt.scope !== scope || receipt.signature !== signature || !!receipt.error)
  useEffect(() => {
    if (!scope || (receipt.scope === scope && receipt.signature === signature)) return
    const now = Date.now()
    if (!changeSince.current) changeSince.current = now
    const timer = window.setTimeout(() => {
      changeSince.current = 0
      void flush()
    }, Math.max(0, Math.min(1000, changeSince.current + 5000 - now)))
    return () => window.clearTimeout(timer)
  }, [scope, signature, receipt.scope, receipt.signature, flush])

  return { adopt, flush, dirty, receipt }
}
