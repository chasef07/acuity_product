package interaction

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
)

func TestFailuresAreActionableInV12ThroughV8(t *testing.T) {
	six := []string{"knowledge_available", "office_question_answered", "appointment_datetime_correct", "call_ended_correctly", "transfer_policy_followed", "emergency_policy_followed"}
	for _, version := range []string{ScorecardJudgeVersion, v11JudgeVersion, v10JudgeVersion, v9JudgeVersion, v8JudgeVersion} {
		keys := six
		if version == ScorecardJudgeVersion {
			keys = slices.Concat(six, []string{"insurance_listed"})
		}
		var catalog []string
		for _, question := range ScorecardQuestionsForVersion(version) {
			if question.Source == "judge" {
				catalog = append(catalog, question.Key)
			}
		}
		if !reflect.DeepEqual(catalog, keys) {
			t.Fatalf("%s judges = %v, want %v", version, catalog, keys)
		}
		results := map[string]any{}
		for _, key := range keys {
			results[key] = map[string]any{"verdict": false, "probability": 0.4667, "votes": map[string]float64{"a": 0.1, "b": 0.3, "c": 1.0}}
		}
		raw, err := json.Marshal(map[string]any{"evaluatorVersion": version, "status": "complete", "jurors": []string{"a", "b", "c"}, "servedModels": map[string]any{"a": "a-served", "b": nil, "c": "c-served"}, "results": results})
		if err != nil {
			t.Fatal(err)
		}
		answers := judgeAnswers(raw)
		if len(answers) != len(keys) || slices.ContainsFunc(answers, func(answer scorecardAnswer) bool {
			return answer.Answer || !scorecardQuestionByKey[answer.Question].Failure
		}) {
			t.Fatalf("every false %s verdict must be actionable: %+v", version, answers)
		}
		var flagged []string
		for _, flag := range readEvaluation(raw).Flags {
			flagged = append(flagged, flag.Check)
		}
		if !reflect.DeepEqual(flagged, keys) {
			t.Fatalf("%s failure flags = %v, want %v", version, flagged, keys)
		}
	}
}
