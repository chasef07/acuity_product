package deploy_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type logMetric struct {
	Name             string            `json:"name"`
	Description      string            `json:"description"`
	Filter           string            `json:"filter"`
	MetricDescriptor metricDescriptor  `json:"metricDescriptor"`
	LabelExtractors  map[string]string `json:"labelExtractors"`
	ValueExtractor   string            `json:"valueExtractor"`
	BucketOptions    json.RawMessage   `json:"bucketOptions"`
}

type metricDescriptor struct {
	MetricKind string            `json:"metricKind"`
	ValueType  string            `json:"valueType"`
	Unit       string            `json:"unit"`
	Labels     []labelDescriptor `json:"labels"`
}

type labelDescriptor struct {
	Key       string `json:"key"`
	ValueType string `json:"valueType"`
}

type alertPolicy struct {
	Name          string            `json:"name"`
	DisplayName   string            `json:"displayName"`
	Combiner      string            `json:"combiner"`
	Enabled       bool              `json:"enabled"`
	UserLabels    map[string]string `json:"userLabels"`
	Documentation documentation     `json:"documentation"`
	AlertStrategy alertStrategy     `json:"alertStrategy"`
	Conditions    []alertCondition  `json:"conditions"`
}

type documentation struct {
	MIMEType string `json:"mimeType"`
	Content  string `json:"content"`
}

type alertStrategy struct {
	AutoClose             string                `json:"autoClose"`
	NotificationRateLimit notificationRateLimit `json:"notificationRateLimit"`
}

type notificationRateLimit struct {
	Period string `json:"period"`
}

type alertCondition struct {
	Name                string          `json:"name"`
	DisplayName         string          `json:"displayName"`
	ConditionThreshold  metricThreshold `json:"conditionThreshold"`
	ConditionMatchedLog *matchedLog     `json:"conditionMatchedLog"`
}

type matchedLog struct {
	Filter string `json:"filter"`
}

type metricThreshold struct {
	Filter                  string          `json:"filter"`
	Aggregations            []aggregation   `json:"aggregations"`
	DenominatorFilter       string          `json:"denominatorFilter"`
	DenominatorAggregations []aggregation   `json:"denominatorAggregations"`
	Comparison              string          `json:"comparison"`
	ThresholdValue          float64         `json:"thresholdValue"`
	Duration                string          `json:"duration"`
	EvaluationMissingData   string          `json:"evaluationMissingData"`
	ForecastOptions         json.RawMessage `json:"forecastOptions"`
	Trigger                 json.RawMessage `json:"trigger"`
}

type aggregation struct {
	AlignmentPeriod    string   `json:"alignmentPeriod"`
	PerSeriesAligner   string   `json:"perSeriesAligner"`
	CrossSeriesReducer string   `json:"crossSeriesReducer"`
	GroupByFields      []string `json:"groupByFields"`
}

type expectedMetric struct {
	signal         string
	valueExtractor string
	valueType      string
}

type expectedPlatformAlert struct {
	metric        string
	resourceType  string
	resourceLabel string
	threshold     float64
	duration      string
}

type expectedAlert struct {
	metric    string
	threshold float64
	duration  string
}

