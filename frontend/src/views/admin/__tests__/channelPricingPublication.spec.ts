import { describe, expect, it } from 'vitest'
import { parseChannelPricing, serializeChannelPricing } from '../channelPricingTransfer'
import type { PricingFormEntry } from '@/components/admin/channel/types'

describe('channel price publication transfer', () => {
  it.each([undefined, false, true])('preserves publication mode %s without altering prices', publish => {
    const entry: PricingFormEntry = {
      models: ['preview-model'], billing_mode: 'token', input_price: 2, output_price: 8,
      cache_write_price: null, cache_read_price: null, image_input_price: null,
      image_output_price: null, per_request_price: null, intervals: [],
      time_pricing: { timezone: 'Asia/Shanghai', weekdays_only: false, periods: [] },
      ...(publish === undefined ? {} : { publish_custom_price: publish }),
    }
    const t = (key: string) => key
    const restored = parseChannelPricing(serializeChannelPricing('deepseek', [entry], t), 'deepseek', t)
    expect(restored[0].publish_custom_price).toBe(publish)
    expect(restored[0].input_price).toBe(2)
    expect(restored[0].output_price).toBe(8)
  })
})
