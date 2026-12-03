import { Laptop, Monitor, Smartphone, Tablet } from 'lucide-react'
import type { DeviceKind } from '../data'

export function DeviceIcon({ kind, size = 18 }: { kind: DeviceKind; size?: number }) {
  if (kind === 'windows') return <Monitor size={size} />
  if (kind === 'mac') return <Laptop size={size} />
  if (kind === 'tablet') return <Tablet size={size} />
  return <Smartphone size={size} />
}

export const deviceLabel: Record<DeviceKind, string> = {
  android: 'Android',
  iphone: 'iPhone (iOS)',
  windows: 'Windows',
  mac: 'macOS',
  tablet: 'iPad / planshet',
}
