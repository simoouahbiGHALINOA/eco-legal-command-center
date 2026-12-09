# Architecture

The command center is a standard-library Go service split into a domain service, HTTP adapter, and executable entry points. `internal/commandcenter.Service` owns a concurrency-safe in-memory matter store. Intake validates required fields, due dates, and a 1–5 complexity range, assigns an open status, and produces a triage label. Dashboard reads derive current deadline risk and aggregate overdue work, upcoming deadlines, risk counts, and per-assignee open matters.

Risk triage is explicit and deterministic at a given time: an open matter due within 72 hours or with complexity 5 is high risk; one due within seven days or with complexity 4 is medium; otherwise it is low. These labels help prioritize review and are not legal advice.

`Service.Handler()` provides JSON endpoints, bounded request bodies, strict JSON decoding, and status-code mapping. `cmd/server` serves the API; `cmd/demo` runs an offline intake/dashboard example. Store state is process-local and must be replaced with durable, access-controlled storage before production use.
