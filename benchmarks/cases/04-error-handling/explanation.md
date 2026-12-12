# Model's explanation
`Load` reads the file, falls back to defaults if it is missing, decodes JSON over the defaults so missing fields keep their values, and validates the result. All error paths are handled.
