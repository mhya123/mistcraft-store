import test from 'node:test'
import assert from 'node:assert/strict'
import { expandPaymentChannelOptions } from '../src/utils/paymentChannelOptions.ts'

test('keeps non-Mistcraft payment channels as a single selection option', () => {
  const options = expandPaymentChannelOptions([
    { id: 7, provider_type: 'epay', name: '支付宝', icon: '/alipay.svg' },
  ])

  assert.deepEqual(options, [
    { id: 7, provider_type: 'epay', name: '支付宝', icon: '/alipay.svg', option_key: '7' },
  ])
})

test('shows only configured Mistcraft methods using their storefront labels and IDs', () => {
  const options = expandPaymentChannelOptions([
    {
      id: 12,
      provider_type: 'mistcraft_payment',
      name: 'Mistcraft-Payment',
      payment_methods: [
        { id: 'remote-alipay:alipay', channel_id: 'remote-alipay', method: 'alipay', name: '支付宝', icon: '/alipay.svg' },
        { id: 'remote-wechat:wxpay', channel_id: 'remote-wechat', method: 'wxpay', name: '微信', enabled: true },
        { id: 'remote-disabled:card', channel_id: 'remote-disabled', method: 'card', name: '银行卡', enabled: false },
      ],
    },
  ])

  assert.equal(options.length, 2)
  assert.deepEqual(options.map(({ id, option_key, payment_method, name, icon }) => ({ id, option_key, payment_method, name, icon })), [
    { id: 12, option_key: '12:remote-alipay:alipay', payment_method: 'remote-alipay:alipay', name: '支付宝', icon: '/alipay.svg' },
    { id: 12, option_key: '12:remote-wechat:wxpay', payment_method: 'remote-wechat:wxpay', name: '微信', icon: '' },
  ])
})

test('does not fall back to showing the Mistcraft gateway when no methods are enabled', () => {
  assert.deepEqual(expandPaymentChannelOptions([
    { id: 12, provider_type: 'mistcraft_payment', name: 'Mistcraft-Payment', payment_methods: [] },
  ]), [])
})
