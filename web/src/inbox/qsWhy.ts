// What a quantum-safe inbox is: one sheet, from the ready screen, Share, a
// marker's note (marker.ts) and the card of someone writing to an inbox:
// there, from the (i), a short explainer, the About page's answer for more.
// Any element marked data-qs-why="ready" | "inbox" | "sender" opens it, made
// with the page or later (a marker's note).
import { $ } from './dom'
import * as copy from './inboxCopy'

type From = 'ready' | 'inbox' | 'sender'

let wired = false

export function openQsWhy(from: From) {
  const d = $<HTMLDialogElement>('qs-why')
  if (d.open) return
  $('qs-why-title').textContent = copy.QS_TITLE
  const p = (text: string) => Object.assign(document.createElement('p'), { textContent: text })
  $('qs-why-body').replaceChildren(...(from === 'sender' ? copy.QS_SHORT : copy.QS_WHY).map(p))
  d.showModal()
  // The title takes the focus, not the close button: Safari rings a button focused on opening.
  $('qs-why-title').focus()
}

/** Wires the sheet and every way to it, once. */
export function wireQsWhy() {
  if (wired) return
  wired = true
  const d = $<HTMLDialogElement>('qs-why')
  d.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => d.close()))
  d.addEventListener('click', (e) => {
    if (e.target === d) d.close() // click on the backdrop
  })
  document.addEventListener('click', (e) => {
    const b = (e.target as Element | null)?.closest?.<HTMLElement>('[data-qs-why]')
    if (b) openQsWhy(b.dataset.qsWhy as From)
  })
}
