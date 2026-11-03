// Package aivact verifies prepared exact-update contracts without invoking an LLM.
package aivact

import (
	"context"
	"errors"
	"os"
	"regexp"
	"sort"
	"time"

	"github.com/Aivact/Aivact/internal/connectors"
	"github.com/Aivact/Aivact/internal/jsonutil"
	"github.com/Aivact/Aivact/internal/storage"
	"github.com/Aivact/Aivact/schemas"
)

const Version = "0.1.0-alpha.2"
const RuleVersion = "exact-update/1"
const Canonicalization = "aivact-json/2"

var taskID = regexp.MustCompile(`^[a-f0-9]{32}$`)
var ErrTaskID = errors.New("Invalid task ID")

type Report = map[string]any

// Verifier is safe for concurrent use. Its configuration is immutable after loading.
type Verifier struct {
	config      map[string]any
	root, state string
}

// NewVerifier loads configuration. Only the trusted preparation process should create state.
func NewVerifier(path string, createState bool) (*Verifier, error) {
	c, r, s, e := loadConfig(path)
	if e != nil {
		return nil, e
	}
	if e = storage.State(s, createState); e != nil {
		return nil, e
	}
	return &Verifier{c, r, s}, nil
}
func (v *Verifier) Ready() bool {
	a, e := os.Stat(v.root)
	if e != nil || !a.IsDir() {
		return false
	}
	return storage.State(v.state, false) == nil
}
func ValidTaskID(id string) bool { return taskID.MatchString(id) }
func timestamp() string          { return time.Now().UTC().Format(time.RFC3339Nano) }

type record struct {
	row      map[string]any
	position int
}