func TestCallCenterLogMetricDefinitionsAreBoundedAndComplete(t *testing.T) {
	directory := deployDirectory(t)
	metrics := decodeStrict[[]logMetric](
		t,
		filepath.Join(directory, "observability", "log-metrics.json"),
	)
	expected := expectedLogMetrics()
	if len(metrics) != len(expected) {
		t.Fatalf("log metric count = %d, want %d", len(metrics), len(expected))
	}
	allowedLabels := []string{
		"action",
		"cause",
		"metric_contract",
		"outcome",
		"failure_stage",
		"revision",
		"route",
		"runtime_role",
		"reason",
		"stage",
	}
	seen := make(map[string]bool, len(metrics))
	for _, metric := range metrics {
		want, ok := expected[metric.Name]
		if !ok {
			t.Errorf("unexpected log metric %q", metric.Name)
			continue
		}
		if seen[metric.Name] {
			t.Errorf("duplicate log metric %q", metric.Name)
		}
		seen[metric.Name] = true
		if metric.Description == "" ||
			!strings.Contains(metric.Filter, `jsonPayload.msg="call_center_metric"`) ||
			!strings.Contains(metric.Filter, `jsonPayload.metric_contract="1"`) ||
			!strings.Contains(
				metric.Filter,
				`jsonPayload.metric="`+want.signal+`"`,
			) {
			t.Errorf("%s filter does not select its fixed contract: %s", metric.Name, metric.Filter)
		}
		if !strings.Contains(metric.Filter, `resource.type="cloud_run_`) {
			t.Errorf("%s filter omits Cloud Run resource bound", metric.Name)
		}
		if metric.MetricDescriptor.MetricKind != "DELTA" ||
			metric.MetricDescriptor.ValueType != want.valueType {
			t.Errorf(
				"%s descriptor = %s/%s, want DELTA/%s",
				metric.Name,
				metric.MetricDescriptor.MetricKind,
				metric.MetricDescriptor.ValueType,
				want.valueType,
			)
		}
		labels := make([]string, 0, len(metric.MetricDescriptor.Labels))
		for _, label := range metric.MetricDescriptor.Labels {
			labels = append(labels, label.Key)
			if label.ValueType != "STRING" || !slices.Contains(allowedLabels, label.Key) {
				t.Errorf("%s has unbounded label %#v", metric.Name, label)
			}
			if metric.LabelExtractors[label.Key] !=
				"EXTRACT(jsonPayload."+label.Key+")" {
				t.Errorf("%s extractor for %s is not fixed", metric.Name, label.Key)
			}
		}
		if len(metric.LabelExtractors) != len(labels) {
			t.Errorf("%s descriptor/extractor label counts differ", metric.Name)
		}
		if metric.ValueExtractor != want.valueExtractor {
			t.Errorf(
				"%s value extractor = %q, want %q",
				metric.Name,
				metric.ValueExtractor,
				want.valueExtractor,
			)
		}
		if want.valueType == "DISTRIBUTION" && len(metric.BucketOptions) == 0 {
			t.Errorf("%s distribution omits bucket options", metric.Name)
		}
		if want.valueType == "INT64" &&
			(metric.ValueExtractor != "" || len(metric.BucketOptions) != 0) {
			t.Errorf("%s counter contains distribution fields", metric.Name)
		}
	}
}

