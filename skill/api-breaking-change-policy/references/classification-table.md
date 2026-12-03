# Classification table

| Change kind | Verdict | Rule |
|---|---|---|
| remove_field, remove_endpoint, remove_enum_value | breaking | SK090-R01 |
| optional_to_required | breaking | SK090-R02 |
| type_change, format_change (from differs from to) | breaking | SK090-R03 |
| tighten_validation | risky | SK090-R04 |
| breaking change without new version or deprecation plan | breaking, unplanned | SK090-R05 |
| deprecate without retirement date or Sunset header | incomplete | SK090-R06 |
| add_optional_field, add_endpoint, add_enum_value, required_to_optional, loosen_validation | safe | none |

## Strategy

- Safe: ship it, document it.
- Risky: announce, monitor rejected requests, roll out gradually.
- Breaking: add a new version, or keep the old surface during a deprecation period.

The Lite scripts check SK090-R01 only; the other rows are for manual review.
