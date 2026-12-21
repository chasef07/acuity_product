# Call-center Google Cloud observability

`log-metrics.json` contains checked Google `LogMetric` objects.
`alert-policies.json` contains checked diagnostic `AlertPolicy` objects.
`backend-service.json`, `backend-availability-slo.json`, and
`slo-burn-policies.json` define the backend availability service, SLI/SLO, and
multi-window error-budget policies. The
application logs only the fixed `call_center_metric` contract; the metric
definitions extract no patient, Practice, Location, User, Call, receipt,
command, provider, phone, email, URL, SQL, error, request, or raw-body value.

The only metric labels are `metric_contract`, `runtime_role`, `revision`, and
the fixed `route`, `failure_stage`, `outcome`, `action`, `stage`, `cause`, and `reason` values
where relevant. SSE state is selected by fixed filters instead of becoming
another label.

Credential-side WebRTC lifecycle receipts are recorded as `IGNORED` with an
`ignored` processing outcome only when their provider session belongs to exactly
one tracked Staff Call on the configured Call Control connection. They retain
their receipt-to-Call link without changing Call state or counting as failed
handoff admissions. This is not evidence that a Staff member answered. Events
that arrive before the matching Staff leg use bounded related-fact retries;
unmatched or ambiguous sessions still reach quarantine. Unknown connections
retain the existing rejection behavior. Historical failure records are not
rewritten by this classification change.

## Backend availability SLI and SLO

The customer-journey SLI counts only two authenticated, read-only portal route
templates:

- `GET /v1/access`: `200` is available.
- `GET /v1/calling/state`: `200` and cache-valid `304` are available.

Every other response on those templates is unavailable and receives one fixed
failure stage: `authentication`, `authorization`, `dependency`, or `handler`.
`/health/ready` is deliberately excluded: readiness reports whether an
instance should receive traffic; it does not prove that a signed-in User can
authorize and read critical calling state.

The checked SLO is 99.9% availability over a rolling 28 days, a 40.32-minute
error budget. The fast policy requires both 5-minute and 1-hour burn rates to
exceed 14.4x. The slow policy requires both 30-minute and 6-hour burn rates to
exceed 6x. The two-window `AND` conditions avoid treating a one-sample spike as
a sustained budget incident.

The current `apply.mjs` applies log metrics and the existing diagnostic
threshold policies only. It intentionally does not create the custom service,
SLO, or burn policies yet. Before applying those three checked payloads, render
`${PROJECT_ID}`, create or reconcile the `acuity-portal-backend` custom service,
validate the SLO filter against ingested `acuity_backend_availability_count`
series, attach notification channels, and exercise one reversible fast- and
slow-burn test incident. No Cloud resources were changed while producing these
artifacts.

## Additional route diagnostics

`acuity_backend_route_availability_count` and
`acuity_backend_route_availability_seconds` cover the routes omitted by the
critical-read SLO:

- `POST /v1/tasks/query`
- `POST /v1/tasks/patients/query`
- `PUT /v1/calling/readiness`
- `GET /v1/events` on the realtime runtime

Finite requests count `200` as available and time the complete handler response.
Calling readiness measures the committed readiness response; it does not prove
a provider Call or patient outcome. SSE records availability and duration once,
after the stream owner writes and flushes its first `ready` event. Authentication,
authorization, dependency failure, or a return before that flush remains
unavailable, even if HTTP headers say `200`. SSE stream lifetime is never used as
establishment latency. This proves server-side delivery only; browser receipt
and time from disconnect to a replacement ready event remain browser acceptance
gates. Listener disconnect/reconnect metrics continue to diagnose server recovery.

The separate diagnostic policy reports unavailable outcomes by route and runtime,
plus a provisional one-second p99 threshold. It does not alter the original
99.9% two-route SLO. Missing series are unknown coverage, not zero errors or
healthy traffic. Verify each route emits a series after rollout before using a
quiet policy as supporting evidence. Do not synthesize Calling readiness writes
in production to test ingestion; use an observed normal staff session or a
synthetic staging journey.

`acuity_call_center_handoff_rejection_count` counts initial durable provider fact
admission rejections with only these reason labels: `provider_identity`,
`connection`, `address`, `missing_handoff`, and `ambiguous_handoff`. Related events
on an already rejected leg do not increment it. These reasons diagnose admission
without weakening its checks or equating receipt failures with failed Calls.