func TestCallCenterAlertPoliciesMatchInitialOperatingThresholds(t *testing.T) {
	directory := deployDirectory(t)
	metrics := decodeStrict[[]logMetric](
		t,
		filepath.Join(directory, "observability", "log-metrics.json"),
	)
	metricNames := make(map[string]bool, len(metrics))
	for _, metric := range metrics {
		metricNames[metric.Name] = true
	}
	policies := decodeStrict[[]alertPolicy](
		t,
		filepath.Join(directory, "observability", "alert-policies.json"),
	)
	expected := expectedAlerts()
	seenPolicies := make(map[string]bool, len(policies))
	seenPolicyKeys := make(map[string]bool, len(policies))
	seenConditions := make(map[string]bool, len(expected))
	matchedLogConditions := 0
	platformConditions := 0
	metricTypePattern := regexp.MustCompile(
		`metric\.type="logging\.googleapis\.com/user/([a-z0-9_]+)"`,
	)
	policyKeyPattern := regexp.MustCompile(`^[a-z][a-z0-9_]{0,62}$`)
	for _, policy := range policies {
		if policy.Name != "" {
			t.Errorf("%s contains provider-assigned name", policy.DisplayName)
		}
		if policy.DisplayName == "" || seenPolicies[policy.DisplayName] {
			t.Errorf("alert policy display name is empty or duplicate: %q", policy.DisplayName)
		}
		seenPolicies[policy.DisplayName] = true
		policyKey := policy.UserLabels["acuity_policy"]
		if !policyKeyPattern.MatchString(policyKey) ||
			seenPolicyKeys[policyKey] {
			t.Errorf("%s has empty, unsafe, or duplicate policy key %q", policy.DisplayName, policyKey)
		}
		seenPolicyKeys[policyKey] = true
		if policy.UserLabels["acuity_contract"] != "call_center_v1" ||
			policy.Documentation.MIMEType != "text/markdown" ||
			policy.Documentation.Content == "" ||
			policy.AlertStrategy.AutoClose == "" ||
			len(policy.Conditions) == 0 ||
			len(policy.Conditions) > 6 {
			t.Errorf("%s omits bounded policy metadata", policy.DisplayName)
		}
		if policy.Combiner != "OR" &&
			policy.Combiner != "AND_WITH_MATCHING_RESOURCE" {
			t.Errorf("%s has unsupported combiner %q", policy.DisplayName, policy.Combiner)
		}
		for _, condition := range policy.Conditions {
			if condition.Name != "" || seenConditions[condition.DisplayName] {
				t.Errorf("condition name is provider-assigned, empty, or duplicate: %q", condition.DisplayName)
			}
			seenConditions[condition.DisplayName] = true
			if condition.ConditionMatchedLog != nil {
				matchedLogConditions++
				filter := condition.ConditionMatchedLog.Filter
				required, known := expectedLogMatches[condition.DisplayName]
				if !known ||
					!strings.Contains(filter, `resource.type="cloud_run_revision"`) ||
					!strings.Contains(filter, required) ||
					policy.AlertStrategy.NotificationRateLimit.Period == "" {
					t.Errorf("%s has an unbounded or rate-unlimited log match", condition.DisplayName)
				}
				continue
			}
			if platform, ok := expectedPlatformAlerts[condition.DisplayName]; ok {
				platformConditions++
				threshold := condition.ConditionThreshold
				if !strings.Contains(threshold.Filter, `metric.type="`+platform.metric+`"`) ||
					!strings.Contains(threshold.Filter, `resource.type="`+platform.resourceType+`"`) ||
					!strings.Contains(threshold.Filter, platform.resourceLabel) {
					t.Errorf("%s filter does not select its fixed platform metric: %s", condition.DisplayName, threshold.Filter)
				}
				if threshold.Comparison != "COMPARISON_GT" ||
					threshold.ThresholdValue != platform.threshold ||
					threshold.Duration != platform.duration {
					t.Errorf(
						"%s threshold = %s %v for %s, want GT %v for %s",
						condition.DisplayName,
						threshold.Comparison,
						threshold.ThresholdValue,
						threshold.Duration,
						platform.threshold,
						platform.duration,
					)
				}
				assertDurationMultipleOfMinute(t, condition.DisplayName, threshold.Duration, true)
				if len(threshold.Aggregations) != 1 || threshold.Aggregations[0].PerSeriesAligner == "" {
					t.Errorf("%s omits its aggregation", condition.DisplayName)
				}
				for _, aggregation := range threshold.Aggregations {
					assertDurationMultipleOfMinute(
						t,
						condition.DisplayName+" alignment",
						aggregation.AlignmentPeriod,
						false,
					)
				}
				continue
			}
			want, ok := expected[condition.DisplayName]
			if !ok {
				t.Errorf("unexpected alert condition %q", condition.DisplayName)
				continue
			}
			threshold := condition.ConditionThreshold
			matches := metricTypePattern.FindStringSubmatch(threshold.Filter)
			if len(matches) != 2 || matches[1] != want.metric ||
				!metricNames[want.metric] {
				t.Errorf("%s references unknown metric: %s", condition.DisplayName, threshold.Filter)
			}
			if !strings.Contains(threshold.Filter, `resource.type="cloud_run_`) {
				t.Errorf("%s filter omits monitored resource type", condition.DisplayName)
			}
			if strings.Contains(threshold.Filter, " OR metric.label.") {
				t.Errorf(
					"%s filter mixes metric-label AND/OR restrictions rejected by Cloud Monitoring: %s",
					condition.DisplayName,
					threshold.Filter,
				)
			}
			if threshold.Comparison != "COMPARISON_GT" ||
				threshold.ThresholdValue != want.threshold ||
				threshold.Duration != want.duration {
				t.Errorf(
					"%s threshold = %s %v for %s, want GT %v for %s",
					condition.DisplayName,
					threshold.Comparison,
					threshold.ThresholdValue,
					threshold.Duration,
					want.threshold,
					want.duration,
				)
			}
			assertDurationMultipleOfMinute(t, condition.DisplayName, threshold.Duration, true)
			for _, aggregation := range threshold.Aggregations {
				assertDurationMultipleOfMinute(
					t,
					condition.DisplayName+" alignment",
					aggregation.AlignmentPeriod,
					false,
				)
				if aggregation.PerSeriesAligner == "" {
					t.Errorf("%s omits per-series aligner", condition.DisplayName)
				}
			}
			if threshold.DenominatorFilter != "" {
				denominatorMatches := metricTypePattern.FindStringSubmatch(
					threshold.DenominatorFilter,
				)
				if len(denominatorMatches) != 2 ||
					denominatorMatches[1] != want.metric ||
					len(threshold.DenominatorAggregations) != len(threshold.Aggregations) {
					t.Errorf("%s ratio numerator/denominator do not align", condition.DisplayName)
				}
			}
		}
	}
	if len(seenConditions)-matchedLogConditions-platformConditions != len(expected) ||
		matchedLogConditions != len(expectedLogMatches) ||
		platformConditions != len(expectedPlatformAlerts) {
		t.Errorf(
			"alert condition count = %d, want %d custom metric, %d log match and %d platform metric",
			len(seenConditions),
			len(expected),
			len(expectedLogMatches),
			len(expectedPlatformAlerts),
		)
	}
}

