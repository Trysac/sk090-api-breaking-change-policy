# Release changes (inert sample, never executed)

- remove_field | GET /users/{id}#email | id=c1 new_version=true
- optional_to_required | POST /orders#currency
- type_change | GET /orders/{id}#total | from=integer to=string
- tighten_validation | POST /orders#quantity
- add_optional_field | GET /users/{id}#nickname
- deprecate | GET /v1/orders
