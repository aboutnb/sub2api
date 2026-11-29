import { apiClient } from '@/api/client'

export interface RechargeCouponTemplate {
  id: number
  name: string
  kind: 'fixed' | 'percent' | 'bonus'
  currency: string
  min_amount: number
  value: number
  max_discount: number
  valid_days: number
  stackable: boolean
  enabled: boolean
  max_issues: number
  per_user_limit: number
  issued_count: number
}

export const paymentCouponsAdminAPI = {
  listTemplates() {
    return apiClient.get<RechargeCouponTemplate[]>('/admin/payment/coupons/templates')
  },
  saveTemplate(template: RechargeCouponTemplate) {
    const url = template.id
      ? `/admin/payment/coupons/templates/${template.id}`
      : '/admin/payment/coupons/templates'
    return template.id
      ? apiClient.put<RechargeCouponTemplate>(url, template)
      : apiClient.post<RechargeCouponTemplate>(url, template)
  },
  issue(data: { template_id: number; user_ids: number[]; quantity: number; request_id: string }) {
    return apiClient.post<{ coupon_ids: number[] }>('/admin/payment/coupons/issue', data)
  },
}
