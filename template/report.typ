// Draws a report. Colors, fonts and square corners come from the Borba design
// system. Every text is ready in `data`: nothing is calculated here.

#let midnight = rgb("#000510")
#let white = rgb("#FFFFFF")
#let grey = rgb("#8899A6")
#let blue = rgb("#0074D9")
#let border = rgb("#333333")
#let tones = (neutral: white, good: rgb("#22C55E"), bad: rgb("#EF4444"))

#let hairline = 0.75pt + border
#let sans = "Inter"
#let mono = "JetBrains Mono"
#let serif = "Playfair Display"

#let label-text(body, color: grey) = text(
  font: mono,
  size: 7pt,
  weight: 500,
  tracking: 0.12em,
  fill: color,
  upper(body),
)

#let number-text(body, size: 9pt) = text(font: mono, size: size, number-width: "tabular", body)

#let section(title, body) = {
  v(20pt)
  block(sticky: true, label-text(color: blue, title))
  v(2pt)
  body
}

#let empty(body) = text(fill: grey, body)

// Without any share, the values close the line.
#let bars(items) = grid(
  columns: (28%, 1fr, auto) + if items.any(item => item.share != none) { (auto,) },
  column-gutter: 12pt,
  row-gutter: 9pt,
  align: (left + horizon, left + horizon, right + horizon, right + horizon),
  ..items
    .map(item => (
      item.label,
      rect(width: item.length / 10000 * 100%, height: 9pt, fill: blue),
      number-text(item.value),
      if item.share != none { text(fill: grey, number-text(item.share)) },
    ).filter(cell => cell != none))
    .flatten()
)

#let lines(columns, alignment, header, rows) = table(
  columns: columns,
  align: alignment,
  inset: (x, _) => (
    left: if x == 0 { 0pt } else { 5pt },
    right: if x == columns.len() - 1 { 0pt } else { 5pt },
    y: 6pt,
  ),
  stroke: (bottom: hairline),
  table.header(..header.map(name => label-text(name))),
  ..rows.flatten()
)

#set document(title: data.title, author: "FinTrack")
#set text(font: sans, size: 9pt, fill: white, lang: "pt", region: "BR")
// A word that does not fit would cross the next column, so it may break anywhere.
#show regex("\\S{16,}"): word => word.text.clusters().join(sym.zws)
// No font here has emoji, and an empty box says nothing. Signs that also have a plain
// form, such as ©, stay unless they are written as emoji.
#show regex(
  "\\s*(\\p{Extended_Pictographic}\\x{FE0F}|[\\p{Emoji_Presentation}\\p{Emoji_Modifier}\\p{Regional_Indicator}\\x{FE0F}\\x{200D}\\x{20E3}])+",
): none
#set page(
  paper: "a4",
  fill: midnight,
  margin: (x: 18mm, top: 16mm, bottom: 20mm),
  footer: context grid(
    columns: (1fr, auto),
    label-text("FinTrack"),
    label-text(counter(page).display("1 / 1", both: true)),
  ),
)

#grid(
  columns: (1fr, auto),
  align: (left + horizon, right + horizon),
  text(weight: 900, size: 13pt, tracking: -0.02em)[BORBA#text(fill: blue)[.]],
  label-text("Gerado em " + data.generated_on),
)
#v(4pt)
#line(length: 100%, stroke: hairline)
#v(14pt)
#text(font: serif, size: 26pt, weight: 900, number-type: "lining", data.title)
#v(-10pt)
#text(fill: grey, data.subtitle)

#v(10pt)
#grid(
  columns: (1fr,) * data.figures.len(),
  stroke: hairline,
  inset: 10pt,
  ..data.figures.map(figure => stack(
    spacing: 8pt,
    label-text(figure.label),
    number-text(size: 11.5pt, figure.value),
  ))
)

#section("Entradas e saídas", if data.flow.len() == 0 {
  empty[Nenhum lançamento no período.]
} else {
  bars(data.flow)
})

#if data.months != none {
  section("Comparação entre meses", if data.months.len() == 0 {
    empty[Nenhum mês no histórico.]
  } else {
    lines(
      (1fr, auto, auto, auto, auto),
      (left, right, right, right, right),
      ("Mês", "Entradas", "Saídas", "Saldo", "Acumulado"),
      data.months.map(item => (
        item.month,
        number-text(item.income),
        number-text(item.expense),
        number-text(item.balance),
        number-text(item.accumulated),
      )),
    )
  })
}

#section("Categorias com maior impacto", if data.categories.len() == 0 {
  empty[Nenhuma saída no período.]
} else {
  bars(data.categories)
})

#section("Maiores gastos", if data.expenses.len() == 0 {
  empty[Nenhuma saída no período.]
} else {
  lines(
    (auto, 3fr, 2fr, auto),
    (left, left, left, right),
    ("Data", "Descrição", "Categoria", "Valor"),
    data.expenses.map(item => (
      number-text(item.date),
      item.description,
      text(fill: grey, item.category),
      number-text(item.amount),
    )),
  )
})

#if data.goals != none {
  section("Metas financeiras", if data.goals.len() == 0 {
    empty[Nenhuma meta cadastrada.]
  } else {
    lines(
      (5fr, auto, 3fr, auto, auto, auto, auto),
      (left, left, left, right, right, right, left),
      ("Meta", "Tipo", "Prazo", "Guardado", "Alvo", "Progresso", "Situação"),
      data.goals.map(item => (
        item.name,
        text(fill: grey, item.kind),
        number-text(item.deadline),
        number-text(item.saved),
        number-text(item.target),
        number-text(item.progress),
        text(fill: tones.at(item.tone), item.status),
      )),
    )
  })
}
