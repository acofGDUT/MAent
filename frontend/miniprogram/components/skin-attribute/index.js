const OIL_TYPES = [
  {
    name: '中性肌',
    key: '中性',
    desc: '水油平衡、理想健康肌；肤质细腻、毛孔不明显、换季稳定、不易出问题',
  },
  {
    name: '干性肌',
    key: '干性',
    desc: '水分不足、皮脂分泌少；皮肤紧绷粗糙、秋冬易起皮肤干纹、毛孔细腻但易长细纹',
  },
  {
    name: '油性肌',
    key: '油性',
    desc: '皮脂分泌旺盛、水分相对充足；面部泛油光（T尤甚）、毛孔粗大、易长黑头痘痘',
  },
  {
    name: '混合肌',
    key: '混合',
    desc: 'T区偏油、其余区域偏干；额头鼻下颏出油多，两颊眼眶偏干，约占人群60-70%',
  },
]

const AGE_TYPES = [
  {
    name: '年轻肌（<25岁）',
    key: '年轻',
    desc: '代谢快、修复力强；重点：清洁、防晒、控油',
  },
  {
    name: '轻熟龄肌（25-35岁）',
    key: '轻熟',
    desc: '修复力尚佳，需提前布局抗初老；重点：抗初老、维稳、精华',
  },
  {
    name: '熟龄肌（>35岁）',
    key: '熟龄',
    desc: '胶原蛋白流失、皱纹、松弛明显；重点：抗老、紧致、修复',
  },
]

/** 判断 oilType 字符串是否匹配某个油脂类型 key */
function matchOilType(key, oilType) {
  if (!oilType) return false
  return oilType.indexOf(key) !== -1
}

/** 判断 stage 字符串是否匹配某个年龄类型 key（避免"熟龄"误匹配"轻熟龄"） */
function matchStage(key, stage) {
  if (!stage) return false
  if (key === '熟龄') {
    return stage.indexOf('熟龄') !== -1 && stage.indexOf('轻熟') === -1
  }
  return stage.indexOf(key) !== -1
}

var STAGE_DISPLAY = [
  { key: '年轻', value: '年轻肌', range: '<25岁状态' },
  { key: '轻熟', value: '轻熟龄肌', range: '25-35岁状态' },
  { key: '熟龄', value: '熟龄肌', range: '>35岁状态' },
]

function buildOilTypes(oilType) {
  return OIL_TYPES.map(function(t) {
    return { name: t.name, desc: t.desc, active: matchOilType(t.key, oilType) }
  })
}

function buildAgeTypes(stage) {
  var raw = typeof stage === 'string' ? stage : (stage && stage.name) || ''
  return AGE_TYPES.map(function(t) {
    return { name: t.name, desc: t.desc, active: matchStage(t.key, raw) }
  })
}

function resolveStageDisplay(stage) {
  var raw = typeof stage === 'string' ? stage : (stage && stage.name) || ''
  for (var i = 0; i < STAGE_DISPLAY.length; i++) {
    if (matchStage(STAGE_DISPLAY[i].key, raw)) {
      return {
        displayStage: STAGE_DISPLAY[i].value,
        skinStageDesc: STAGE_DISPLAY[i].range,
      }
    }
  }
  return { displayStage: raw, skinStageDesc: '' }
}

Component({
  options: {
    addGlobalClass: true,
  },

  properties: {
    skinStage:   { type: String, value: '' },
    skinOilType: { type: String, value: '' },
    skinOilDesc: { type: String, value: '' },
    introText:   { type: String, value: '' },
  },

  data: {
    isExpanded: true,
    displayStage: '',
    skinStageDesc: '',
    oilTypes: OIL_TYPES.map(function(t) { return { name: t.name, desc: t.desc, active: false } }),
    ageTypes: AGE_TYPES.map(function(t) { return { name: t.name, desc: t.desc, active: false } }),
  },

  observers: {
    skinOilType: function(val) {
      this.setData({ oilTypes: buildOilTypes(val) })
    },
    skinStage: function(val) {
      var display = resolveStageDisplay(val)
      this.setData({
        ageTypes: buildAgeTypes(val),
        displayStage: display.displayStage,
        skinStageDesc: display.skinStageDesc,
      })
    },
  },

  methods: {
    handleToggle() {
      this.setData({ isExpanded: !this.data.isExpanded })
    },

    handleViewDetail() {
      this.triggerEvent('viewdetail')
    },
  },
})
