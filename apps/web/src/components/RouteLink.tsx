import type { ComponentProps, MouseEvent } from 'react'

// A link inside the app: a plain click calls onOpen, and "open in a new tab"
// is left to the browser.
export default function RouteLink({ onOpen, ...props }: ComponentProps<'a'> & { href: string; onOpen: () => void }) {
  function onClick(e: MouseEvent) {
    if (e.ctrlKey || e.metaKey || e.shiftKey || e.altKey) return
    e.preventDefault()
    onOpen()
  }
  return <a {...props} onClick={onClick} />
}