`acuity_call_center_inbound_text_drop_count` counts patient texts that arrived
but that staff cannot see. Reason `invalid` is an unusable sender, recipient, or
provider Message ID; `unmatched` is a text to a number with no active office.
The raw text stays in `messaging_provider_receipts` for recovery.

## Authenticated portal canary

`run-portal-canary.mjs` performs the same safe critical-read journey as the
SLI: authenticated Access discovery followed by Calling State. It does not
acquire a softphone lease, place an outbound Call, write database state, or
print response bodies or credentials.

```sh
PORTAL_API_URL=https://portal-api.example \
PORTAL_CANARY_BEARER_TOKEN="$(your-secret-provider read portal-canary-token)" \
  node deploy/observability/run-portal-canary.mjs
```

The remaining production acceptance gate is to provision a dedicated
least-privilege portal User through the normal identity and Access Grant flow,
store its refreshable credential outside this repository, schedule the runner
from an approved egress environment, and prove SLI ingestion plus alert
delivery. Automating a softphone lease or outbound Call remains intentionally
out of scope because both mutate production and the latter can incur provider
cost.

## Apply

Dry-run the exact `gcloud` commands without reading or changing Google Cloud:

```sh
GCP_PROJECT=your-project \
  node deploy/observability/apply.mjs
```

Apply the log metrics and create or update the uniquely named alert policies:

```sh
GCP_PROJECT=your-project \
MONITORING_NOTIFICATION_CHANNELS=projects/your-project/notificationChannels/123 \
  node deploy/observability/apply.mjs --apply
```

If no approved notification channel exists yet, apply only the checked log
metrics without weakening the alert-policy channel gate:

```sh
GCP_PROJECT=your-project \
  node deploy/observability/apply.mjs --apply --metrics-only
```

`--metrics-only` never lists, creates, or updates alert policies. A later full
apply still requires `MONITORING_NOTIFICATION_CHANNELS` and preserves existing
policy and condition resource names.

`uptime-checks.json` defines the public `acuity-web` uptime check. A full apply
creates or updates it by display name, and `--metrics-only` skips it. The
`acuity_web_uptime` policy alerts when more than one check region fails. The
`cloud_run_readiness` policy matches the Cloud Run readiness failure log on
`acuity-portal-api`, `acuity-realtime` and `acuity-provider-ingress`;
`acuity-web` has no readiness probe. The `cloud_sql_resources` policy alerts on
CPU, disk and backend connections for the production instance.

Metric updates are idempotent by metric name. Policy updates resolve exactly one
existing policy by its immutable `acuity_policy` label and fail closed if
duplicates exist. Existing policy and condition resource names are preserved,
so an unchanged apply does not replace the conditions. Notification channels
are required for apply and are never stored in the repo. Before any mutation,
apply reads each configured channel and fails closed when it does not resolve
exactly, is disabled, or is explicitly unverified. Cloud Monitoring's
unspecified verification status remains valid for channel types that do not
require verification.

Run the offline contract and identity checks with:

```sh
go test ./deploy -count=1
node --test deploy/observability/policy-identity.test.mjs
```

## Diagnostic alert conditions

These thresholds are supporting operating hypotheses, not substitutes for the
availability SLO:

