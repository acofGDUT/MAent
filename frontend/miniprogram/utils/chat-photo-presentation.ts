/** Display-only state; never changes message history or recognition status. */
export function presentChatPhotos<T extends {
  role?: string; msgKey?: string; imageUrl?: string; imageProcess?: string; sendStatus?: string
  photoTaskId?: string; photoDecisionId?: string
  hubFunctionCard?: { taskId?: string; cardId?: string; cardKind?: string; failed?: boolean; decisionStatus?: string }
  hubResultCard?: { taskId?: string }
}>(messages: T[], overrides: Record<string, boolean> = {}, history = false): Array<T & { photoCompact?: boolean; photoLabel?: string }> {
  let latestImage = -1
  let latestUser = -1
  messages.forEach((message, index) => {
    if (message.role === 'user') latestUser = index
    if (message.role === 'user' && message.imageUrl) latestImage = index
  })
  return messages.map((message, index) => {
    if (message.role !== 'user' || !message.imageUrl) return message
    const override = overrides[message.msgKey || '']
    const task = message.photoTaskId && messages.find((item) => item.hubFunctionCard?.taskId === message.photoTaskId)?.hubFunctionCard
    const completed = Boolean(message.photoTaskId && messages.some((item) => item.hubResultCard?.taskId === message.photoTaskId))
    const decision = message.photoDecisionId && messages.find((item) => item.hubFunctionCard?.cardId === message.photoDecisionId)?.hubFunctionCard
    const waiting = Boolean(decision && decision.decisionStatus !== 'done')
    const decided = Boolean(message.photoDecisionId) && (!decision || decision.decisionStatus === 'done')
    const failed = message.sendStatus === 'failed' || Boolean(task && task.failed)
    const pending = waiting || (!completed && (message.imageProcess === 'recognizing' || Boolean(task && !task.failed))) || failed
    return {
      ...message,
      photoLabel: failed ? '处理失败，可重试' : waiting ? '等待确认' : completed ? '处理完成' : message.imageProcess === 'uploading' ? '正在上传' : pending ? '正在处理' : '照片已发送',
      photoCompact: override !== undefined ? override : !pending && (
        history || index !== latestImage || index < latestUser || completed || decided
      ),
    }
  })
}
