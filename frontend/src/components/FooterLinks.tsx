import { Link } from 'react-router'

const LINKS = [
  { label: 'FAQ', to: '/faq' },
  { label: 'Kebijakan Refund', to: '/refund' },
  { label: 'Syarat & Ketentuan', to: '/syarat-ketentuan' },
  { label: 'Kontak', to: '/kontak' },
]

export function FooterLinks({ className = '' }: { className?: string }) {
  return (
    <footer
      aria-label="Tautan kebijakan"
      className={`flex flex-wrap items-center justify-center gap-x-4 gap-y-1 text-xs text-slate-500 ${className}`}
    >
      {LINKS.map((link) => (
        <Link key={link.to} to={link.to} className="hover:text-accent hover:underline">
          {link.label}
        </Link>
      ))}
    </footer>
  )
}
