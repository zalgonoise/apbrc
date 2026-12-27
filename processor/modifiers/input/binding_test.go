package input

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBindingRoundTrip(t *testing.T) {
	data, err := os.ReadFile("../internal/testdata/sprint/complete_orig/APB Reloaded/APBGame/Config/DefaultInput.ini")
	require.NoError(t, err)

	for line := range strings.Lines(string(data)) {
		if !strings.Contains(line, "Bindings=(") {
			continue
		}

		parts := strings.SplitN(line, `"`, 3)
		require.Len(t, parts, 3)
		mod := BindingModifier{Mode: Mode(line[0]), Name: parts[1]}
		b, ok := mod.parse(line)
		require.True(t, ok, line)
		require.Equal(t, line, b.String())
	}
}

func TestBindingModifier(t *testing.T) {
	mod := BindingModifier{
		Mode: Imported,
		Name: "LeftMouseButton",
		Update: func(b *Binding) {
			b.Mode = Enabled
			b.Set("Name", "RightMouseButton")
			b.Set("AdditionalName1", "H")
			b.SetCommand("StartVehicleHorn", "OnRelease StopVehicleHorn")
			b.Set("Group", "Vehicle")
			b.Set("OnFootOnly", nil)
			b.Set("DrivingVehicleOnly", true)
			b.Set("Shift", false)
		},
	}

	const line = `.Bindings=(Name="LeftMouseButton", AdditionalName1="F",Command="Fire",Group="Combat",OnFootOnly=true,Shift=True)` + "\r\n"
	const want = `+Bindings=(Name="LeftMouseButton", AdditionalName1="H",Command="StartVehicleHorn | OnRelease StopVehicleHorn",Group="Vehicle",Shift=false,DrivingVehicleOnly=true)` + "\r\n"
	ok, match := mod.Match(t.Context(), []byte(line))
	require.True(t, ok)
	data, value := mod.Value(t.Context(), match)
	require.Equal(t, want, string(data))
	require.Equal(t, want, value.(fmt.Stringer).String())
}

func TestBindingModifierMatch(t *testing.T) {
	mod := BindingModifier{Mode: Disabled, Name: "Escape", Update: func(b *Binding) { b.Mode = Imported }}
	for _, line := range []string{
		`+Bindings=(Name="Escape",Command="ShowMenu")`,
		`-Bindings=(Name="EscapeOther",Command="ShowMenu")`,
		`; -Bindings=(Name="Escape",Command="ShowMenu")`,
		`-Bindings=(Name="Escape",Command="ShowMenu"`,
		`-Bindings=(Name="Escape",Command="unclosed)`,
		`-Bindings=(Name="Escape",Command="ShowMenu") trailing`,
	} {
		ok, _ := mod.Match(t.Context(), []byte(line))
		require.False(t, ok, line)
	}

	const binding = `Bindings=(Name="Escape",Command="Say \"hello, (world)\" | ShowMenu",Group="UI", Control=True,Group="UI")`
	ok, match := mod.Match(t.Context(), []byte("-"+binding))
	require.True(t, ok)
	data, _ := mod.Value(t.Context(), match)
	require.Equal(t, "."+binding, string(data))
}
