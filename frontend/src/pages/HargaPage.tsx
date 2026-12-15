import { Link } from 'react-router'
import { Card, Table } from '../components/ui'
import { RESOURCES } from './resources'

// Harga dibaca dari opsi di resources.ts, jadi satu sumber dengan form pemesanan.
const split = (o: string): [string, string] => {
  const i = o.lastIndexOf(' · ')
  return i < 0 ? [o, ''] : [o.slice(0, i), o.slice(i + 3)]
}

export function HargaPage() {
  return (
    <div className="space-y-4">
      <p className="text-sm">
        Harga draf, belum final. Harga model AI ada di <Link to="/ai/models">halaman Model</Link>.
      </p>
      {RESOURCES.flatMap((r) =>
        r.fields
          .filter((f) => f.options?.some((o) => o.includes('Rp')))
          .map((f) => (
            <Card key={`${r.kind}-${f.name}`}>
              <h2 className="mb-2 font-semibold">
                {r.title} · {f.label}
              </h2>
              <Table head={['Pilihan', 'Harga']}>
                {f.options!.map((o) => {
                  const [name, price] = split(o)
                  return (
                    <tr key={o}>
                      <td>{name}</td>
                      <td>{price}</td>
                    </tr>
                  )
                })}
              </Table>
            </Card>
          )),
      )}
    </div>
  )
}
