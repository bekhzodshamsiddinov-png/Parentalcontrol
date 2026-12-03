import { Link } from 'react-router-dom'
import { marked } from 'marked'
import md from '../../docs/RESEARCH.md?raw'
import { Logo } from '../components/ui'

const html = marked.parse(md, { async: false }) as string

export default function Research() {
  return (
    <div className="min-h-full bg-white">
      <header className="sticky top-0 z-40 border-b border-slate-100 bg-white/80 backdrop-blur">
        <div className="mx-auto flex h-16 max-w-4xl items-center justify-between px-5">
          <Link to="/">
            <Logo />
          </Link>
          <Link to="/desktop" className="rounded-xl bg-slate-900 px-4 py-2 text-sm font-semibold text-white">
            Demo
          </Link>
        </div>
      </header>
      <article className="research mx-auto max-w-4xl px-5 py-10" dangerouslySetInnerHTML={{ __html: html }} />
    </div>
  )
}
