export interface Bookmark {
  id: string
  title: string
  url: string
  description: string
  group: string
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

export interface ConfigResponse {
  editable: boolean
}
