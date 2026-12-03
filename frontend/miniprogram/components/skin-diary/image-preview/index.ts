Component({
  options: {
    addGlobalClass: true,
  },

  properties: {
    images: { type: Array, value: [] },
    current: { type: Number, value: 0 },
    captions: { type: Array, value: [] },
    captionTexts: { type: Array, value: [] },
  },

  methods: {
    onClose() {
      this.triggerEvent('close')
    },

    onSwiperChange(e: WechatMiniprogram.CustomEvent<{ current: number }>) {
      this.triggerEvent('change', { current: e.detail.current })
    },

    onPrev() {
      if (this.data.current > 0) {
        this.triggerEvent('change', { current: this.data.current - 1 })
      }
    },

    onNext() {
      if (this.data.current < this.data.images.length - 1) {
        this.triggerEvent('change', { current: this.data.current + 1 })
      }
    },

    onMaskTap() {
      this.triggerEvent('close')
    },

    stopPropagation() {
      // catchtap handler: stops event bubbling through the card area
    },
  },
})
