package input

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewCrouchLockModifier(t *testing.T) {
	for _, testcase := range []struct {
		name       string
		holdCrouch bool
		want       string
	}{
		{"CrouchLock", true, `+Bindings=(Name="Duck",Command="Button m_bDuckButton | InputToggleDuck | OnRelease InputToggleDuck")`},
		{"Defaults", false, `+Bindings=(Name="Duck",Command="Button m_bDuckButton | InputToggleDuck")`},
	} {
		t.Run(testcase.name, func(t *testing.T) {
			mod := CrouchLock(testcase.holdCrouch)

			ok, match := mod.Match(t.Context(), []byte(`+Bindings=(Name="Duck",Command="old")`))
			require.True(t, ok)
			data, _ := mod.Value(t.Context(), match)
			require.Equal(t, testcase.want, string(data))
		})
	}
}
