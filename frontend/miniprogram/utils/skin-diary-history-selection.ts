import type { HistoryListItem } from '../api/skin-diary'

let pendingRecord: HistoryListItem | null = null
let pendingCalendarSelection: SkinDiaryCalendarSelection | null = null
let pendingOpenRecordId = ''

export interface SkinDiaryCalendarSelection {
  diaryDate: string
  records: HistoryListItem[]
}

export function setPendingSkinDiaryHistoryRecord(record: HistoryListItem | null): void {
  pendingRecord = record
}

export function takePendingSkinDiaryHistoryRecord(
  historyRecordId?: string | number | null,
): HistoryListItem | null {
  if (!pendingRecord) return null
  if (
    historyRecordId !== undefined &&
    historyRecordId !== null &&
    String(pendingRecord.historyRecordId) !== String(historyRecordId)
  ) {
    return null
  }

  const record = pendingRecord
  pendingRecord = null
  return record
}

export function setPendingSkinDiaryCalendarSelection(
  selection: SkinDiaryCalendarSelection | null,
): void {
  pendingCalendarSelection = selection
}

export function takePendingSkinDiaryCalendarSelection(): SkinDiaryCalendarSelection | null {
  const selection = pendingCalendarSelection
  pendingCalendarSelection = null
  return selection
}

/** 结果卡打开肌肤日记前记下这条记录，日记页 onShow 时取走。 */
export function setPendingSkinDiaryOpenRecordId(id: string | number | null | undefined): void {
  pendingOpenRecordId = String(id || '').trim()
}

export function takePendingSkinDiaryOpenRecordId(): string {
  const id = pendingOpenRecordId
  pendingOpenRecordId = ''
  return id
}
