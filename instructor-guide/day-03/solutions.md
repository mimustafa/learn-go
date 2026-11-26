# Day 03 — Instructor guide

## Instructor teaching objectives
- Make learners distinguish UTF-8 byte offsets, Unicode code points, and displayed grapheme clusters.
- Connect ordered data to slices and keyed lookup to maps, including map absence.

## Complete coding solutions
`solutions/main.go` is the executable reference for the string/rune, slice-total, and map-count exercises, including absent versus present-with-zero lookup. Run it with `go run ./instructor-guide/day-03/solutions`.

## Exercise review
For `"café"`, expect five encoded bytes and four code points; a CJK example such as `"界"` is three UTF-8 bytes and one code point. A `range`-based counter counts code points, not necessarily visible graphemes. Learners should demonstrate `ok` separately from the map's returned zero value.

## Common misconceptions to correct
- String indexes address runes (they address bytes).
- Rune count equals the number of displayed symbols.
- A missing map key can be distinguished from a present zero value by value alone.
- Map iteration has stable order.

## Demonstration notes
Print byte offsets for a multibyte string; show a map lookup with both an absent key and a present key whose count is zero. Extend the slice and verify the calculated total by hand.

## Discussion notes
Ask which text normalization and identity policy CareLog should eventually adopt and why that cannot be inferred from UTF-8 encoding alone.

Quiz answers are kept separately in [quiz-key.md](quiz-key.md).
