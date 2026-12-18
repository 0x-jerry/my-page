import { describe, expect, it } from 'vitest'
import { displayHost, filterBookmarks, groupBookmarks, highlightSegments, isHttpUrl } from '../src/helpers/bookmarks'
import type { Bookmark } from '../src/types'

function bookmark(id: string, title: string, group = '', extra: Partial<Bookmark> = {}): Bookmark {
  return {
    id,
    title,
    url: `https://example.com/${id}`,
    description: '',
    group,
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
