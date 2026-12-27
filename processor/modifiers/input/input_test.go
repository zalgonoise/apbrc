package input

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/zalgonoise/apbrc/config"
)

func TestInputBindings(t *testing.T) {
	dir := t.TempDir()
	path := dir + inputBindingsModifierPath
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0755))

	const (
		unchanged = `; +Bindings=(Name="Sprint",Command="comment")` + "\n" +
			`-Bindings=(Name="Duck",Command="disabled")` + "\r\n" +
			`.Bindings=(Name="Sprint",Command="other")` + "\n"
		defaults = unchanged +
			`+Bindings=(Name="Sprint",Command="InputSprinting | OnRelease InputStopSprinting",Group="Movement")` + "\n" +
			`+Bindings=(Name="Duck",AdditionalName1="C",Command="Button m_bDuckButton | InputToggleDuck",OnFootOnly=true)` + "\r\n"
		modified = unchanged +
			`+Bindings=(Name="Sprint",Command="InputStopSprinting | OnRelease InputSprinting",Group="Movement")` + "\n" +
			`+Bindings=(Name="Duck",AdditionalName1="C",Command="Button m_bDuckButton | InputToggleDuck | OnRelease InputToggleDuck",OnFootOnly=true)` + "\r\n"
	)
	require.NoError(t, os.WriteFile(path, []byte(defaults), 0600))

	for _, tc := range []struct {
		cfg  config.InputConfig
		want string
	}{
		{config.InputConfig{SprintLock: true, CrouchHold: true}, modified},
		{config.InputConfig{Reset: true}, defaults},
	} {
		mod := Input(tc.cfg, slog.Default())
		require.NoError(t, mod.Apply(t.Context(), dir))
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		require.Equal(t, tc.want, string(data))
	}
}
