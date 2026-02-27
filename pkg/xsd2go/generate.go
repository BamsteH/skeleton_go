package xsd2go

import (
	"fmt"

	"gitlab.spectrofinance.lt/bankera/products/connector-as-a-service/be/caas-eks-connector/xsd-to-go/pkg/template"
	"gitlab.spectrofinance.lt/bankera/products/connector-as-a-service/be/caas-eks-connector/xsd-to-go/pkg/xsd"
)

func Convert(xsdPath, goModule, outputDir string, xmlnsOverrides []string) error {
	fmt.Printf("Processing '%s'\n", xsdPath)
	fmt.Printf("Output dir: '%s'\n", outputDir)
	fmt.Printf("Go module: '%s'\n", goModule)
	ws, err := xsd.NewWorkspace(fmt.Sprintf("%s/%s", goModule, outputDir), xsdPath, xmlnsOverrides)
	if err != nil {
		return err
	}
	fmt.Println(ws)

	if ws.RootSchema != nil {
		if err := template.GenerateTypes(ws.RootSchema, outputDir); err != nil {
			return err
		}
	}

	return nil
}
