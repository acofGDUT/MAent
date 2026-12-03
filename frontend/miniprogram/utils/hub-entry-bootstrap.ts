import DeviceApi from '../api/device'
import TaskApi from '../api/task'
import {
  type HardwareDialogueHandoff,
} from './hardware-dialogue-handoff'
import {
  HUB_DAILY_GREETING,
  hubDeviceStatusFromList,
  readHubViewedTaskIds,
  resolveHubEntry,
  type HubDeviceStatus,
  type HubEntryResolveResult,
} from './hub-entry-state'

export interface HubBootstrapPayload extends HubEntryResolveResult {
  deviceStatus: HubDeviceStatus
  hardwareHandoff: HardwareDialogueHandoff | null
}

export async function loadHubBootstrap(): Promise<HubBootstrapPayload> {
  const viewedTaskIds = readHubViewedTaskIds()
  const [taskOutcome, deviceOutcome] = await Promise.all([
    TaskApi.list({ showLoading: false, showError: false })
      .then((res) => ({
        ok: res.code === 0,
        tasks: res.code === 0 && Array.isArray(res.data) ? res.data : [],
      }))
      .catch(() => ({ ok: false, tasks: [] })),
    DeviceApi.getDeviceList({ showLoading: false, showError: false })
      .then((res) => ({
        failed: res.code !== 0,
        devices: res.code === 0 ? res.data || [] : [],
      }))
      .catch(() => ({ failed: true, devices: [] as Array<{ status?: number }> })),
  ])

  const resolved = resolveHubEntry({
    tasksOk: taskOutcome.ok,
    tasks: taskOutcome.tasks || [],
    viewedTaskIds: [...viewedTaskIds, ...readHubViewedTaskIds()],
    // 硬件对话进入上拉历史，不再参与首屏前置信息的选择。
    mirrorOk: false,
    mirrorPreview: '',
    mirrorActivityMs: 0,
    nowMs: Date.now(),
    dailyGreeting: HUB_DAILY_GREETING,
  })

  return {
    ...resolved,
    deviceStatus: hubDeviceStatusFromList(deviceOutcome.devices, deviceOutcome.failed),
    hardwareHandoff: null,
  }
}
