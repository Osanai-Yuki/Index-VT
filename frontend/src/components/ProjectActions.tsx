import { useEffect, useRef, useState } from 'react'
import { Button, Modal } from './ui/index'
import { apiListRecentProjects, type ProjectKind, type ProjectSave, type RecentProject } from '../wailsapi'

interface ProjectActionsProps {
  kind: ProjectKind
  active: boolean
  disabled: boolean
  save?: ProjectSave
  interrupted?: boolean
  onOpen: (id: string) => Promise<boolean>
  onSave: () => Promise<void>
  onCopy: () => Promise<void>
}

export function ProjectActions({ kind, active, disabled, save, interrupted, onOpen, onSave, onCopy }: ProjectActionsProps) {
  const [open, setOpen] = useState(false)
  const [items, setItems] = useState<RecentProject[]>([])
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const pending = useRef(false)

  const run = async (action: () => Promise<void>) => {
    if (pending.current || disabled) return
    pending.current = true
    setBusy(true)
    try { await action() }
    finally { pending.current = false; setBusy(false) }
  }

  const showRecent = () => run(async () => {
    setOpen(true)
    setItems([])
    setError('')
    try { setItems(await apiListRecentProjects(kind) ?? []) }
    catch (e) { setError((e as { message?: string })?.message ?? String(e)) }
  })

  useEffect(() => {
    if (!active || disabled || !save) return
    const keyDown = (event: KeyboardEvent) => {
      if (!event.ctrlKey || event.key.toLowerCase() !== 's' || event.isComposing || event.keyCode === 229) return
      event.preventDefault()
      if (!open) void run(onSave)
    }
    window.addEventListener('keydown', keyDown)
    return () => window.removeEventListener('keydown', keyDown)
  }, [active, disabled, open, onSave, save])

  return (
    <>
      <Button disabled={disabled || busy} onClick={showRecent}>最近项目</Button>
      {save && (
        <>
          <Button disabled={disabled || busy} onClick={() => run(onSave)}>保存项目</Button>
          {save.error && <Button disabled={disabled || busy} onClick={() => run(onCopy)}>另存项目</Button>}
          <span className={`text-caption ${save.error ? 'text-danger' : 'text-ink2'}`} title={save.error || undefined}>
            {save.error ? `保存失败 · 上次保存至版本 ${save.revision}` : `已保存于 ${timeLabel(save.savedAt)}`}
          </span>
          {interrupted && <span className="text-caption text-warn">已恢复上次中断的项目</span>}
        </>
      )}
      <Modal open={active && open} onClose={() => { if (!busy) setOpen(false) }} title="最近项目" footer={<Button disabled={busy} data-modal-initial="cancel" onClick={() => setOpen(false)}>关闭</Button>}>
        {error && <p role="alert" className="text-danger text-caption">{error}</p>}
        {busy && !items.length && <p className="text-caption text-ink2">正在读取项目…</p>}
        {!busy && !error && items.length === 0 && <p className="text-caption text-ink2">没有已保存的项目</p>}
        <ul className="flex flex-col gap-2 max-h-72 overflow-y-auto">
          {items.map(item => (
            <li key={item.id} className="flex items-center justify-between gap-4 p-2 border border-line">
              <div className="min-w-0">
                <p className="truncate text-body text-ink1" title={item.name}>{item.name}</p>
                <p className="text-caption text-ink2">{new Date(item.savedAt).toLocaleString()}</p>
              </div>
              <Button disabled={busy} aria-label={`打开 ${item.name}`} onClick={() => run(async () => { if (await onOpen(item.id)) setOpen(false) })}>打开</Button>
            </li>
          ))}
        </ul>
      </Modal>
    </>
  )
}

function timeLabel(timestamp: number) {
  return new Date(timestamp).toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' })
}
