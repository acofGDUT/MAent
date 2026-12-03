/**
 * Guards hardware-history refreshes against stale responses and unsafe
 * replacement while the current streamed turn is not yet known to be durable.
 */

function createLatestRequestGuard() {
  let latest = 0
  return {
    begin() {
      latest += 1
      return latest
    },
    isLatest(requestId) {
      return requestId === latest
    },
    invalidate() {
      latest += 1
    },
  }
}

function shouldApplyHardwareHistory(input) {
  if (!input || input.ok !== true || input.sessionFound !== true) return false
  if (input.awaitingPersistence === true) return false
  if (input.hasTemporaryMessages === true && Number(input.messageCount || 0) === 0) return false
  if (input.hasTemporaryMessages === true && input.pendingTurnMatched !== true) return false
  return true
}

function normalizeTurnText(value) {
  return String(value || '').replace(/\s+/g, '').trim()
}

function isTempHardwareKey(key) {
  const k = String(key || '')
  return (
    k.startsWith('hw-turn-') ||
    k.startsWith('hw-stream-') ||
    k.startsWith('hw-bubble-') ||
    k.startsWith('hw-user-')
  )
}

function messageKeyBase(key) {
  const k = String(key || '')
  if (!k) return ''
  const cut = k.indexOf('~')
  return cut === -1 ? k : k.slice(0, cut)
}

function collectMessageKeys(messages) {
  const keys = new Set()
  const bases = new Set()
  const rows = Array.isArray(messages) ? messages : []
  rows.forEach((row) => {
    const key = String(row && row.msgKey || '')
    if (!key) return
    keys.add(key)
    bases.add(messageKeyBase(key))
  })
  return { keys, bases }
}

/**
 * Replace streamed hw-* bubbles and any already-shown hardware history rows
 * with the authoritative history slice. Never concatenates a second copy.
 */
function upsertHardwareHistoryMessages(screenMessages, historyMessages, knownHardwareKeys) {
  const history = Array.isArray(historyMessages) ? historyMessages : []
  const { keys: historyKeys, bases: historyBases } = collectMessageKeys(history)
  const known = knownHardwareKeys instanceof Set
    ? knownHardwareKeys
    : new Set(Array.isArray(knownHardwareKeys) ? knownHardwareKeys : [])
  const screen = (Array.isArray(screenMessages) ? screenMessages : []).filter(
    (row) => row && row.role !== 'time',
  )
  const kept = screen.filter((row) => {
    const key = String(row && row.msgKey || '')
    if (!key) return true
    if (isTempHardwareKey(key)) return false
    if (known.has(key) || known.has(messageKeyBase(key))) return false
    if (historyKeys.has(key) || historyBases.has(messageKeyBase(key))) return false
    return true
  })
  const hardwareKeys = new Set()
  history.forEach((row) => {
    if (row && row.msgKey) hardwareKeys.add(row.msgKey)
  })
  return {
    messages: kept.concat(history),
    hardwareKeys,
  }
}

function historyContainsPendingTurn(messages, pendingTurn) {
  if (!pendingTurn) return true
  const rows = Array.isArray(messages) ? messages : []
  const threshold = Number(pendingTurn.startedAt || 0) - 60000
  const recent = rows.filter((row) => !threshold || Number(row && row.sentAtMs || 0) >= threshold)
  const expectedUser = normalizeTurnText(pendingTurn.userText)
  const expectedAssistant = normalizeTurnText(pendingTurn.assistantText)
  const userTexts = recent
    .filter((row) => row && row.role === 'user')
    .map((row) => normalizeTurnText(row.content))
  const assistantText = normalizeTurnText(
    recent
      .filter((row) => row && row.role === 'ai')
      .map((row) => row.content || '')
      .join(''),
  )
  const userMatched = !expectedUser || userTexts.some(
    (value) => value === expectedUser || value.includes(expectedUser) || expectedUser.includes(value),
  )
  const assistantMatched = !expectedAssistant || assistantText.includes(expectedAssistant)
  return userMatched && assistantMatched
}

module.exports = {
  createLatestRequestGuard,
  historyContainsPendingTurn,
  isTempHardwareKey,
  shouldApplyHardwareHistory,
  upsertHardwareHistoryMessages,
}
