// Client-side game plugins. Each server game id maps to its UI.
// To add a game: create src/games/<id>/ and register it here.
import type { ComponentType } from 'react'
import type { Member, RoomView } from '../lib/types'
import type { IconName } from '../components/icons'
import { forbiddenWords } from './forbidden-words'
import { blackFlag } from './black-flag'

export type BoardProps<G = any> = {
  room: RoomView<G>
  game: G
  act: (data: Record<string, unknown>) => void
}

export type SettingsProps = {
  settings: Record<string, any>
  onChange: (s: Record<string, any>) => void
  disabled: boolean
  members: Member[]
  hostId: string
  me: string
}

/** One illustrated step of the "how to play" guide. */
export type GuideStep = {
  title: string
  text: string
  /** promo illustration(s): one wide scene, or several side by side */
  art?: string | string[]
  /** labels under side-by-side art */
  captions?: string[]
  /** small labelled icons, e.g. the captain's powers */
  icons?: { icon: IconName; label: string; text: string }[]
  /** small reference tables, e.g. role counts per player count */
  tables?: { title?: string; head: string[]; rows: string[][] }[]
}

export type GameUI = {
  id: string
  Board: ComponentType<BoardProps>
  Settings?: ComponentType<SettingsProps>
  rules: string[]
  /** illustrated how-to-play; falls back to `rules` */
  guide?: GuideStep[]
  /** promo illustration name (see lib/promo.ts) for cards and headers */
  art?: string
}

export const gameUIs: Record<string, GameUI> = {
  [forbiddenWords.id]: forbiddenWords,
  [blackFlag.id]: blackFlag,
}
