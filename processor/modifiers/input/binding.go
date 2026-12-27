package input

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Mode is the prefix of a DefaultInput.ini binding.
type Mode byte

const (
	Disabled Mode = '-'
	Imported Mode = '.'
	Enabled  Mode = '+'
)

// BindingModifier edits a single binding identified by its original mode and name.
type BindingModifier struct {
	Mode   Mode
	Name   string
	Update func(*Binding)
}

func (m BindingModifier) Match(_ context.Context, line []byte) (bool, string) {
	if len(line) == 0 || Mode(line[0]) != m.Mode || m.Update == nil {
		return false, ""
	}

	match := string(line)
	if _, ok := m.parse(match); !ok {
		return false, ""
	}

	// Pass the complete match to Value so edits retain unrelated fields.
	return true, match
}

func (m BindingModifier) Value(_ context.Context, match string) ([]byte, any) {
	b, ok := m.parse(match)
	if !ok || m.Update == nil {
		return []byte(match), nil
	}

	m.Update(&b)

	return []byte(b.String()), b
}

// Binding keeps the original field order, spacing and line ending. A key may
// appear more than once (for example Group in DefaultInput.ini).
type Binding struct {
	Mode   Mode
	name   string
	fields []field
	ending string
}

type field struct {
	key, prefix, value string
}

var (
	bindingStart = regexp.MustCompile(`^([+.-])Bindings=\(Name="([^"]*)"`)
	bindingField = regexp.MustCompile(`^(,\s*(\w+)\s*=\s*)("(?:[^"\\]|\\.)*"|[^,()"\s]+)`)
	fieldName    = regexp.MustCompile(`^\w+$`)
)

func (m BindingModifier) parse(line string) (Binding, bool) {
	start := bindingStart.FindStringSubmatch(line)
	if start == nil || Mode(start[1][0]) != m.Mode || start[2] != m.Name {
		return Binding{}, false
	}

	b := Binding{Mode: m.Mode, name: m.Name}
	line = line[len(start[0]):]
	for strings.HasPrefix(line, ",") {
		f := bindingField.FindStringSubmatch(line)
		if f == nil || strings.EqualFold(f[2], "Name") {
			return Binding{}, false
		}

		b.fields = append(b.fields, field{key: f[2], prefix: f[1], value: f[3]})
		line = line[len(f[0]):]
	}

	if line != ")" && line != ")\n" && line != ")\r\n" {
		return Binding{}, false
	}

	b.ending = line[1:]
	return b, true
}

// Set replaces or adds a field, quoting strings and removing fields set to nil.
// Name identifies the binding and cannot be edited.
func (b *Binding) Set(key string, value any) {
	if strings.EqualFold(key, "Name") || !fieldName.MatchString(key) {
		return
	}

	if value == nil {
		b.fields = slices.DeleteFunc(b.fields, func(f field) bool { return f.key == key })
		return
	}

	var raw string
	if s, ok := value.(string); ok {
		raw = strconv.Quote(s)
	} else {
		raw = fmt.Sprint(value)
	}

	found := false
	for i, f := range b.fields {
		if f.key == key {
			b.fields[i].value = raw
			found = true
		}
	}
	if !found {
		b.fields = append(b.fields, field{key: key, prefix: "," + key + "=", value: raw})
	}
}

// SetCommand sets the ordered list of actions performed by the binding.
func (b *Binding) SetCommand(commands ...string) {
	b.Set("Command", strings.Join(commands, " | "))
}

func (b Binding) String() string {
	var s strings.Builder
	s.WriteByte(byte(b.Mode))
	s.WriteString(`Bindings=(Name="`)
	s.WriteString(b.name)
	s.WriteByte('"')
	for _, f := range b.fields {
		s.WriteString(f.prefix)
		s.WriteString(f.value)
	}
	s.WriteByte(')')
	s.WriteString(b.ending)

	return s.String()
}
