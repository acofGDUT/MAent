import type { ChipVO } from '../../../api/skin-diary'

Component({
  options: {
    addGlobalClass: true,
  },

  properties: {
    chips: { type: Array, value: [] as ChipVO[] },
  },

  data: {
    previewImages: [] as string[],
    previewCurrent: 0,
    showImagePreview: false,
  },

  methods: {
    onImageTap(e: WechatMiniprogram.TouchEvent) {
      const { images, index } = e.currentTarget.dataset as { images: string[]; index: number }
      this.setData({
        previewImages: images,
        previewCurrent: index,
        showImagePreview: true,
      })
    },

    onPreviewClose() {
      this.setData({ showImagePreview: false })
    },

    onPreviewChange(e: WechatMiniprogram.CustomEvent) {
      this.setData({ previewCurrent: e.detail.current })
    },

    onClose() {
      this.triggerEvent('close')
    },
  },
})
