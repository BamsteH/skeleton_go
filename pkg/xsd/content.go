package xsd

import (
	"encoding/xml"
)

type GenericContent interface {
	Attributes() []Attribute
	Elements() []Element
	ContainsText() bool
	GoTextTypeName() string
	compile(*Schema, *Element)
}
type SimpleContent struct {
	XMLName     xml.Name     `xml:"http://www.w3.org/2001/XMLSchema simpleContent"`
	Extension   *Extension   `xml:"extension"`
	Restriction *Restriction `xml:"restriction"`
	schema      *Schema
}

func (sc *SimpleContent) Attributes() []Attribute {
	if sc.Extension != nil {
		return sc.Extension.Attributes()
	} else if sc.Restriction != nil {
		return sc.Restriction.Attributes()
	}
	return []Attribute{}
}

func (sc *SimpleContent) ContainsText() bool {
	return (sc.Extension != nil && sc.Extension.ContainsText()) || (sc.Restriction != nil && sc.Restriction.ContainsText())
}

func (sc *SimpleContent) GoTextTypeName() string {
	if sc.Extension != nil {
		return sc.Extension.GoTextTypeName()
	} else if sc.Restriction != nil {
		return sc.Restriction.GoTextTypeName()
	}
	return "string"
}

func (sc *SimpleContent) Elements() []Element {
	if sc.Extension != nil {
		return sc.Extension.Elements()
	}
	return []Element{}
}

func (sc *SimpleContent) compile(sch *Schema, parentElement *Element) {
	sc.schema = sch
	if sc.Extension != nil {
		sc.Extension.compile(sch, parentElement)
	}
	if sc.Restriction != nil {
		sc.Restriction.compile(sch, parentElement)
	}
}

type ComplexContent struct {
	XMLName     xml.Name     `xml:"http://www.w3.org/2001/XMLSchema complexContent"`
	Extension   *Extension   `xml:"extension"`
	Restriction *Restriction `xml:"restriction"`
	schema      *Schema
}

func (cc *ComplexContent) Attributes() []Attribute {
	if cc.Extension != nil {
		return cc.Extension.Attributes()
	} else if cc.Restriction != nil {
		return cc.Restriction.Attributes()
	}
	return []Attribute{}
}

func (cc *ComplexContent) Elements() []Element {
	if cc.Extension != nil {
		return cc.Extension.Elements()
	}
	return []Element{}
}

func (cc *ComplexContent) ContainsText() bool {
	return (cc.Extension != nil && cc.Extension.ContainsText()) || (cc.Restriction != nil && cc.Restriction.ContainsText())
}

func (cc *ComplexContent) GoTextTypeName() string {
	if cc.Extension != nil {
		return cc.Extension.GoTextTypeName()
	} else if cc.Restriction != nil {
		return cc.Restriction.GoTextTypeName()
	}
	return "string"
}

func (cc *ComplexContent) compile(sch *Schema, parentElement *Element) {
	cc.schema = sch
	if cc.Extension != nil {
		cc.Extension.compile(sch, parentElement)
	}
	if cc.Restriction != nil {
		if cc.Extension != nil {
			panic("Not implemented: xsd:complexContent defines xsd:restriction and xsd:extension")
		}
		cc.Restriction.compile(sch, parentElement)
	}
}
