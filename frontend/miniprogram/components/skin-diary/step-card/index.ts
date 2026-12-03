// Figma: node 1-2912 (晨间) / 1-3555 (晚间)
import type { StepVO } from '../../../api/skin-diary'

Component({
  options: {
    addGlobalClass: true,
  },

  properties: {
    steps: { type: Array, value: [] as StepVO[] },
    /** 'morning' | 'evening' */
    type: { type: String, value: 'morning' },
  },
})
