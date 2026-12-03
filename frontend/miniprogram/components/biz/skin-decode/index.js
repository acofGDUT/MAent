Component({
  options: {
    addGlobalClass: true,
    pureDataPattern: /^_/,
  },

  properties: {
    bannerText: { type: String, value: '' },
    signals: { type: Array, value: [] },
  },

  observers: {
    'signals': function(rawSignals) {
      this._processSignals(rawSignals)
    },
  },

  lifetimes: {
    attached() {
      this._processSignals(this.data.signals)
    },
  },

  data: {
    viewSignals: [],
    activeSignalTab: 'exogenous',
    activeSignalId: '',
    activeTabMeta: null,
    hasVisibleSignals: true,
    signalTabs: [
      {
        key: 'exogenous',
        label: '外源性',
        desc: '这类问题主要由外部因素触发——紫外线、污染、清洁不当或不当护肤等外界刺激。改善路径更偏外护：防晒、温和清洁与屏障修护。',
        examples: '常见：黑头、闭口、晒斑、粗糙、屏障受损',
      },
      {
        key: 'endogenous',
        label: '内源性',
        desc: '这类问题主要由体内因素触发——生理代谢、自然老化等内部变化，而非外部刺激。改善需要长期内调，外用产品只能辅助。',
        examples: '常见：顽固敏感、眼周纹、眼袋、泪沟',
      },
      {
        key: 'mixed',
        label: '混合性',
        desc: '内外因素交织：外在刺激叠加体内状态，表现往往更复杂。改善需要外护与内调同步推进，循序渐进更稳妥。',
        examples: '常见：痘印色沉、反复泛红、水油失衡、肤色不均',
      },
    ],

    imageViewerVisible: false,
    imageViewerImages: [],
    imageViewerIndex: 0,
    imageViewerDesc: '',
    imageViewerLocationTabs: [],
  },

  methods: {
    /** 后端仍为 structural / inflammatory / pigment / other，前端映射到成因三段 */
    _mapCauseType(rawType) {
      const type = String(rawType || '').toLowerCase().trim()
      if (type === 'exogenous' || type === 'endogenous' || type === 'mixed') return type
      if (type === 'structural' || type === 'structure' || type === 'texture' || type === 'textural') {
        return 'exogenous'
      }
      if (type === 'inflammatory' || type === 'inflammation' || type === 'vascular') {
        return 'endogenous'
      }
      if (type === 'pigment' || type === 'pigmentation' || type === 'pigmented' || type === 'other') {
        return 'mixed'
      }
      return 'mixed'
    },

    _normalizeReferenceList(referenceList) {
      if (!Array.isArray(referenceList)) return []
      return referenceList
        .map(function(item) {
          if (!item) return null
          if (typeof item === 'string') {
            const title = item.trim()
            return title ? { title } : null
          }
          if (typeof item === 'object') {
            const title = (typeof item.title === 'string' && item.title.trim())
              || (typeof item.name === 'string' && item.name.trim())
              || (typeof item.url === 'string' && item.url.trim())
            return title ? Object.assign({}, item, { title }) : null
          }
          const title = String(item).trim()
          return title ? { title } : null
        })
        .filter(Boolean)
    },

    _normalizeReferences(references) {
      const source = references && typeof references === 'object' ? references : {}
      return {
        western: this._normalizeReferenceList(source.western),
        tcm: this._normalizeReferenceList(source.tcm),
      }
    },

    _buildActiveTabMeta(tabs, activeKey) {
      return tabs.find(function(tab) { return tab.key === activeKey }) || tabs[0] || null
    },

    _processSignals(rawSignals) {
      if (!rawSignals || rawSignals.length === 0) {
        this.setData({
          viewSignals: [],
          activeSignalId: '',
          hasVisibleSignals: false,
          activeTabMeta: this._buildActiveTabMeta(this.data.signalTabs, this.data.activeSignalTab),
        })
        return
      }

      const self = this
      const enrichSteps = function(steps) {
        if (!Array.isArray(steps)) return []
        return steps.map(function(step) {
          return Object.assign({ isDetailExpanded: false }, step)
        })
      }
      const enriched = rawSignals.map(function(s) {
        const formula = s.formula && typeof s.formula === 'object' ? s.formula : {}
        return Object.assign({
          currentImageIndex: 0,
          isAiDetailExpanded: false,
          activeMedicineTab: 'western',
          isMedicineDetailExpanded: false,
          activeFormulaTab: 'western',
        }, s, {
          id: s.name || s.signalCode || '',
          type: self._mapCauseType(s.type),
          references: self._normalizeReferences(s.references),
          formula: {
            western: enrichSteps(formula.western),
            tcm: enrichSteps(formula.tcm),
          },
        })
      })

      const tabOrder = ['exogenous', 'endogenous', 'mixed']
      let activeTab = this.data.activeSignalTab || 'exogenous'
      const hasVisibleInCurrent = enriched.some(function(s) { return s.type === activeTab })
      if (!hasVisibleInCurrent) {
        activeTab = tabOrder.find(function(t) {
          return enriched.some(function(s) { return s.type === t })
        }) || activeTab
      }

      const updatedSignalTabs = this.data.signalTabs.map(function(tab) {
        const tags = enriched
          .filter(function(s) { return s.type === tab.key })
          .map(function(s) { return { id: s.id, label: s.name || s.id } })
        return Object.assign({}, tab, { signalTags: tags })
      })

      const activeTabMeta = this._buildActiveTabMeta(updatedSignalTabs, activeTab)
      const tabTags = (activeTabMeta && activeTabMeta.signalTags) || []
      let activeSignalId = this.data.activeSignalId || ''
      if (activeSignalId && !tabTags.some(function(tag) { return tag.id === activeSignalId })) {
        activeSignalId = ''
      }
      // 默认选中当前分类第一个信号，保证详情区始终有内容
      if (!activeSignalId && tabTags.length > 0) {
        activeSignalId = tabTags[0].id
      }

      this.setData({
        viewSignals: enriched,
        activeSignalId,
        activeSignalTab: activeTab,
        hasVisibleSignals: enriched.some(function(s) { return s.type === activeTab }),
        signalTabs: updatedSignalTabs,
        activeTabMeta,
      })
    },

    handleSignalTabTap(e) {
      const key = e.currentTarget.dataset.key
      const tabMeta = this._buildActiveTabMeta(this.data.signalTabs, key)
      const tags = (tabMeta && tabMeta.signalTags) || []
      this.setData({
        activeSignalTab: key,
        activeSignalId: tags.length > 0 ? tags[0].id : '',
        hasVisibleSignals: this.data.viewSignals.some(function(s) { return s.type === key }),
        activeTabMeta: tabMeta,
      })
    },

    handleSignalTagTap(e) {
      const { signalId, tabKey } = e.currentTarget.dataset
      const update = { activeSignalId: signalId }
      if (tabKey && tabKey !== this.data.activeSignalTab) {
        update.activeSignalTab = tabKey
        update.activeTabMeta = this._buildActiveTabMeta(this.data.signalTabs, tabKey)
        update.hasVisibleSignals = this.data.viewSignals.some(function(s) { return s.type === tabKey })
      }
      this.setData(update)
    },

    handleMedicinTabTap(e) {
      const { signalIndex, tab } = e.currentTarget.dataset
      this.setData({ [`viewSignals[${signalIndex}].activeMedicineTab`]: tab })
    },

    handleFormulaTabTap(e) {
      const { signalIndex, tab } = e.currentTarget.dataset
      this.setData({ [`viewSignals[${signalIndex}].activeFormulaTab`]: tab })
    },

    handleFormulaDetailToggle(e) {
      const { signalIndex, formulaType, stepIndex } = e.currentTarget.dataset
      const key = `viewSignals[${signalIndex}].formula.${formulaType}[${stepIndex}].isDetailExpanded`
      const current = this.data.viewSignals[signalIndex].formula[formulaType][stepIndex].isDetailExpanded
      this.setData({ [key]: !current })
    },

    handleAiDetailToggle(e) {
      const { signalIndex } = e.currentTarget.dataset
      const key = `viewSignals[${signalIndex}].isAiDetailExpanded`
      this.setData({ [key]: !this.data.viewSignals[signalIndex].isAiDetailExpanded })
    },

    handleMedicineDetailToggle(e) {
      const { signalIndex } = e.currentTarget.dataset
      const key = `viewSignals[${signalIndex}].isMedicineDetailExpanded`
      this.setData({ [key]: !this.data.viewSignals[signalIndex].isMedicineDetailExpanded })
    },

    handleImageSwipe(e) {
      const { signalIndex } = e.currentTarget.dataset
      this.setData({ [`viewSignals[${signalIndex}].currentImageIndex`]: e.detail.current })
    },

    handleImageViewerOpen(e) {
      const { signalIndex } = e.currentTarget.dataset
      const signal = this.data.viewSignals[signalIndex]
      const currentImageIndex = Number.isFinite(Number(signal.currentImageIndex))
        ? Math.max(0, Math.floor(Number(signal.currentImageIndex)))
        : 0
      this.setData({
        imageViewerVisible: true,
        imageViewerImages: signal.images,
        imageViewerIndex: currentImageIndex,
        imageViewerDesc: signal.imageDesc || '',
        imageViewerLocationTabs: (signal.images || []).map(function(img) { return img.label }),
      })
    },

    handleImageViewerClose() {
      this.setData({ imageViewerVisible: false })
    },

    handleImageViewerIndexChange(e) {
      this.setData({ imageViewerIndex: e.detail.index })
    },

    handleGoSecret() {
      this.triggerEvent('gosecret')
    },
  },
})
