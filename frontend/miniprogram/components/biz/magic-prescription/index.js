Component({
  options: {
    addGlobalClass: true,
    pureDataPattern: /^_/,
  },

  properties: {
    introText: { type: String, value: '' },
    locationText: { type: String, value: '' },
    morningSteps: { type: Array, value: [] },
    eveningSteps: { type: Array, value: [] },
    internalSteps: { type: Array, value: [] },
    focusTags: { type: Array, value: [] },
  },

  observers: {
    'morningSteps, eveningSteps, internalSteps': function(morning, evening, internal) {
      const enrich = function(steps) {
        return (steps || []).map(function(s) {
          return Object.assign({ isExpanded: false }, s)
        })
      }
      this.setData({
        viewMorningSteps: enrich(morning),
        viewEveningSteps: enrich(evening),
        viewInternalSteps: enrich(internal),
      })
    },
    'focusTags': function(tags) {
      const list = tags || []
      const activeLabels = list.map(function(t) {
        return typeof t === 'string' ? t : (t && t.label) || ''
      }).filter(Boolean)
      const normalized = activeLabels.map(function(label) {
        return { label: label }
      })
      const defaults = [
        '+痘印', '+毛孔', '+敏感', '+干燥', '+细纹',
        '+泛红', '+出油', '+黑眼圈', '+肤色不均', '+闭口',
      ]
      const more = defaults.filter(function(tag) {
        const label = tag.replace(/^\+/, '')
        return activeLabels.indexOf(label) < 0
      })
      this.setData({
        viewFocusTags: normalized,
        moreFocusTags: more,
      })
    },
  },

  data: {
    activeSecretTab: 'evening',
    secretTabs: [
      { key: 'morning', label: '晨间方案' },
      { key: 'evening', label: '晚间方案' },
      { key: 'internal', label: '内调配方' },
      { key: 'weekly', label: '周护理' },
    ],
    morningBanner: '春日晨间轻护维稳：按步骤做好基础护理，肌肤稳稳迎春日～',
    eveningBanner: '晚间专属修复时光：清洁不过度，修护要温柔，睡醒解锁细腻软嫩肌肤～',
    internalBanner: '护肤内外兼修：简单饮调 + 规律作息，从根源养出稳定好肤质～',
    viewMorningSteps: [],
    viewEveningSteps: [],
    viewInternalSteps: [],
    viewFocusTags: [],
    moreFocusTags: [
      '+痘印', '+毛孔', '+敏感', '+干燥', '+细纹',
      '+泛红', '+出油', '+黑眼圈', '+肤色不均', '+闭口',
    ],
    noteText: '',
  },

  methods: {
    handleSecretTabTap(e) {
      this.setData({ activeSecretTab: e.currentTarget.dataset.key })
    },

    handleStepToggle(e) {
      const { tab, stepIndex } = e.currentTarget.dataset
      const listKey = tab === 'morning'
        ? 'viewMorningSteps'
        : tab === 'evening'
          ? 'viewEveningSteps'
          : 'viewInternalSteps'
      const key = listKey + '[' + stepIndex + '].isExpanded'
      const current = this.data[listKey][stepIndex].isExpanded
      this.setData({ [key]: !current })
    },

    handleFocusTagRemove(e) {
      const { tagIndex } = e.currentTarget.dataset
      const tags = this.data.viewFocusTags.slice()
      const removed = tags.splice(tagIndex, 1)[0]
      const more = this.data.moreFocusTags.slice()
      if (removed && removed.label) {
        const plus = '+' + removed.label
        if (more.indexOf(plus) < 0) more.unshift(plus)
      }
      this.setData({ viewFocusTags: tags, moreFocusTags: more })
    },

    handleMoreTagAdd(e) {
      const tag = e.currentTarget.dataset.tag
      const label = String(tag || '').replace(/^\+/, '')
      if (!label) return
      const exists = this.data.viewFocusTags.some(function(t) { return t.label === label })
      if (exists) return
      this.setData({
        viewFocusTags: this.data.viewFocusTags.concat([{ label: label }]),
        moreFocusTags: this.data.moreFocusTags.filter(function(t) { return t !== tag }),
      })
    },

    handleNoteInput(e) {
      this.setData({ noteText: e.detail.value })
    },

    handleConfirmInput() {
      const text = (this.data.noteText || '').trim()
      if (!text) return
      const exists = this.data.viewFocusTags.some(function(t) { return t.label === text })
      if (!exists) {
        this.setData({
          viewFocusTags: this.data.viewFocusTags.concat([{ label: text }]),
          noteText: '',
        })
      } else {
        this.setData({ noteText: '' })
      }
    },

    handleRegenerate() {
      const focusTags = this.data.viewFocusTags.map(function(t) { return t.label })
      this.triggerEvent('regenerate', { focusTags: focusTags })
    },
  },
})
