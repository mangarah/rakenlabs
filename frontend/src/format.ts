const rupiah = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', minimumFractionDigits: 0, maximumFractionDigits: 2 })
const dateTime = new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeStyle: 'short' })

export const formatMoney = (value: number) => rupiah.format(value)
export const formatDate = (iso: string) => dateTime.format(new Date(iso))
