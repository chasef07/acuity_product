package humancalling

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/chasef07/acuity_product/backend/internal/access"
)

func TestPlaybackCapabilityLastsOneListenAndNeverMoreThanFifteenMinutes(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, time.December, 1, 12, 0, 0, 0, time.UTC)
	module := &Module{
		now:         func() time.Time { return now },
		playbackKey: []byte("abcdef0123456789abcdef0123456789"),
	}
	identity := access.Identity{Subject: "playback-lifetime-subject", EmailVerified: true}
	for _, check := range []struct {
		durationSeconds int64
		lifetime        time.Duration
	}{
		{0, 5 * time.Minute},
		{12, 5*time.Minute + 12*time.Second},
		{120, 7 * time.Minute},
		{10 * 60, 15 * time.Minute},
		{4 * 60 * 60, 15 * time.Minute},
	} {
		for _, kind := range []PlaybackKind{PlaybackVoicemail, PlaybackCallRecording} {
			capability, err := module.issuePlaybackCapability(
				"10000000-0000-4000-8000-000000000001", kind, identity, check.durationSeconds,
			)
			if err != nil {
				t.Fatalf("issue %s capability for %ds: %v", kind, check.durationSeconds, err)
			}
			if got := capability.ExpiresAt.Sub(now); got != check.lifetime {
				t.Errorf("%s capability for %ds lasts %s, want %s", kind, check.durationSeconds, got, check.lifetime)
			}
			raw, err := base64.RawURLEncoding.DecodeString(strings.Split(capability.Token, ".")[0])
			if err != nil {
				t.Fatalf("decode %s capability: %v", kind, err)
			}
			var claims playbackClaims
			if err := json.Unmarshal(raw, &claims); err != nil || claims.ExpiresAt != capability.ExpiresAt.Unix() {
				t.Fatalf("%s capability claims = %#v, %v", kind, claims, err)
			}
		}
	}
	capability, err := module.issuePlaybackCapability(
		"10000000-0000-4000-8000-000000000001", PlaybackVoicemail, identity, 120,
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := module.parsePlaybackCapability(capability.Token); err != nil {
		t.Fatalf("fresh capability was refused: %v", err)
	}
	now = capability.ExpiresAt
	if _, err := module.parsePlaybackCapability(capability.Token); err == nil {
		t.Fatal("an expired capability still opened playback")
	}
}
