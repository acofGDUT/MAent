import type { HistoryListItem } from '../api/skin-diary'
import {
  collapseSkinDiaryRecordsByDate,
  sortSkinDiaryRecords,
} from './skin-diary-home-selection'

export type SkinDiaryCalendarStatus = 'idle' | 'loading' | 'ready' | 'error'

export interface SkinDiaryCalendarSnapshot {
  total: number
  records: HistoryListItem[]
  recordsByDate: Record<string, HistoryListItem>
  firstAvailableMonth: string | null
  latestRecord: HistoryListItem | null
}

export interface SkinDiaryCalendarDay {
  key: string
  date: string
  label: string
  isPlaceholder: boolean
  isSelected: boolean
  isToday: boolean
  isFuture: boolean
  isDisabled: boolean
  hasRecord: boolean
}

export interface SkinDiaryCalendarHistoryProgress {
  expectedTotal: number
  receivedCount: number
}

export type SkinDiaryRecordNavigationDirection = 'previous' | 'next'

interface ParsedDateKey {
  year: number
  month: number
  day: number
}

function pad2(value: number): string {
  return String(value).padStart(2, '0')
}

function parseDateKey(value: string): ParsedDateKey | null {
  const matched = value.match(/^(\d{4})-(\d{2})-(\d{2})$/)
  if (!matched) return null
  const year = Number(matched[1])
  const month = Number(matched[2])
  const day = Number(matched[3])
  const date = new Date(year, month - 1, day)
  if (
    date.getFullYear() !== year
    || date.getMonth() !== month - 1
    || date.getDate() !== day
  ) {
    return null
  }
  return { year, month, day }
}

function parseMonthKey(value: string): { year: number; month: number } | null {
  const matched = value.match(/^(\d{4})-(\d{2})$/)
  if (!matched) return null
  const year = Number(matched[1])
  const month = Number(matched[2])
  if (month < 1 || month > 12) return null
  return { year, month }
}

export function calendarMonthKey(diaryDate: string): string {
  const parsed = parseDateKey(diaryDate)
  return parsed ? `${parsed.year}-${pad2(parsed.month)}` : ''
}

export function calendarMonthLabel(monthKey: string): string {
  const parsed = parseMonthKey(monthKey)
  return parsed ? `${parsed.year}年${parsed.month}月` : ''
}

export function shiftCalendarMonth(monthKey: string, delta: number): string {
  const parsed = parseMonthKey(monthKey)
  if (!parsed || !Number.isInteger(delta)) return monthKey
  const shifted = new Date(parsed.year, parsed.month - 1 + delta, 1)
  return `${shifted.getFullYear()}-${pad2(shifted.getMonth() + 1)}`
}

export function compareDiaryDates(left: string, right: string): number {
  if (left === right) return 0
  return left < right ? -1 : 1
}

/**
 * 按日记归属日期查找最近一条有记录的日期；中间没有检测的日子直接跳过。
 * previous 返回严格早于当前日期且最接近的一条，next 返回严格晚于当前日期且最接近的一条。
 */
export function findAdjacentSkinDiaryRecord(
  records: HistoryListItem[],
  selectedDate: string,
  direction: SkinDiaryRecordNavigationDirection,
): HistoryListItem | null {
  let adjacent: HistoryListItem | null = null
  for (const record of records) {
    const comparison = compareDiaryDates(record.diaryDate, selectedDate)
    if (direction === 'previous' && comparison < 0) {
      if (!adjacent || compareDiaryDates(record.diaryDate, adjacent.diaryDate) > 0) {
        adjacent = record
      }
    }
    if (direction === 'next' && comparison > 0) {
      if (!adjacent || compareDiaryDates(record.diaryDate, adjacent.diaryDate) < 0) {
        adjacent = record
      }
    }
  }
  return adjacent
}

/**
 * 校验分页 total 在一次日历快照读取期间保持不变，并防止页数据超出声明总数。
 */
export function advanceSkinDiaryCalendarHistoryProgress(
  expectedTotal: number | null,
  receivedCount: number,
  pageLength: number,
  pageTotal: number,
): SkinDiaryCalendarHistoryProgress | null {
  if (
    !Number.isInteger(receivedCount)
    || receivedCount < 0
    || !Number.isInteger(pageLength)
    || pageLength < 0
    || !Number.isInteger(pageTotal)
    || pageTotal < 0
  ) {
    return null
  }
  if (expectedTotal !== null && expectedTotal !== pageTotal) return null
  if (receivedCount + pageLength > pageTotal) return null
  return {
    expectedTotal: pageTotal,
    receivedCount: receivedCount + pageLength,
  }
}

/**
 * 仅在调用方已完成所有历史分页读取后建立日历索引。
 * 返回 null 表示记录 ID 去重后无法与服务端 total 对齐，调用方不得据此判断无记录日期。
 */
export function buildCompleteSkinDiaryCalendarSnapshot(
  records: HistoryListItem[],
  expectedTotal: number,
): SkinDiaryCalendarSnapshot | null {
  if (!Number.isInteger(expectedTotal) || expectedTotal < 0) return null

  const recordsById = new Map<string, HistoryListItem>()
  for (const record of records) {
    const recordId = String(record.historyRecordId).trim()
    if (!recordId || recordsById.has(recordId)) continue
    recordsById.set(recordId, record)
  }
  if (recordsById.size !== expectedTotal) return null

  const byDate = collapseSkinDiaryRecordsByDate(
    sortSkinDiaryRecords([...recordsById.values()]),
  )
  const recordsByDate: Record<string, HistoryListItem> = {}
  for (const record of byDate) {
    recordsByDate[record.diaryDate] = record
  }

  const firstRecord = byDate[byDate.length - 1] || null
  return {
    total: expectedTotal,
    records: byDate,
    recordsByDate,
    firstAvailableMonth: firstRecord ? calendarMonthKey(firstRecord.diaryDate) : null,
    latestRecord: byDate[0] || null,
  }
}

export function buildSkinDiaryCalendarMonthDays(
  monthKey: string,
  selectedDate: string,
  todayDate: string,
  recordsByDate: Record<string, HistoryListItem>,
): SkinDiaryCalendarDay[] {
  const parsed = parseMonthKey(monthKey)
  if (!parsed) return []

  const firstDay = new Date(parsed.year, parsed.month - 1, 1)
  const numberOfDays = new Date(parsed.year, parsed.month, 0).getDate()
  const leadingPlaceholders = firstDay.getDay()
  const usedCells = leadingPlaceholders + numberOfDays
  const totalCells = Math.ceil(usedCells / 7) * 7
  const days: SkinDiaryCalendarDay[] = []

  for (let index = 0; index < totalCells; index += 1) {
    const dateNumber = index - leadingPlaceholders + 1
    if (dateNumber < 1 || dateNumber > numberOfDays) {
      days.push({
        key: `placeholder-${monthKey}-${index}`,
        date: '',
        label: '',
        isPlaceholder: true,
        isSelected: false,
        isToday: false,
        isFuture: false,
        isDisabled: true,
        hasRecord: false,
      })
      continue
    }

    const date = `${parsed.year}-${pad2(parsed.month)}-${pad2(dateNumber)}`
    const isFuture = compareDiaryDates(date, todayDate) > 0
    days.push({
      key: date,
      date,
      label: String(dateNumber),
      isPlaceholder: false,
      isSelected: date === selectedDate,
      isToday: date === todayDate,
      isFuture,
      isDisabled: isFuture,
      hasRecord: Boolean(recordsByDate[date]),
    })
  }

  return days
}
