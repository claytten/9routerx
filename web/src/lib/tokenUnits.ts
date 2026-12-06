// Token amounts are written as plain numbers ("1000000") but read as scales
// ("1M"). The suffixes are decimal, not binary: 1M is a million tokens.
//
// Only the display-side formatter is ported here (the Models caps badge). The
// editor-side parser lives with the budget UIs that need it.

// formatTokenAmount writes a token count back as the shorthand an operator
// would type it as. A count below a thousand is written out, because "0.5K"
// is harder to read than "500".
export function formatTokenAmount(tokens: number): string {
  if (!Number.isFinite(tokens) || tokens <= 0) return ''
  if (tokens >= 1_000_000_000_000) return `${tokens / 1_000_000_000_000}T`
  if (tokens >= 1_000_000_000) return `${tokens / 1_000_000_000}B`
  if (tokens >= 1_000_000) return `${tokens / 1_000_000}M`
  if (tokens >= 1_000) return `${tokens / 1_000}K`
  return String(Math.round(tokens))
}