func index(rows []any, key string) (map[string]record, error) {
	m := map[string]record{}
	for i, x := range rows {
		r, ok := x.(map[string]any)
		if !ok {
			return nil, connectors.ErrObservation
		}
		k, ok := r[key].(string)
		if !ok || k == "" {
			return nil, errors.New("Record keys must be nonempty unique strings")
		}
		if _, ok = m[k]; ok {
			return nil, errors.New("Record keys must be nonempty unique strings")
		}
		m[k] = record{r, i + 1}
	}
	return m, nil
}
func sortedUnion(a, b map[string]any) []string {
	m := map[string]bool{}
	for k := range a {
		m[k] = true
	}
	for k := range b {
		m[k] = true
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Prepare seals an operator-approved recipe against an independent baseline read.
func (v *Verifier) Prepare(ctx context.Context, name string) (map[string]any, error) {
	x, ok := v.config["recipes"].(map[string]any)[name]
	if !ok {
		return nil, errors.New("Unknown recipe")
	}
	r := x.(map[string]any)
	s := v.config["sources"].(map[string]any)[r["source"].(string)].(map[string]any)
	reader := connectors.Read
	schemaVersion, rule := 2, RuleVersion
	if recordOperations(r) {
		reader = connectors.ReadRecords
		schemaVersion, rule = 3, RecordRuleVersion
	}
	baseline, e := reader(ctx, v.root, s)
	if e != nil {
		return nil, e
	}
	records, e := index(baseline, r["key"].(string))
	if e != nil {
		return nil, e
	}
	expected, e := expectedRecords(baseline, r)
	if e != nil {
		return nil, e
	}
	id := storage.ID()
	prepared := timestamp()
	task := map[string]any{"schema_version": schemaVersion, "canonicalization": Canonicalization, "rule_version": rule, "id": id, "prepared_at": prepared, "recipe": r, "source": s, "root": v.root, "baseline": baseline, "expected": expected}
	schema := "contract"
	if schemaVersion == 3 {
		schema = "contract3"
	}
	normalized, err := jsonutil.Clone(task)
	if err != nil || schemas.Validate(schema, normalized) != nil {
		return nil, errors.New("Prepared contract does not match supported schema")
	}
	h, e := jsonutil.Hash(task)
	if e != nil {
		return nil, e
	}
	data, e := jsonutil.Canonical(map[string]any{"task": task, "sha256": h})
	if e != nil {
		return nil, e
	}
	if e = ctx.Err(); e != nil {
		return nil, connectors.ErrObservation
	}
	if e = storage.Publish(v.state, id+".json", data); e != nil {
		return nil, e
	}
	return map[string]any{"task_id": id, "contract_sha256": h, "records": len(records), "prepared_at": prepared}, nil
}

// Verify returns unknown when evidence is unavailable or invalid. includeValues nil
// follows the local configuration; remote callers should pass an explicit false.
func (v *Verifier) Verify(ctx context.Context, id string, includeValues *bool) (Report, error) {
	if !ValidTaskID(id) {
		return nil, ErrTaskID
	}
	report := Report{"schema_version": 1, "task_id": id, "observed_at": timestamp(), "status": "unknown", "issues": []any{}, "rule_version": RuleVersion}
	if e := v.evaluate(ctx, id, report); e != nil {
		report["error"] = e.Error()
	}
	report["status_code"] = StatusCode(report["status"].(string))
	show, _ := v.config["include_evidence_values"].(bool)
	if includeValues != nil {
		show = *includeValues
	}
	report["evidence_detail"] = "summary"
	if show {
		report["evidence_detail"] = "full"
	}
	issues := report["issues"].([]any)
	report["issue_count"] = len(issues)
	if !show {
		summary := make([]any, 0, len(issues))
		for _, i := range issues {
			summary = append(summary, map[string]any{"check": i.(map[string]any)["check"]})
		}
		report["issues"] = summary
		if scope, ok := report["scope"].(map[string]any); ok {
			scope["field_count"] = len(scope["fields"].([]any))
			delete(scope, "fields")
		}
	}
	return report, nil
}

func (v *Verifier) evaluate(ctx context.Context, id string, report Report) error {
	b, e := storage.Read(v.state, id+".json", storage.MaxStateBytes)
	if e != nil {
		return e
	}
	x, e := jsonutil.Decode(b)
	if e != nil {
		return e
	}
	env, ok := x.(map[string]any)
	if !ok || len(env) != 2 {
		return errors.New("Invalid stored contract")
	}
	task, ok := env["task"].(map[string]any)
	if !ok {
		return errors.New("Invalid stored contract")
	}
	schema := "contract"
	modern := jsonutil.Equal(task["schema_version"], 3) && task["rule_version"] == RecordRuleVersion
	legacy := jsonutil.Equal(task["schema_version"], 2) && task["rule_version"] == RuleVersion
	if (!modern && !legacy) || task["canonicalization"] != Canonicalization {
		return errors.New("Unsupported stored contract version; prepare a new contract")
	}
	if modern {
		schema = "contract3"
	}
	if schemas.Validate(schema, task) != nil {
		return errors.New("Stored contract does not match published schema")
	}

	h, e := jsonutil.Hash(task)
	if e != nil || h != env["sha256"] || task["id"] != id {
		return errors.New("Stored contract integrity check failed")
	}
	if task["root"] != v.root {
		return errors.New("Configured source root changed since preparation")
	}
	r := task["recipe"].(map[string]any)
	source := r["source"].(string)
	configured, ok := v.config["sources"].(map[string]any)[source]
	if !ok || !jsonutil.Equal(configured, task["source"]) {
		return errors.New("Source configuration changed since preparation")
	}
	baseline := task["baseline"].([]any)
	expected := task["expected"].(map[string]any)
	derived, err := expectedRecords(baseline, r)
	if err != nil || !jsonutil.Equal(derived, expected) || operationScope(r, task["source"].(map[string]any)) != nil {
		return errors.New("Stored expectation does not match approved operations")
	}
	report["rule_version"] = task["rule_version"]
	fields := map[string]any{}
	for _, x := range baseline {
		for k := range x.(map[string]any) {
			fields[k] = nil
		}
	}
	for _, row := range expected {
		for k := range row.(map[string]any) {
			fields[k] = nil
		}
	}
	fieldList := []any{}
	for _, k := range sortedUnion(fields, nil) {
		fieldList = append(fieldList, k)
	}
	report["contract_sha256"] = h
	report["scope"] = map[string]any{"source": source, "key": r["key"], "expected_records": len(expected), "fields": fieldList, "preserve_unrequested_fields": true}
	reader := connectors.Read
	if modern {
		reader = connectors.ReadRecords
	}
	observed, e := reader(ctx, v.root, task["source"].(map[string]any))
	if e != nil {
		return e
	}
	report["observed_at"] = timestamp()
	h, e = jsonutil.Hash(observed)
	if e != nil {
		return e
	}
	report["observation_sha256"] = h
	actual, e := index(observed, r["key"].(string))
	if e != nil {
		return e
	}
	actualKeys := map[string]any{}
	for k := range actual {
		actualKeys[k] = nil
	}
	issues := []any{}
	for _, key := range sortedUnion(expected, actualKeys) {
		want, wok := expected[key]
		got, gok := actual[key]
		if !gok {
			issues = append(issues, map[string]any{"check": "record_preserved", "record": key, "expected": want, "observed": nil})
			continue
		}
		if !wok {
			issues = append(issues, map[string]any{"check": "no_extra_records", "record": key, "expected": nil, "observed": got.row})
			continue
		}
		w := want.(map[string]any)
		for _, field := range sortedUnion(w, got.row) {
			a, aok := w[field]
			b, bok := got.row[field]
			if !aok || !bok || !jsonutil.Equal(a, b) {
				issues = append(issues, map[string]any{"check": "field_matches", "record": key, "field": field, "expected": a, "observed": b, "field_present": bok, "evidence": map[string]any{"source": source, "record_position": got.position}})
			}
		}
	}
	report["issues"] = issues
	report["records_checked"] = len(actual)
	report["transition"] = transitionSummary(baseline, expected, observed, r["key"].(string))
	if modern {
		report["record_operations"] = recordOperationSummary(baseline, expected, observed, r)
	}
	report["status"] = "passed"
	if len(issues) > 0 {
		report["status"] = "failed"
	}
	return nil
}
