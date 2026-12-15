const LINKS = [
  { label: 'FAQ', href: 'https://tokoanda.com/faq' },
  { label: 'Kebijakan Refund', href: 'https://tokoanda.com/refund' },
  { label: 'Syarat & Ketentuan', href: 'https://tokoanda.com/syarat-ketentuan' },
  { label: 'Kontak', href: 'https://tokoanda.com/kontak' },
]

export function FooterLinks({ className = '' }: { className?: string }) {
  return (
    <footer
      aria-label="Tautan kebijakan"
      className={`flex flex-wrap items-center justify-center gap-x-4 gap-y-1 text-xs text-slate-500 ${className}`}
    >
      {LINKS.map((link) => (
        <a
          key={link.href}
          href={link.href}
          target="_blank"
          rel="noopener noreferrer"
          className="hover:text-accent hover:underline"
        >
          {link.label}
        </a>
      ))}
    </footer>
  )
}
