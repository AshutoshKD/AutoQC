# Task given to the AI model
In package `slug`, implement `func Make(title string) string` and write thorough unit tests.

- Lowercase the title.
- Replace every run of characters that are not ASCII letters or digits with a single hyphen.
- Trim leading and trailing hyphens.
- A title with no letters or digits returns an empty string.
- Tests must cover the edge cases above (consecutive separators, leading/trailing separators, punctuation, empty input).
