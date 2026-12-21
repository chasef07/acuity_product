package humancalling

import (
	"errors"
	"fmt"
	"testing"
)

func TestHangupTargetAlreadyGoneOnlyCoversAbsentHangupTargets(t *testing.T) {
	t.Parallel()
	ended := classifyTelnyxError(422, []byte(`{"errors":[{"code":"90018"}]}`))
	for _, test := range []struct {
		name   string
		action CommandAction
		err    error
		want   bool
	}{
		{"ended Hangup target", CommandHangupLeg, ended, true},
		{"wrapped absent Hangup target", CommandHangupLeg, fmt.Errorf("%w: gone", ErrProviderTargetAbsent), true},
		{"absent Bridge target", CommandBridge, ended, false},
		{"other Hangup failure", CommandHangupLeg, errors.New("timeout"), false},
		{"Hangup without error", CommandHangupLeg, nil, false},
	} {
		if got := hangupTargetAlreadyGone(ProviderCommand{Action: test.action}, test.err); got != test.want {
			t.Errorf("%s: got %v, want %v", test.name, got, test.want)
		}
	}
}
