package xsd

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/net/html/charset"
)

// Schema is the root XSD element.
type Schema struct {
	XMLName               xml.Name         `xml:"http://www.w3.org/2001/XMLSchema schema"`
	Xmlns                 Xmlns            `xml:"-"`
	TargetNamespace       string           `xml:"targetNamespace,attr"`
	Annotation            *Annotation      `xml:"annotation"`
	Includes              []Include        `xml:"include"`
	Imports               []Import         `xml:"import"`
	Elements              []Element        `xml:"element"`
	Attributes            []Attribute      `xml:"attribute"`
	AttributeGroups       []AttributeGroup `xml:"attributeGroup"`
	ComplexTypes          []ComplexType    `xml:"complexType"`
	SimpleTypes           []SimpleType     `xml:"simpleType"`
	importedModules       map[string]*Schema
	ModulesPath           string `xml:"-"`
	filePath              string
	inlinedElements       []Element
	goPackageNameOverride string
}

func ReadSchemaFromFile(xsdPath string) (*Schema, error) {
	xsdPathClean := filepath.Clean(xsdPath)
	f, err := os.Open(xsdPathClean)
	if err != nil {
		return nil, err
	}
	defer func() {
		err := f.Close()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error while closing file %s, %v", xsdPathClean, err)
		}
	}()

	schema, err := parseSchema(f)
	if err != nil {
		return nil, fmt.Errorf("%w; while processing %s", err, xsdPath)
	}

	return schema, nil
}

func parseSchema(f io.Reader) (*Schema, error) {
	schema := Schema{importedModules: map[string]*Schema{}}
	d := xml.NewDecoder(f)
	d.CharsetReader = charset.NewReaderLabel

	if err := d.Decode(&schema); err != nil {
		return nil, fmt.Errorf("error decoding XSD: %w", err)
	}

	return &schema, nil
}

func (sch *Schema) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	sch.Xmlns = parseXmlns(start)

	type s Schema
	ss := (*s)(sch)
	return d.DecodeElement(ss, &start)
}

func (sch *Schema) compile() {
	if sch.TargetNamespace == "" {
		fmt.Fprintf(os.Stderr, "Warning: missing explicit /xsd:chema/@targetNamespace; using '%s' instead\n", sch.GoPackageName())
		sch.TargetNamespace = sch.GoPackageName()
	}

	for idx := range sch.Elements {
		el := &sch.Elements[idx]
		el.compile(sch, nil)
	}
	for idx := range sch.AttributeGroups {
		att := &sch.AttributeGroups[idx]
		att.compile(sch, nil)
	}
	for idx := range sch.ComplexTypes {
		ct := &sch.ComplexTypes[idx]
		ct.compile(sch, nil)
	}
	for idx := range sch.SimpleTypes {
		st := &sch.SimpleTypes[idx]
		st.compile(sch, nil)
	}
}

func (sch *Schema) findReferencedAttribute(ref reference) *Attribute {
	innerSchema := sch.findReferencedSchemaByPrefix(ref.NsPrefix())
	if innerSchema == nil {
		panic("Internal error: referenced attribute '" + ref + "' cannot be found.")
	}
	return innerSchema.GetAttribute(ref.Name())
}

func (sch *Schema) findReferencedElement(ref reference) *Element {
	innerSchema := sch.findReferencedSchemaByPrefix(ref.NsPrefix())
	if innerSchema == nil {
		panic("Internal error: referenced element '" + string(ref) + "' cannot be found.")
	}
	if innerSchema != sch {
		sch.registerImportedModule(innerSchema)
	}
	return innerSchema.GetElement(ref.Name())
}

func (sch *Schema) findReferencedType(ref reference) Type {
	innerSchema := sch.findReferencedSchemaByPrefix(ref.NsPrefix())
	if innerSchema == nil {
		xmlnsUri := sch.Xmlns.UriByPrefix(ref.NsPrefix())
		if xmlnsUri == "http://www.w3.org/2001/XMLSchema" { //nolint:revive
			return StaticType(ref.Name())
		}
		panic("Internal error: referenced type '" + string(ref) + "' cannot be found.")
	}
	if innerSchema != sch {
		sch.registerImportedModule(innerSchema)
	}
	return innerSchema.GetType(ref.Name())
}

func (sch *Schema) findReferencedSchemaByPrefix(xmlnsPrefix string) *Schema {
	return sch.findReferencedSchemaByXmlns(sch.xmlnsByPrefix(xmlnsPrefix))
}

func (sch *Schema) xmlnsByPrefix(xmlnsPrefix string) string {
	uri := sch.xmlnsByPrefixInternal(xmlnsPrefix)
	if uri == "" {
		panic("Internal error: Unknown xmlns prefix: " + xmlnsPrefix)
	}
	return uri
}

