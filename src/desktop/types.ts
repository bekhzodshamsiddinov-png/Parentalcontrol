import type { Child } from '../data'
import type { SectionId } from './DesktopApp'

export interface SectionProps {
  child: Child
  childId: string
  setChildId: (id: string) => void
  go: (s: SectionId) => void
}
