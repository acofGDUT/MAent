// 面部区域 → 显示侧 + 解剖顺序（top 越小越靠上）
const AREA_MAP = {
  '全脸':   { key: '全脸',  display: '全脸',  side: 'left',  top: 0  },
  '额头':   { key: '额头',  display: '额头',  side: 'right', top: 1  },
  '发际线': { key: '额头',  display: '额头',  side: 'right', top: 1  },
  '眼周':   { key: '眼周',  display: '眼周',  side: 'right', top: 2  },
  '眼下':   { key: '眼周',  display: '眼周',  side: 'right', top: 2  },
  '脸颊':   { key: '面颊',  display: '面颊',  side: 'right', top: 4  },
  '左面颊': { key: '面颊',  display: '面颊',  side: 'right', top: 4  },
  '右面颊': { key: '面颊',  display: '面颊',  side: 'right', top: 4  },
  '鼻子':   { key: '鼻子',  display: '鼻头',  side: 'right', top: 3  },
  '鼻部':   { key: '鼻子',  display: '鼻头',  side: 'right', top: 3  },
  '鼻翼':   { key: '鼻子',  display: '鼻头',  side: 'right', top: 3  },
  '鼻头':   { key: '鼻子',  display: '鼻头',  side: 'right', top: 3  },
  '唇周':   { key: '唇周',  display: '唇周',  side: 'right', top: 5  },
  '嘴角':   { key: '唇周',  display: '唇周',  side: 'right', top: 5  },
  '下巴':   { key: '下巴',  display: '下巴',  side: 'right', top: 6  },
}

/** 将 locationLabels 聚合，按 top 排序后分左右两列返回 */
function buildLabelCols(locationLabels) {
  if (!Array.isArray(locationLabels) || locationLabels.length === 0) {
    return { leftLabels: [], rightLabels: [] }
  }

  const grouped = {}
  locationLabels.forEach(function(item) {
    const area = (item && item.area) ? String(item.area).trim() : ''
    const label = (item && item.label) ? String(item.label).trim() : ''
    if (!area || !label) return

    const info = AREA_MAP[area] || { key: area, display: area, side: 'right', top: 99 }
    if (!grouped[info.key]) {
      grouped[info.key] = { key: info.key, display: info.display, side: info.side, top: info.top, labels: [] }
    }
    if (grouped[info.key].labels.indexOf(label) === -1) {
      grouped[info.key].labels.push(label)
    }
  })

  const all = Object.values(grouped).map(function(g) {
    return { key: g.key, display: g.display, conditions: g.labels.join('、'), side: g.side, top: g.top }
  })

  const leftLabels = all.filter(function(l) { return l.side === 'left' })
  const rightLabels = all.filter(function(l) { return l.side === 'right' }).sort(function(a, b) { return a.top - b.top })
  const areaLabels = rightLabels.concat(leftLabels)

  return { leftLabels: leftLabels, rightLabels: rightLabels, areaLabels: areaLabels }
}

const DEFAULT_FACE_IMAGE = '/assets/images/signal_face_figma.png'

Component({
  options: {
    addGlobalClass: true,
  },

  properties: {
    signalCount: { type: Number, value: 0 },
    signalTags: { type: Array, value: [] },
    signalText: { type: String, value: '' },
    signalTextTop: { type: String, value: '' },
    signalFooter: { type: String, value: '' },
    signalImageUrl: { type: String, value: '' },
    locationLabels: { type: Array, value: [] },
  },

  data: {
    leftLabels: [],
    rightLabels: [],
    areaLabels: [],
    faceImageSrc: DEFAULT_FACE_IMAGE,
  },

  observers: {
    locationLabels: function(val) {
      const cols = buildLabelCols(val)
      this.setData(cols)
    },
    signalImageUrl: function() {
      // Overview card uses the Figma illustration, not the backend face overlay.
      this.setData({ faceImageSrc: DEFAULT_FACE_IMAGE })
    },
  },

  methods: {
    handleViewSignals() {
      this.triggerEvent('viewsignals')
    },
  },
})
