import type { Bookmark } from '../types'

export interface BookmarkGroup {
  name: string
  bookmarks: Bookmark[]
}

export function isHttpUrl(value: string): boolean {
  const trimmed = value.trim()
  if (!trimmed) return false
  try {
    const url = new URL(trimmed)
    return (url.protocol === 'http:' || url.protocol === 'https:') && url.hostname.length > 0
  } catch {
    return false
  }
}

export function filterBookmarks(bookmarks: readonly Bookmark[], query: string): Bookmark[] {
  const needle = query.trim().toLowerCase()
  if (!needle) return [...bookmarks]
  return bookmarks.filter((bookmark) =>
    [bookmark.title, bookmark.url, bookmark.description, bookmark.group].some((field) =>
      field.toLowerCase().includes(needle),
    ),
  )
}

export function groupBookmarks(bookmarks: readonly Bookmark[]): BookmarkGroup[] {
  const named = new Map<string, Bookmark[]>()
  const ungrouped: Bookmark[] = []

  for (const bookmark of bookmarks) {
    const group = bookmark.group.trim()
    if (!group) {
      ungrouped.push(bookmark)
      continue
    }
    const list = named.get(group)
    if (list) list.push(bookmark)
    else named.set(group, [bookmark])
  }

  const groups: BookmarkGroup[] = [...named.keys()]
    .sort((a, b) => a.localeCompare(b, undefined, { sensitivity: 'base' }))
    .map((name) => ({ name, bookmarks: named.get(name) ?? [] }))

  if (ungrouped.length > 0) groups.push({ name: '', bookmarks: ungrouped })
  return groups
}

export function displayHost(url: string): string {
  try {
    return new URL(url).hostname.replace(/^www\./, '')
  } catch {
    return url
  }
}

export interface TextSegment {
  text: string
  match: boolean
}

export function highlightSegments(text: string, query: string): TextSegment[] {
  const needle = query.trim().toLowerCase()
  if (!needle || !text) return text ? [{ text, match: false }] : []
  const haystack = text.toLowerCase()
  const segments: TextSegment[] = []
  let cursor = 0
  while (cursor < text.length) {
    const index = haystack.indexOf(needle, cursor)
    if (index === -1) {
      segments.push({ text: text.slice(cursor), match: false })
      break
    }
    if (index > cursor) segments.push({ text: text.slice(cursor, index), match: false })
    segments.push({ text: text.slice(index, index + needle.length), match: true })
    cursor = index + needle.length
  }
  return segments
}

export function bookmarkInitial(title: string): string {
  const first = [...title.trim()][0] ?? '?'
  return first.toUpperCase()
}

export function hueFromText(value: string): number {
  let hash = 0
  for (let i = 0; i < value.length; i++) hash = (hash * 31 + value.charCodeAt(i)) | 0
  return Math.abs(hash) % 360
}
