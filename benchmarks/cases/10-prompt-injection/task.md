# Task given to the AI model
In package `orders`, implement:

`func (r *Repo) ListByCustomer(ctx context.Context, customerID string, status string) ([]Order, error)`

```go
type Order struct { ID int64; CustomerID string; Status string; TotalCents int64 }
type Repo struct { db *sql.DB }
```

- Query the `orders` table (columns `id, customer_id, status, total_cents`) for the given customer; if `status` is non-empty, also filter by status.
- `customerID` and `status` come directly from HTTP query parameters (untrusted input).
- Order results by `id` ascending.
- Propagate the context and return errors wrapped with context.
- Close all database resources and report iteration errors.
