export interface PaymentChannelOption {
  id: number
  option_key: string
  name: string
  icon?: string
  payment_method?: string
  [key: string]: unknown
}

const MISTCRAFT_PAYMENT_PROVIDER = 'mistcraft_payment'

export const expandPaymentChannelOptions = (channels: unknown): PaymentChannelOption[] => {
  if (!Array.isArray(channels)) return []

  const options: PaymentChannelOption[] = []
  for (const candidate of channels) {
    if (!candidate || typeof candidate !== 'object' || Array.isArray(candidate)) continue

    const channel = candidate as Record<string, unknown>
    const channelID = Number(channel.id)
    if (!Number.isFinite(channelID) || channelID <= 0) continue

    if (String(channel.provider_type || '').trim().toLowerCase() !== MISTCRAFT_PAYMENT_PROVIDER) {
      options.push({
        ...channel,
        id: channelID,
        option_key: String(channelID),
        name: String(channel.name || ''),
      })
      continue
    }

    if (!Array.isArray(channel.payment_methods)) continue
    for (const methodCandidate of channel.payment_methods) {
      if (!methodCandidate || typeof methodCandidate !== 'object' || Array.isArray(methodCandidate)) continue
      const method = methodCandidate as Record<string, unknown>
      if (method.enabled === false) continue

      const remoteChannelID = String(method.channel_id || '').trim()
      const remoteMethod = String(method.method || '').trim()
      const paymentMethod = String(method.id || (remoteChannelID && remoteMethod ? `${remoteChannelID}:${remoteMethod}` : '')).trim()
      const name = String(method.name || remoteMethod).trim()
      if (!paymentMethod || !name) continue

      options.push({
        ...channel,
        id: channelID,
        option_key: `${channelID}:${paymentMethod}`,
        payment_method: paymentMethod,
        name,
        icon: String(method.icon || channel.icon || '').trim(),
      })
    }
  }

  return options
}