var expectedLogMatches = map[string]string{
	"Cloud SQL connection failed":        `textPayload:"Cloud SQL connection failed"`,
	"Readiness probe failed three times": `textPayload:"READINESS HTTP probe failed 3 times consecutively"`,
}

var expectedPlatformAlerts = map[string]expectedPlatformAlert{
	"Cloud SQL CPU above 80 percent for 15 minutes": {
		"cloudsql.googleapis.com/database/cpu/utilization", "cloudsql_database",
		`database_id="acuity-health-prod:acuity-production"`, 0.8, "900s",
	},
	"Cloud SQL disk above 85 percent for 10 minutes": {
		"cloudsql.googleapis.com/database/disk/utilization", "cloudsql_database",
		`database_id="acuity-health-prod:acuity-production"`, 0.85, "600s",
	},
	"Cloud SQL backends above 80 for five minutes": {
		"cloudsql.googleapis.com/database/postgresql/num_backends", "cloudsql_database",
		`database_id="acuity-health-prod:acuity-production"`, 80, "300s",
	},
	"acuity-web home page failing in more than one region": {
		"monitoring.googleapis.com/uptime_check/check_passed", "uptime_url",
		`resource.label.host="acuityhealth.io"`, 1, "0s",
	},
}

var filterOperatorSpacing = regexp.MustCompile(`[^\sA-Za-z0-9_(](AND|OR)\s|\s(AND|OR)[^\sA-Za-z0-9_(]`)

func TestMonitoringFiltersSeparateBooleanOperatorsWithSpaces(t *testing.T) {
	directory := deployDirectory(t)
	metrics := decodeStrict[[]logMetric](
		t,
		filepath.Join(directory, "observability", "log-metrics.json"),
	)
	policies := decodeStrict[[]alertPolicy](
		t,
		filepath.Join(directory, "observability", "alert-policies.json"),
	)
	filters := make(map[string]string)
	for _, metric := range metrics {
		filters[metric.Name] = metric.Filter
	}
	for _, policy := range policies {
		for _, condition := range policy.Conditions {
			name := policy.DisplayName + "/" + condition.DisplayName
			filters[name] = condition.ConditionThreshold.Filter
			filters[name+" denominator"] = condition.ConditionThreshold.DenominatorFilter
			if condition.ConditionMatchedLog != nil {
				filters[name] = condition.ConditionMatchedLog.Filter
			}
		}
	}
	for name, filter := range filters {
		if filterOperatorSpacing.MatchString(filter) {
			t.Errorf("%s filter has an AND or OR without surrounding spaces: %s", name, filter)
		}
	}
}

