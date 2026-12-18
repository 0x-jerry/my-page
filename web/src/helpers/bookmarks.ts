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
