Component({
  options: { addGlobalClass: true },
  properties: {
    visible:      { type: Boolean, value: false },
    images:       { type: Array,   value: [] },
    currentIndex: { type: Number,  value: 0 },
    description:  { type: String,  value: '' },
    locationTabs: { type: Array,   value: [] },
  },
  data: {
    activeLocation: 0,
  },
  observers: {
    currentIndex(index) {
      this._syncActiveLocation(index)
    },
    visible(visible) {
      if (visible) {
        this._syncActiveLocation(this.data.currentIndex)
      }
    },
  },
  methods: {
    _normalizeIndex(index) {
      const value = Number(index)
      if (!Number.isFinite(value) || value < 0) return 0
      return Math.floor(value)
    },
    _syncActiveLocation(index) {
      const activeLocation = this._normalizeIndex(index)
      if (this.data.activeLocation !== activeLocation) {
        this.setData({ activeLocation })
      }
    },
    handleClose() {
      this.triggerEvent('close')
    },
    _stopPropagation() {},
    handleSwiperChange(e) {
      const index = this._normalizeIndex(e.detail.current)
      this._syncActiveLocation(index)
      this.triggerEvent('indexchange', { index })
    },
    handleLocationTap(e) {
      const index = this._normalizeIndex(e.currentTarget.dataset.index)
      this._syncActiveLocation(index)
      this.triggerEvent('indexchange', { index })
    },
  },
})