| Condition | Initial trigger |
| --- | --- |
| Any unavailable additional backend route | any in 60 seconds, grouped by route and runtime |
| Additional backend route p99 above one second | p99 over 10 minutes, grouped by route and runtime |
| Any unavailable webhook acknowledgement | any in 60 seconds |
| Webhook acknowledgement p99 above one second | p99 over 10 minutes |
| Oldest receipt above 30 seconds | p99 over 10 minutes for 60 seconds |
| Receipt depth above 64 for five minutes | p99 over 10 minutes for 5 minutes |
| Any quarantined provider receipt | durable depth above zero in 60 seconds, until audited requeue |
| Any dropped patient text | any in 60 seconds |
| Dial command queue p95 above one second | p95 over 10 minutes for 60 seconds |
| Rejected start ring-window command | any definitive rejection in 60 seconds |
| Degraded caller audio after rejected stop ring-window | any definitive failure in 60 seconds |
| Degraded caller audio after ambiguous stop ring-window | any ambiguous failure in 60 seconds |
| Ambiguous service provider command | any in 60 seconds |
| Ambiguous worker provider command | any in 60 seconds |
| Service database acquisition timeout | any pool acquisition budget exhaustion in 60 seconds |
| Worker database acquisition timeout | any pool acquisition budget exhaustion in 60 seconds |
| Service database saturation above 0.8 | p99 over 10 minutes for 5 minutes |
| Worker database saturation above 0.8 | p99 over 10 minutes for 5 minutes |
| More than three listener disconnects in five minutes | four in 5 minutes |
| Any listener reconnect failure | any in 60 seconds |
| Lost Staff answer race ratio above 0.5 | more than half in 5 minutes |
| At least ten Staff answers in five minutes | contention-volume guard |
| Answer-to-Bridge p95 above eight seconds | p95 over 10 minutes for 60 seconds |
| Any terminal Staff occupancy beyond reconciliation window | any sampled occupancy for 60 seconds after the 60-second reconciliation window |

The terminal-occupancy metric is a counter whose log filter accepts only
observations where `staff_occupancy > 0`. Its alert sums those nonzero
observations and triggers above zero; missing counter data is treated as
inactive. Healthy zero samples therefore cannot be interpolated into false
incidents. Quarantine depth remains a width-one linear distribution with a
threshold above one to distinguish raw zero and one values.

Load evidence must replace the receipt-depth and Staff-answer-contention hypotheses
with measured baselines before the production gate is complete.

The receipt queue sample also exposes `projection_retry_depth` and
`related_fact_depth`. The bounded receipt-processing outcomes distinguish
`retry`, `related_fact`, `obsolete`, and `quarantined`; no event type or provider
identity is used as a metric label.

## Live gates

The existing apply command reconciles the stage-duration metric, exact nonzero
terminal-occupancy counter, new route diagnostics, and their checked policies by
name. Deploying the backend alone does not apply these definitions. A full apply
first requires an enabled notification channel; it deliberately fails before
any mutation when the configured channel is disabled. Restore the approved
channel separately, then perform the full apply and delivery test. A metrics-only
apply can establish descriptors while channel repair is pending, but cannot fix
alert coverage or delivery. The obsolete terminal-occupancy histogram is not
deleted by apply; after verifying the new counter and updated policy, it can be
retired separately if no other dashboard consumes it.


Provider command diagnosis uses the additive
`acuity_call_center_provider_command_stage_seconds` distribution to separate
claim, creation-to-first-claim, claim-to-dispatch, provider and persistence time.
The legacy queue distribution mixes creation-to-dispatch and reconciliation age;
its existing threshold is a diagnostic trigger, not proof of eligible-work
pickup delay. No alert threshold changes accompany the new stage metric.
Definitions in this repository are not evidence that a new metric has been
applied or ingested in production.

- Apply into the real project and verify every metric descriptor is accepted.
- Send one PHI-free synthetic observation for each signal and confirm ingestion.
- Trigger one reversible test incident per policy.
- Confirm the configured notification channel receives and resolves the test
  incident.
- Verify worker-pool metrics use `cloud_run_worker_pool` and request runtime
  metrics use `cloud_run_revision` in the deployed project.

## Google Cloud references

- [Counter log-based metrics](https://docs.cloud.google.com/logging/docs/logs-based-metrics/counter-metrics)
- [Distribution log-based metrics](https://docs.cloud.google.com/logging/docs/logs-based-metrics/distribution-metrics)
- [LogMetric REST schema](https://docs.cloud.google.com/logging/docs/reference/v2/rest/v2/projects.metrics)
- [AlertPolicy REST schema](https://docs.cloud.google.com/monitoring/api/ref_v3/rest/v3/projects.alertPolicies)
- [`gcloud monitoring policies create`](https://docs.cloud.google.com/sdk/gcloud/reference/monitoring/policies/create)
- [`gcloud monitoring policies update`](https://docs.cloud.google.com/sdk/gcloud/reference/monitoring/policies/update)
- [Cloud Run monitored resource types](https://docs.cloud.google.com/run/docs/monitoring)