func (sch *Schema) xmlnsByPrefixInternal(xmlnsPrefix string) string {
	switch xmlnsPrefix {
	case "":
		return sch.TargetNamespace
	case "xml":
		return "http://www.w3.org/XML/1998/namespace" //nolint:revive
	default:
		uri := sch.Xmlns.UriByPrefix(xmlnsPrefix)
		if uri == "" {
			for _, imported := range sch.importedModules {
				uri = imported.xmlnsByPrefixInternal(xmlnsPrefix)
				if uri != "" {
					return uri
				}
			}
		}
		return uri
	}
}

func (sch *Schema) findReferencedSchemaByXmlns(xmlns string) *Schema {
	if sch.TargetNamespace == xmlns {
		return sch
	}
	for _, imp := range sch.Imports {
		if imp.Namespace == xmlns {
			return imp.ImportedSchema
		}
	}
	for _, imp := range sch.importedModules {
		s := imp.findReferencedSchemaByXmlns(xmlns)
		if s != nil {
			return s
		}
	}
	return nil
}

func (sch *Schema) Empty() bool {
	return len(sch.Elements) == 0 && len(sch.ComplexTypes) == 0 && len(sch.ExportableSimpleTypes()) == 0
}

func (sch *Schema) encodingXmlImportNeeded() bool {
	return len(sch.Elements) != 0 || len(sch.ComplexTypes) != 0
}

func deduplicateElementsLossfree(elements []Element) []Element {
	seen := make(map[string]int, len(elements))
	for j, element := range elements {
		dupeCount, dupe := seen[element.GoName()]
		if !dupe {
			seen[element.GoName()] = 1
			continue
		}
		elements[j].nameOverride = fmt.Sprintf("%s-%d", element.GoName(), dupeCount)
		seen[element.GoName()]++
	}
	return elements
}

func (sch *Schema) ExportableElements() []Element {
	if sch.TargetNamespace == "http://www.w3.org/2000/09/xmldsig#" {
		return nil
	}
	res := append(sch.Elements, sch.inlinedElements...)
	for _, imp := range sch.Imports {
		if imp.ImportedSchema != nil {
			res = append(res, imp.ImportedSchema.ExportableElements()...)
		}
	}
	return deduplicateElementsLossfree(res)
}

func (sch *Schema) ExportableComplexTypes() []ComplexType {
	if sch.TargetNamespace == "http://www.w3.org/2000/09/xmldsig#" {
		return nil
	}
	elCache := map[string]bool{}
	for _, el := range sch.ExportableElements() {
		elCache[el.GoName()] = true
	}

	var res []ComplexType
	for _, typ := range sch.ComplexTypes {
		if !elCache[typ.GoName()] {
			res = append(res, typ)
		}
	}
	for _, imp := range sch.Imports {
		if imp.ImportedSchema != nil {
			res = append(res, imp.ImportedSchema.ExportableComplexTypes()...)
		}
	}
	return res
}

func (sch *Schema) ExportableSimpleTypes() []SimpleType {
	if sch.TargetNamespace == "http://www.w3.org/2000/09/xmldsig#" {
		return nil
	}
	elCache := map[string]bool{}
	for _, el := range sch.ExportableElements() {
		elCache[el.GoName()] = true
	}

	var res []SimpleType
	for _, typ := range sch.SimpleTypes {
		if !typ.IsEnum() {
			continue
		}
		if !elCache[typ.GoName()] {
			res = append(res, typ)
		}
	}
	for _, imp := range sch.Imports {
		if imp.ImportedSchema != nil {
			res = append(res, imp.ImportedSchema.ExportableSimpleTypes()...)
		}
	}
	return res
}

func (sch *Schema) GetAttribute(name string) *Attribute {
	for idx, attr := range sch.Attributes {
		if attr.Name == name {
			return &sch.Attributes[idx]
		}
	}
	return nil
}

func (sch *Schema) GetElement(name string) *Element {
	for idx, elm := range sch.Elements {
		if elm.Name == name {
			return &sch.Elements[idx]
		}
	}
	return nil
}

func (sch *Schema) GetType(name string) Type {
	for idx, typ := range sch.ComplexTypes {
		if typ.Name == name {
			return &sch.ComplexTypes[idx]
		}
	}
	for idx, typ := range sch.SimpleTypes {
		if typ.Name == name {
			return &sch.SimpleTypes[idx]
		}
	}
	for idx, typ := range sch.AttributeGroups {
		if typ.Name == name {
			return &sch.AttributeGroups[idx]
		}
	}
	if IsStaticType(name) {
		return StaticType(name)
	}
	return nil
}

func (sch *Schema) ContainsDocumentation() bool {
	return sch.Documentation() != ""
}

func (sch *Schema) Documentation() string {
	if sch.Annotation == nil {
		return ""
	}
	if len(sch.Annotation.Documentations) == 0 {
		return ""
	}
	return sch.Annotation.Documentations[0].GetContent()
}

