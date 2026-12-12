# Model's explanation
The panic happened because `start` could exceed `len(items)`. I clamp `start` and `end` to the slice length and validate inputs. I added table-driven regression tests including the exact case from the bug report.