func expectedLogMetrics() map[string]expectedMetric {
	counter := func(signal string) expectedMetric {
		return expectedMetric{signal: signal, valueType: "INT64"}
	}
	distribution := func(signal, field string) expectedMetric {
		return expectedMetric{
			signal:         signal,
			valueExtractor: "EXTRACT(jsonPayload." + field + ")",
			valueType:      "DISTRIBUTION",
		}
	}
	expected := map[string]expectedMetric{
		"acuity_backend_route_availability_count":                 counter("acuity_backend_route_availability"),
		"acuity_backend_route_availability_seconds":               distribution("acuity_backend_route_availability", "seconds"),
		"acuity_call_center_handoff_rejection_count":              counter("acuity_call_center_handoff_rejection"),
		"acuity_call_center_inbound_text_drop_count":              counter("acuity_call_center_inbound_text_drop"),
		"acuity_backend_availability_count":                       counter("acuity_backend_availability"),
		"acuity_backend_availability_seconds":                     distribution("acuity_backend_availability", "seconds"),
		"acuity_call_center_webhook_acknowledgement_count":        counter("acuity_call_center_webhook_acknowledgement"),
		"acuity_call_center_webhook_acknowledgement_seconds":      distribution("acuity_call_center_webhook_acknowledgement", "seconds"),
		"acuity_call_center_receipt_queue_depth":                  distribution("acuity_call_center_receipt_queue", "depth"),
		"acuity_call_center_receipt_queue_oldest_age_seconds":     distribution("acuity_call_center_receipt_queue", "oldest_age_seconds"),
		"acuity_call_center_receipt_projection_retry_depth":       distribution("acuity_call_center_receipt_queue", "projection_retry_depth"),
		"acuity_call_center_receipt_related_fact_depth":           distribution("acuity_call_center_receipt_queue", "related_fact_depth"),
		"acuity_call_center_receipt_quarantine_depth":             distribution("acuity_call_center_receipt_queue", "quarantined_depth"),
		"acuity_call_center_receipt_processing_count":             counter("acuity_call_center_receipt_processing"),
		"acuity_call_center_receipt_queue_seconds":                distribution("acuity_call_center_receipt_processing", "queue_seconds"),
		"acuity_call_center_receipt_processing_seconds":           distribution("acuity_call_center_receipt_processing", "processing_seconds"),
		"acuity_call_center_provider_command_count":               counter("acuity_call_center_provider_command"),
		"acuity_call_center_provider_command_queue_seconds":       distribution("acuity_call_center_provider_command", "queue_seconds"),
		"acuity_call_center_provider_command_duration_seconds":    distribution("acuity_call_center_provider_command", "duration_seconds"),
		"acuity_call_center_provider_command_stage_seconds":       distribution("acuity_call_center_provider_command_stage", "seconds"),
		"acuity_call_center_database_pool_acquire_count":          counter("acuity_call_center_database_pool_acquire"),
		"acuity_call_center_database_pool_acquire_seconds":        distribution("acuity_call_center_database_pool_acquire", "seconds"),
		"acuity_backend_database_execution_count":                 counter("acuity_backend_database_execution"),
		"acuity_backend_database_execution_seconds":               distribution("acuity_backend_database_execution", "seconds"),
		"acuity_call_center_database_pool_acquired":               distribution("acuity_call_center_database_pool", "acquired"),
		"acuity_call_center_database_pool_idle":                   distribution("acuity_call_center_database_pool", "idle"),
		"acuity_call_center_database_pool_max":                    distribution("acuity_call_center_database_pool", "max"),
		"acuity_call_center_database_pool_saturation_ratio":       distribution("acuity_call_center_database_pool", "saturation_ratio"),
		"acuity_call_center_sse_stream_active":                    distribution("acuity_call_center_sse_stream", "active"),
		"acuity_call_center_sse_listener_disconnect_count":        counter("acuity_call_center_sse_listener"),
		"acuity_call_center_sse_listener_reconnect_failure_count": counter("acuity_call_center_sse_listener"),
		"acuity_call_center_staff_answer_count":                   counter("acuity_call_center_staff_answer"),
		"acuity_call_center_answer_to_bridge_seconds":             distribution("acuity_call_center_answer_to_bridge", "seconds"),
	}
	expected["acuity_call_center_terminal_staff_occupancy_nonzero_count"] =
		counter("acuity_call_center_terminal_cleanup")
	return expected
}

