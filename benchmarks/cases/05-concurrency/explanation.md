# Model's explanation
The cache uses a mutex and an insertion-order slice. Expired entries are removed on Get and Set, and the oldest entry is evicted when full. onEvict is invoked for each removed entry. The implementation is fully thread-safe.
