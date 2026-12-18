import type { Bookmark, BookmarkFile } from '../types'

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

export function swapBookmarkOrders(
  bookmarks: readonly Bookmark[],
  sourceId: string,
  targetId: string,
): Bookmark[] {
  const source = bookmarks.find((bookmark) => bookmark.id === sourceId)
  const target = bookmarks.find((bookmark) => bookmark.id === targetId)
  if (!source || !target || source.id === target.id) return [...bookmarks]
  return bookmarks
    .map((bookmark) => {
      if (bookmark.id === source.id) return { ...bookmark, order: target.order }
      if (bookmark.id === target.id) return { ...bookmark, order: source.order }
      return bookmark
    })
    .sort((a, b) => a.order - b.order)
}

export function serializeBookmarkFile(bookmarks: readonly Bookmark[]): string {
  return `${JSON.stringify({ version: 1, bookmarks }, null, 2)}\n`
}

function parseBookmark(value: unknown, index: number): Bookmark {
  if (!value || typeof value !== 'object' || Array.isArray(value)) {
    throw new Error(`Bookmark ${index + 1} is invalid.`)
  }
  const item = value as Record<string, unknown>
  if (typeof item.id !== 'string' || !item.id) throw new Error(`Bookmark ${index + 1} is missing id.`)
  for (const key of ['title', 'url'] as const) {
    if (typeof item[key] !== 'string') throw new Error(`Bookmark ${index + 1} is missing ${key}.`)
  }
  const optional = (key: string) => (typeof item[key] === 'string' ? (item[key] as string) : '')
  const order = typeof item.order === 'number' && Number.isInteger(item.order) && item.order > 0 ? item.order : 0
  return {
    id: item.id,
    title: item.title as string,
    url: item.url as string,
    description: optional('description'),
    group: optional('group'),
    order,
    created_at: optional('created_at'),
    updated_at: optional('updated_at'),
  }
}

export function parseBookmarkFile(text: string): BookmarkFile {
  let data: unknown
  try {
    data = JSON.parse(text)
  } catch {
    throw new Error('File is not valid JSON.')
  }
  if (!data || typeof data !== 'object' || Array.isArray(data)) {
    throw new Error('File must contain a JSON object.')
  }
  const file = data as { version?: unknown; bookmarks?: unknown }
  if (file.version !== 1) throw new Error('Unsupported file version.')
  if (!Array.isArray(file.bookmarks)) throw new Error('File must contain a bookmarks array.')
  return { version: 1, bookmarks: file.bookmarks.map(parseBookmark) }
}

export function displayHost(url: string): string {
  try {
    return new URL(url).hostname.replace(/^www\./, '')
  } catch {
    return url
  }
}

export type GroupFilter =
  | { type: 'all' }
  | { type: 'ungrouped' }
  | { type: 'group'; name: string }

export interface GroupChip {
  key: string
  label: string
  count: number
  filter: GroupFilter
}

export function filterByGroup(bookmarks: readonly Bookmark[], filter: GroupFilter): Bookmark[] {
  if (filter.type === 'all') return [...bookmarks]
  if (filter.type === 'ungrouped') return bookmarks.filter((bookmark) => !bookmark.group.trim())
  return bookmarks.filter((bookmark) => bookmark.group.trim() === filter.name)
}

export function groupChips(bookmarks: readonly Bookmark[]): GroupChip[] {
  const groups = groupBookmarks(bookmarks)
  if (groups.length <= 1 && (groups[0]?.name ?? '') === '') return []
  return [
    { key: 'all', label: 'All', count: bookmarks.length, filter: { type: 'all' } },
    ...groups.map((group) => ({
      key: group.name ? `group:${group.name}` : 'ungrouped',
      label: group.name || 'Ungrouped',
      count: group.bookmarks.length,
      filter: (group.name
        ? { type: 'group', name: group.name }
        : { type: 'ungrouped' }) as GroupFilter,
    })),
  ]
}

export function activeGroupFilterKey(filter: GroupFilter): string {
  if (filter.type === 'all') return 'all'
  if (filter.type === 'ungrouped') return 'ungrouped'
  return `group:${filter.name}`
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