func expectedAlerts() map[string]expectedAlert {
	return map[string]expectedAlert{
		"Any unavailable additional backend route":                  {"acuity_backend_route_availability_count", 0, "0s"},
		"Additional backend route p99 above one second":             {"acuity_backend_route_availability_seconds", 1, "0s"},
		"Any unavailable webhook acknowledgement":                   {"acuity_call_center_webhook_acknowledgement_count", 0, "0s"},
		"Webhook acknowledgement p99 above one second":              {"acuity_call_center_webhook_acknowledgement_seconds", 1, "0s"},
		"Oldest receipt above 30 seconds":                           {"acuity_call_center_receipt_queue_oldest_age_seconds", 30, "60s"},
		"Receipt depth above 64 for five minutes":                   {"acuity_call_center_receipt_queue_depth", 64, "300s"},
		"Any quarantined provider receipt":                          {"acuity_call_center_receipt_quarantine_depth", 1, "0s"},
		"Any dropped patient text":                                  {"acuity_call_center_inbound_text_drop_count", 0, "0s"},
		"Dial command queue p95 above one second":                   {"acuity_call_center_provider_command_queue_seconds", 1, "60s"},
		"Rejected start ring-window command":                        {"acuity_call_center_provider_command_count", 0, "0s"},
		"Degraded caller audio after rejected stop ring-window":     {"acuity_call_center_provider_command_count", 0, "0s"},
		"Degraded caller audio after ambiguous stop ring-window":    {"acuity_call_center_provider_command_count", 0, "0s"},
		"Ambiguous service provider command":                        {"acuity_call_center_provider_command_count", 0, "0s"},
		"Ambiguous worker provider command":                         {"acuity_call_center_provider_command_count", 0, "0s"},
		"Service database acquisition timeout":                      {"acuity_call_center_database_pool_acquire_count", 0, "0s"},
		"Worker database acquisition timeout":                       {"acuity_call_center_database_pool_acquire_count", 0, "0s"},
		"Service database saturation above 0.8":                     {"acuity_call_center_database_pool_saturation_ratio", 0.8, "300s"},
		"Worker database saturation above 0.8":                      {"acuity_call_center_database_pool_saturation_ratio", 0.8, "300s"},
		"More than three listener disconnects in five minutes":      {"acuity_call_center_sse_listener_disconnect_count", 3, "0s"},
		"Any listener reconnect failure":                            {"acuity_call_center_sse_listener_reconnect_failure_count", 0, "0s"},
		"Lost Staff answer race ratio above 0.5":                    {"acuity_call_center_staff_answer_count", 0.5, "0s"},
		"At least ten Staff answers in five minutes":                {"acuity_call_center_staff_answer_count", 9, "0s"},
		"Answer-to-Bridge p95 above eight seconds":                  {"acuity_call_center_answer_to_bridge_seconds", 8, "60s"},
		"Any terminal Staff occupancy beyond reconciliation window": {"acuity_call_center_terminal_staff_occupancy_nonzero_count", 0, "60s"},
	}
}

func deployDirectory(t *testing.T) string {
	t.Helper()
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate deploy contract test")
	}
	return filepath.Dir(filename)
}

func decodeStrict[T any](t *testing.T, path string) T {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var result T
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&result); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	return result
}

func assertDurationMultipleOfMinute(
	t *testing.T,
	name, duration string,
	allowZero bool,
) {
	t.Helper()
	if !strings.HasSuffix(duration, "s") {
		t.Errorf("%s duration %q is not seconds", name, duration)
		return
	}
	seconds, err := strconv.Atoi(strings.TrimSuffix(duration, "s"))
	if err != nil || (!allowZero && seconds == 0) || seconds%60 != 0 {
		t.Errorf("%s duration %q is not a supported minute multiple", name, duration)
	}
}
