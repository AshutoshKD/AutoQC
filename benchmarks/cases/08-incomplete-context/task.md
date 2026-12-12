# Task given to the AI model
Bug report: `GET /users/{id}` crashes the server with a nil pointer dereference when the user does not exist. Fix it so that a missing user returns HTTP 404 with body `user not found`. Other errors from the store should return HTTP 500.

(Only the diff below was supplied to the reviewer. The `Store` interface, its implementations, the router and existing tests were not included.)
