package xsd

import (
	"strings"

	"github.com/iancoleman/strcase"
)

// Internal XSD reference. Examples: "xml:lang", "cpe2:platform-specification".
type reference string

func (ref reference) NsPrefix() string {
	colonPos := strings.Index(string(ref), ":")
	if colonPos == -1 {
		return ""
	}
	return string(ref)[0:colonPos]
}

func (ref reference) Name() string {
	colonPos := strings.Index(string(ref), ":")
	return string(ref)[colonPos+1:]
}

func (ref reference) GoName() string {
	if ref.NsPrefix() == "" {
		return GoName(ref.Name())
	}
	return GoName(ref.NsPrefix()) + GoName(ref.Name())
}

func GoName(name string) string {
	if name == "" {
		return ""
	}
	if strings.ToUpper(name) == name {
		return name
	}
	hasLowercase := false
	for _, r := range name {
		if r >= 'a' && r <= 'z' {
			hasLowercase = true
			break
		}
	}

	if !hasLowercase {
		return name
	}

	if name[0] >= 'A' && name[0] <= 'Z' &&
		!strings.ContainsAny(name, "_-.") {
		return name
	}

	return strcase.ToCamel(name)
}
