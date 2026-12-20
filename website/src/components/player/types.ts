// The data shapes of a story, as the extract writes them into src/data/guides/<id>.json
// (website/scripts/story.ts) and as the Player reads them. See .player-spec.md.

export type Frame = [ms: number, text: string]
export type Series = [ms: number, value: number][]
export type DiffLine = { t: ' ' | '+' | '-' | '…'; s: string }

export type TranscriptEdit = { file: string; diff: string }
export type TranscriptTurn = { role: 'user' | 'assistant'; text: string; edits?: TranscriptEdit[] }
export type TranscriptMeta = { id: string; tool: string; tool_version?: string; model?: string; recorded?: string; sample: boolean }

export type Beat =
  | { k: 'say'; text: string; html?: string }
  | { k: 'prompt'; text: string; transcript: string }
  | { k: 'reply'; text: string; edits?: TranscriptEdit[]; transcript: string }
  | { k: 'code'; file: string; from?: string; lines: DiffLine[]; added: number; removed: number }
  | {
      k: 'run'; session: string; step: number; show: string; out: string; exit: number | null; recorded: boolean
      varies?: boolean; frames: Frame[]; gauges: Record<string, Series>
    }
  | { k: 'fail'; text: string }
  | { k: 'pause'; ask: string; html?: string; options: { label: string; goto: string }[] }
  | { k: 'gauge'; name: string; series: Series }
  | { k: 'note'; text: string; html?: string }

export type Chapter = { id: string; title: string; branch?: boolean; next?: string; beats: Beat[] }
export type Story = { title: string; page?: string; chapters: Chapter[]; transcripts: Record<string, TranscriptMeta> }
