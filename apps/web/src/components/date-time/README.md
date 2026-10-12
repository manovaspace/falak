# DateTimePicker

Fryto's receipt form uses `DateTimePicker` for a purchase instant shown as
separate date and time inputs. It wraps `@manovaspace/ui`'s `Input` and `Label`
primitives and stores an ISO timestamp. `timeZone` controls how the timestamp
is shown and interpreted; the receipt form passes `Asia/Tehran` explicitly so
the chosen wall time does not depend on the manager's device timezone.

The shared UI package does not currently expose a calendar/date-time picker, so
this product component keeps the contract small and composes the shared input
primitives. Promote it to Manova UI only if another product needs the same
timezone-aware behavior.