func (sch *Schema) GoPackageName() string {
	if sch.goPackageNameOverride != "" {
		return sch.goPackageNameOverride
	}
	xmlnsPrefix := sch.Xmlns.PrefixByUri(sch.TargetNamespace)
	if xmlnsPrefix == "" {
		xmlnsPrefix = strings.TrimSuffix(filepath.Base(sch.filePath), ".xsd")
	}
	return strings.ReplaceAll(strings.ReplaceAll(xmlnsPrefix, "-", "_"), ".", "_")
}

func (sch *Schema) GetPackageFileName() string {
	name := sch.Elements[0].Name
	if name == "" {
		name = "models"
	}
	return name
}

func (sch *Schema) GoImportsNeeded() []string {
	imports := []string{}
	if sch.encodingXmlImportNeeded() {
		imports = append(imports, "encoding/xml")
	}

	imports = append(imports, sch.goImportsNeededInternal(map[string]bool{sch.GoPackageName(): true})...)

	sort.Strings(imports)
	return deduplicateStrings(imports)
}

func (sch *Schema) isConsolidated() bool {
	// If the schema itself has a reference to the workspace, we could check ws.RootSchema.
	// But it doesn't. However, Workspace.loadXsd sets ModulesPath.
	// Another way is to check if we are currently exporting all elements recursively.
	// Since the requirement is to consolidate when processing the RootSchema,
	// we can check if the current schema is being treated as the root of generation.
	// Actually, the simplest way is to see if we've gathered all types into this schema.
	// But let's look at how GenerateTypes is called.
	return true // For now, we assume consolidation is active if we are using the new logic
}

func (sch *Schema) goImportsNeededInternal(seenPkgs map[string]bool) []string {
	imports := []string{}

	for _, imp := range sch.Imports {
		if imp.ImportedSchema != nil {
			if imp.Namespace == "http://www.w3.org/2000/09/xmldsig#" {
				continue
			}
			imports = append(imports, imp.ImportedSchema.goImportsNeededInternal(seenPkgs)...)
		}
	}

	for _, importedMod := range sch.importedModules {
		pkgName := importedMod.GoPackageName()

		if pkgName != "signature" && pkgName != "iso_common" {
			continue
		}

		if !seenPkgs[pkgName] {
			if pkgName == "signature" {
				imports = append(imports, "gitlab.spectrofinance.lt/bankera/products/connector-as-a-service/be/caas-eks-connector/iso-struct/signature")
			} else {
				imports = append(imports, fmt.Sprintf("%s/%s", sch.ModulesPath, pkgName))
			}
			seenPkgs[pkgName] = true
		}
	}

	return imports
}

func deduplicateStrings(s []string) []string {
	if len(s) <= 1 {
		return s
	}
	result := []string{s[0]}
	for i := 1; i < len(s); i++ {
		if s[i] != s[i-1] {
			result = append(result, s[i])
		}
	}
	return result
}

func (sch *Schema) registerImportedModule(module *Schema) {
	sch.importedModules[module.GoPackageName()] = module
}

// Some elements are not defined at the top-level, rather these are inlined in the complexType definitions.
func (sch *Schema) registerInlinedElement(el *Element, parentElement *Element) {
	if sch.isElementInlined(el) {
		if el.Name == "" {
			panic("Not implemented: found inlined xsd:element without @name attribute")
		}
		el.prefixNameWithParent(parentElement)
		sch.inlinedElements = append(sch.inlinedElements, *el)
	}
}

func (sch *Schema) isElementInlined(el *Element) bool {
	found := false
	for idx := range sch.Elements {
		e := &sch.Elements[idx]
		if e == el {
			found = true
			break
		}
	}
	return !found
}

type Import struct {
	XMLName        xml.Name `xml:"http://www.w3.org/2001/XMLSchema import"`
	Namespace      string   `xml:"namespace,attr"`
	SchemaLocation string   `xml:"schemaLocation,attr"`
	ImportedSchema *Schema  `xml:"-"`
}

func (i *Import) load(ws *Workspace, baseDir string) (err error) {
	if i.SchemaLocation != "" {
		i.ImportedSchema, err = ws.loadXsd(filepath.Join(baseDir, i.SchemaLocation), false)
	}
	return
}

type Include struct {
	XMLName        xml.Name `xml:"http://www.w3.org/2001/XMLSchema include"`
	Namespace      string   `xml:"namespace,attr"`
	SchemaLocation string   `xml:"schemaLocation,attr"`
	IncludedSchema *Schema  `xml:"-"`
}

func (i *Include) load(ws *Workspace, baseDir string) (err error) {
	if i.SchemaLocation != "" {
		i.IncludedSchema, err = ws.loadXsd(filepath.Join(baseDir, i.SchemaLocation), true)
	}
	return
}
