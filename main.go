package main

import (
	"github.com/gocomply/xsd2go/pkg/xsd2go"
)

type File struct {
	xsdFile   string
	goModule  string
	outputDir string
}

var xsdFiles = []File{
	{
		xsdFile:   "xsd-to-go/xsd-structures/LB.FastEKS.CdtTrf_v2.xsd",
		goModule:  "gitlab.spectrofinance.lt/bankera/products/connector-as-a-service/be/caas-eks-connector",
		outputDir: "xsd-to-go/output/pacs008",
	}, {
		xsdFile:   "xsd-to-go/xsd-structures/LB.FastEKS.CrptMsg.xsd",
		goModule:  "gitlab.spectrofinance.lt/bankera/products/connector-as-a-service/be/caas-eks-connector",
		outputDir: "xsd-to-go/output/LBFastEKSCrptMsg",
	}, {
		xsdFile:   "xsd-to-go/xsd-structures/LB.FastEKS.PmtCxlReq_v2.xsd",
		goModule:  "gitlab.spectrofinance.lt/bankera/products/connector-as-a-service/be/caas-eks-connector",
		outputDir: "xsd-to-go/output/camt056",
	}, {
		xsdFile:   "xsd-to-go/xsd-structures/LB.FastEKS.PmtRtr_v2.xsd",
		goModule:  "gitlab.spectrofinance.lt/bankera/products/connector-as-a-service/be/caas-eks-connector",
		outputDir: "xsd-to-go/output/pacs004",
	}, {
		xsdFile:   "xsd-to-go/xsd-structures/LB.FastEKS.RsltnOfInvstgtn_v2.xsd",
		goModule:  "gitlab.spectrofinance.lt/bankera/products/connector-as-a-service/be/caas-eks-connector",
		outputDir: "xsd-to-go/output/camt029",
	}, {
		xsdFile:   "xsd-to-go/xsd-structures/pacs.002.001.10.xsd",
		goModule:  "gitlab.spectrofinance.lt/bankera/products/connector-as-a-service/be/caas-eks-connector",
		outputDir: "xsd-to-go/output/pacs002",
	}, {
		xsdFile:   "xsd-to-go/xsd-structures/pacs.028.001.03.xsd",
		goModule:  "gitlab.spectrofinance.lt/bankera/products/connector-as-a-service/be/caas-eks-connector",
		outputDir: "xsd-to-go/output/pacs028",
	}, {
		xsdFile:   "xsd-to-go/xsd-structures/camt.052.001.08.xsd",
		goModule:  "gitlab.spectrofinance.lt/bankera/products/connector-as-a-service/be/caas-eks-connector",
		outputDir: "xsd-to-go/output/camt052",
	}, {
		xsdFile:   "xsd-to-go/xsd-structures/camt.053.001.08.xsd",
		goModule:  "gitlab.spectrofinance.lt/bankera/products/connector-as-a-service/be/caas-eks-connector",
		outputDir: "xsd-to-go/output/camt053",
	}, {
		xsdFile:   "xsd-to-go/xsd-structures/camt.054.001.08.xsd",
		goModule:  "gitlab.spectrofinance.lt/bankera/products/connector-as-a-service/be/caas-eks-connector",
		outputDir: "xsd-to-go/output/camt054",
	}, {
		xsdFile:   "xsd-to-go/xsd-structures/camt.060.001.05.xsd",
		goModule:  "gitlab.spectrofinance.lt/bankera/products/connector-as-a-service/be/caas-eks-connector",
		outputDir: "xsd-to-go/output/camt060",
	},
}

func main() {
	for _, file := range xsdFiles {
		err := xsd2go.Convert(file.xsdFile, file.goModule, file.outputDir, []string{})
		if err != nil {
		}
	}
}
