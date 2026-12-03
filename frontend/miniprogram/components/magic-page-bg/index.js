const STAR_CHARS = ['✦', '✧', '✦', '✧', '✦', '✧', '✦', '✧', '✦', '✧', '✦', '✧', '✦', '✧', '✦', '✧']

Component({
  options: {
    addGlobalClass: true,
    multipleSlots: false,
  },

  properties: {
    quiet: { type: Boolean, value: false },
    bgStyle: {
      type: String,
      value: '',
    },
  },

  data: {
    leftStars: STAR_CHARS,
    rightStars: STAR_CHARS,
  },
})
