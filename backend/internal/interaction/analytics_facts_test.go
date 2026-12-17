package interaction

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestAnalyticsFactsVersionTracksScorecardCatalogs(t *testing.T) {
	catalog := fmt.Sprint(ScorecardJudgeVersion, juryScorecardVersions, scorecardNoAtOrBelow)
	for _, version := range juryScorecardVersions {
		catalog += fmt.Sprint(version, juryQuestions(version))
		for _, question := range ScorecardQuestionsForVersion(version) {
			catalog += fmt.Sprint(question.Key, question.Source, question.Failure, question.Label)
		}
	}
	const pinned = "1b0aeee2fb671fdaef063dda81850c583dfc61440baa4a96d87c996101861f06"
	if got := fmt.Sprintf("%x", sha256.Sum256([]byte(catalog))); analyticsFactsVersion != 5 || got != pinned {
		t.Fatalf("scorecard catalogs changed (fingerprint %s): bump analyticsFactsVersion (now %d) and re-pin", got, analyticsFactsVersion)
	}
}
