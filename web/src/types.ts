export interface Bookmark {
  id: string
  title: string
  url: string
  description: string
  group: string
  order: number
  created_at: string
  updated_at: string
}

export interface BookmarkInput {
  title: string
  url: string
  description: string
  group: string
}

export interface BookmarksResponse {
  bookmarks: Bookmark[]
}

export interface BookmarkFile {
  version: 1
  bookmarks: Bookmark[]
}

export interface ConfigResponse {
  auth_required: boolean
}
