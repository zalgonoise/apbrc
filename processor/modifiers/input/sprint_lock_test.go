package input

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewSprintLockModifier(t *testing.T) {
	for _, testcase := range []struct {
		name         string
		alwaysSprint bool
		want         string
	}{
		{"SprintLock", true, `+Bindings=(Name="Sprint",Command="InputStopSprinting | OnRelease InputSprinting")`},
		{"Defaults", false, `+Bindings=(Name="Sprint",Command="InputSprinting | OnRelease InputStopSprinting")`},
	} {
		t.Run(testcase.name, func(t *testing.T) {
			mod := SprintLock(testcase.alwaysSprint)

			ok, match := mod.Match(t.Context(), []byte(`+Bindings=(Name="Sprint",Command="old")`))
			require.True(t, ok)
			data, _ := mod.Value(t.Context(), match)
			require.Equal(t, testcase.want, string(data))
		})
	}
}
