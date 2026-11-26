# Day 02 — Instructor guide

## Instructor teaching objectives
- Reinforce explicit types, zero values, conversion, and branch behavior through prediction and execution.
- Keep fictional thresholds clearly separate from clinical guidance.

## Complete coding solutions
`solutions/main.go` is the executable reference for all exercises: negative-value rejection, multiple branches, iteration, and a passing-value count. Run it with `go run ./instructor-guide/day-02/solutions`.

## Exercise review
Ask students to hand-classify each value before running the modified program. The expected sample behavior is below/at/above the deliberately fictional limit; negative input is rejected before classification. Additional branches must be labeled as arbitrary teaching data.

## Common misconceptions to correct
- Variables have no value until assigned (they have type-specific zero values).
- Numeric types convert implicitly (conversion must be explicit).
- `switch` cases fall through automatically (they do not).
- A demonstration threshold is a medical guideline.

## Demonstration notes
Trace one value through the negative validation, `switch`, and count logic. Change a sample and ask learners to predict the result before rerunning.

## Discussion notes
Distinguish parsing, structural validity, and clinical interpretation. Ask what evidence and domain review would be necessary before any threshold could be used in a real healthcare workflow.

Quiz answers are kept separately in [quiz-key.md](quiz-key.md).
