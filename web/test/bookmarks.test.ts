import { describe, expect, it } from 'vitest'
import {
  activeGroupFilterKey,
  displayHost,
  filterBookmarks,
  filterByGroup,
  groupBookmarks,
  groupChips,
  highlightSegments,
  isHttpUrl,
  swapBookmarkOrders,
} from '../src/helpers/bookmarks'
import { serializeBookmarkFile, parseBookmarkFile } from '../src/helpers/bookmarks'
import type { Bookmark } from '../src/types'

function bookmark(id: string, title: string, group = '', extra: Partial<Bookmark> = {}): Bookmark {
  return {
    id,
    title,
    url: `https://example.com/${id}`,
    description: '',
    group,
    order: 1,
    created_at: '2025-01-01T00:00:00Z',
    updated_at: '2025-01-01T00:00:00Z',
    ...extra,
  }
}

describe('isHttpUrl', () => {
  it('accepts http and https URLs', () => {
    expect(isHttpUrl('https://example.com')).toBe(true)
    expect(isHttpUrl(' http://example.com/path?q=1 ')).toBe(true)
  })

  it('rejects unsafe or malformed URLs', () => {
    expect(isHttpUrl('')).toBe(false)
    expect(isHttpUrl('example.com')).toBe(false)
    expect(isHttpUrl('javascript:alert(1)')).toBe(false)
    expect(isHttpUrl('file:///etc/passwd')).toBe(false)
    expect(isHttpUrl('https://')).toBe(false)
  })
})

describe('filterBookmarks', () => {
  const list = [
    bookmark('1', 'Docs', 'Work', { description: 'Go reference', url: 'https://go.dev/doc' }),
    bookmark('2', 'Recipes', 'Home', { description: 'Dinner ideas' }),
    bookmark('3', 'News', ''),
  ]

  it('returns all bookmarks for an empty query', () => {
    expect(filterBookmarks(list, '  ')).toEqual(list)
  })

  it('matches title, url, description and group case-insensitively', () => {
    expect(filterBookmarks(list, 'GO').map((b) => b.id)).toEqual(['1'])
    expect(filterBookmarks(list, 'dinner').map((b) => b.id)).toEqual(['2'])
    expect(filterBookmarks(list, 'home').map((b) => b.id)).toEqual(['2'])
    expect(filterBookmarks(list, 'example.com/3').map((b) => b.id)).toEqual(['3'])
  })

  it('returns an empty list when nothing matches', () => {
    expect(filterBookmarks(list, 'missing')).toEqual([])
  })
})

describe('groupBookmarks', () => {
  it('sorts named groups and puts ungrouped last while preserving order', () => {
    const list = [
      bookmark('1', 'One', 'Work'),
      bookmark('2', 'Two', ''),
      bookmark('3', 'Three', 'Home'),
      bookmark('4', 'Four', 'Work'),
      bookmark('5', 'Five', ''),
    ]
    const groups = groupBookmarks(list)
    expect(groups.map((g) => g.name)).toEqual(['Home', 'Work', ''])
    expect(groups[0].bookmarks.map((b) => b.id)).toEqual(['3'])
    expect(groups[1].bookmarks.map((b) => b.id)).toEqual(['1', '4'])
    expect(groups[2].bookmarks.map((b) => b.id)).toEqual(['2', '5'])
  })

  it('returns no groups for an empty list', () => {
    expect(groupBookmarks([])).toEqual([])
  })
})

describe('bookmark file parse and serialize', () => {
  it('round-trips bookmarks', () => {
    const list = [bookmark('1', 'One', 'Work')]
    expect(parseBookmarkFile(serializeBookmarkFile(list))).toEqual({ version: 1, bookmarks: list })
  })

  it('rejects invalid files', () => {
    expect(() => parseBookmarkFile('{')).toThrow('File is not valid JSON.')
    expect(() => parseBookmarkFile('[]')).toThrow('File must contain a JSON object.')
    expect(() => parseBookmarkFile('{"version":2,"bookmarks":[]}')).toThrow('Unsupported file version.')
    expect(() => parseBookmarkFile('{"version":1}')).toThrow('File must contain a bookmarks array.')
    expect(() => parseBookmarkFile('{"version":1,"bookmarks":[{"title":"A","url":"https://example.com"}]}')).toThrow(
      'Bookmark 1 is missing id.',
    )
  })
})

describe('swapBookmarkOrders', () => {
  it('swaps the order of two bookmarks and sorts the result', () => {
    const list = [
      bookmark('1', 'One', '', { order: 1 }),
      bookmark('2', 'Two', '', { order: 2 }),
      bookmark('3', 'Three', '', { order: 3 }),
    ]
    const swapped = swapBookmarkOrders(list, '1', '3')
    expect(swapped.map((b) => b.id)).toEqual(['3', '2', '1'])
    expect(swapped.map((b) => b.order)).toEqual([1, 2, 3])
    expect(swapBookmarkOrders(list, '2', '2').map((b) => b.id)).toEqual(['1', '2', '3'])
    expect(swapBookmarkOrders(list, '1', 'missing').map((b) => b.id)).toEqual(['1', '2', '3'])
  })
})

describe('group filter helpers', () => {
  const list = [
    bookmark('1', 'One', 'Work'),
    bookmark('2', 'Two', ''),
    bookmark('3', 'Three', 'Home'),
  ]

  it('filters by group', () => {
    expect(filterByGroup(list, { type: 'all' }).map((b) => b.id)).toEqual(['1', '2', '3'])
    expect(filterByGroup(list, { type: 'ungrouped' }).map((b) => b.id)).toEqual(['2'])
    expect(filterByGroup(list, { type: 'group', name: 'Work' }).map((b) => b.id)).toEqual(['1'])
  })

  it('builds chips and active key', () => {
    const chips = groupChips(list)
    expect(chips.map((chip) => chip.key)).toEqual(['all', 'group:Home', 'group:Work', 'ungrouped'])
    expect(chips[0]).toEqual({ key: 'all', label: 'All', count: 3, filter: { type: 'all' } })
    expect(activeGroupFilterKey({ type: 'group', name: 'Work' })).toBe('group:Work')
    expect(activeGroupFilterKey({ type: 'ungrouped' })).toBe('ungrouped')
  })

  it('hides chips when all bookmarks are ungrouped', () => {
    expect(groupChips([bookmark('1', 'One')])).toEqual([])
  })
})

describe('displayHost', () => {
  it('strips www and falls back to the raw value', () => {
    expect(displayHost('https://www.example.com/path')).toBe('example.com')
    expect(displayHost('not a url')).toBe('not a url')
  })
})

describe('highlightSegments', () => {
  it('splits text around case-insensitive matches', () => {
    expect(highlightSegments('Go Docs', 'go')).toEqual([
      { text: 'Go', match: true },
      { text: ' Docs', match: false },
    ])
    expect(highlightSegments('a a', 'a')).toEqual([
      { text: 'a', match: true },
      { text: ' ', match: false },
      { text: 'a', match: true },
    ])
  })

  it('returns plain text for an empty query or text', () => {
    expect(highlightSegments('Docs', '  ')).toEqual([{ text: 'Docs', match: false }])
    expect(highlightSegments('', 'docs')).toEqual([])
  })
})
