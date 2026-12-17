import type { ReactNode } from 'react'

/** Divisor Art Déco: filetes + losango central. */
export function Divider({ light = false }: { light?: boolean }) {
  const c = light ? '#E8D3A0' : '#B8924A'
  return (
    <svg className="deco-divider" viewBox="0 0 320 20" aria-hidden="true">
      <line x1="0" y1="7" x2="130" y2="7" stroke={c} strokeWidth="1" />
      <line x1="0" y1="13" x2="130" y2="13" stroke={c} strokeWidth="1" />
      <line x1="190" y1="7" x2="320" y2="7" stroke={c} strokeWidth="1" />
      <line x1="190" y1="13" x2="320" y2="13" stroke={c} strokeWidth="1" />
      <path d="M160 0 L172 10 L160 20 L148 10 Z" fill="none" stroke={c} strokeWidth="1.2" />
      <path d="M160 5 L165 10 L160 15 L155 10 Z" fill={c} />
      <circle cx="139" cy="10" r="2" fill={c} />
      <circle cx="181" cy="10" r="2" fill={c} />
    </svg>
  )
}

/** Leque (sunburst) decorativo. */
export function Fan({ className = '' }: { className?: string }) {
  const rays = Array.from({ length: 13 }, (_, i) => {
    const a = Math.PI + (i * Math.PI) / 12
    return <line key={i} x1="100" y1="100" x2={100 + 96 * Math.cos(a)} y2={100 + 96 * Math.sin(a)} />
  })
  return (
    <svg className={`deco-fan ${className}`} viewBox="0 0 200 100" aria-hidden="true">
      <g fill="none" stroke="currentColor" strokeWidth="1">
        <path d="M4 100 A96 96 0 0 1 196 100" />
        <path d="M28 100 A72 72 0 0 1 172 100" />
        <path d="M52 100 A48 48 0 0 1 148 100" />
        {rays}
      </g>
    </svg>
  )
}

/** Cartão com moldura dourada e cantos chanfrados. */
export function Panel({ title, subtitle, children, className = '', actions }: {
  title?: ReactNode
  subtitle?: ReactNode
  children: ReactNode
  className?: string
  actions?: ReactNode
}) {
  return (
    <section className={`panel ${className}`}>
      <span className="corner tl" />
      <span className="corner tr" />
      <span className="corner bl" />
      <span className="corner br" />
      {(title || actions) && (
        <header className="panel-head">
          <div>
            {title && <h2 className="panel-title">{title}</h2>}
            {subtitle && <p className="panel-sub">{subtitle}</p>}
          </div>
          {actions && <div className="panel-actions">{actions}</div>}
        </header>
      )}
      {children}
    </section>
  )
}

export function PageTitle({ kicker, title, children }: { kicker: string; title: string; children?: ReactNode }) {
  return (
    <div className="page-title">
      <span className="kicker">{kicker}</span>
      <h1>{title}</h1>
      <Divider light />
      {children && <p className="lead">{children}</p>}
    </div>
  )
}

/** Ícones simples em traço fino, no espírito Déco. */
export const Icon = {
  cake: (
    <svg viewBox="0 0 48 48" aria-hidden="true"><g fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinejoin="round">
      <path d="M8 40h32M10 40V26h28v14M14 26v-6h20v6" />
      <path d="M10 32c3 3 6 3 9 0s6-3 9 0 6 3 10 0" />
      <path d="M24 20v-6M24 14c-2-2-2-4 0-7 2 3 2 5 0 7z" />
      <path d="M17 20v-4M31 20v-4" />
    </g></svg>
  ),
  bolt: (
    <svg viewBox="0 0 48 48" aria-hidden="true"><g fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinejoin="round">
      <path d="M24 4l16 8v12c0 10-7 17-16 20C15 41 8 34 8 24V12z" />
      <path d="M26 12l-8 14h7l-3 10 9-15h-7z" />
    </g></svg>
  ),
  upload: (
    <svg viewBox="0 0 48 48" aria-hidden="true"><g fill="none" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round">
      <path d="M12 30v10h24V30" /><path d="M24 32V8M16 16l8-8 8 8" /><path d="M6 44h36" />
    </g></svg>
  ),
  file: (
    <svg viewBox="0 0 24 24" aria-hidden="true"><g fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinejoin="round">
      <path d="M6 2h8l5 5v15H6z" /><path d="M14 2v5h5" /><path d="M9 13h7M9 17h7" />
    </g></svg>
  ),
}
