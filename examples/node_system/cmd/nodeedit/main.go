// Command line tool for working with node graphs
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/deadsy/sdfx/examples/node_system/generator"
	"github.com/deadsy/sdfx/examples/node_system/graph"
	"github.com/deadsy/sdfx/examples/node_system/parser"
)

var (
	parseFlag  = flag.String("parse", "", "Parse a Go example file")
	genFlag    = flag.Bool("generate", false, "Generate code from graph")
	jsonFlag   = flag.Bool("json", false, "Output graph as JSON")
	prettyFlag = flag.Bool("pretty", false, "Pretty print output")
	outputFlag = flag.String("o", "", "Output file")
	serveFlag  = flag.Bool("serve", false, "Start HTTP server")
	portFlag   = flag.Int("port", 8080, "HTTP server port")
)

func main() {
	flag.Parse()

	if *serveFlag {
		serveHTTP()
		return
	}

	if *parseFlag != "" {
		if err := parseExample(*parseFlag); err != nil {
			log.Fatalf("Error: %v", err)
		}
		return
	}

	flag.Usage()
}

func parseExample(filePath string) error {
	// Parse the file
	fmt.Printf("Parsing: %s\n", filePath)

	g, err := parser.ParseExample(filePath)
	if err != nil {
		return fmt.Errorf("failed to parse: %w", err)
	}

	fmt.Printf("Source file: %s\n", g.SourceFile)
	fmt.Printf("Nodes found: %d\n", len(g.Nodes))
	fmt.Printf("Root node: %s\n\n", g.RootNode)

	// Print node summary
	fmt.Println("=== Nodes ===")
	for _, node := range g.Nodes {
		fmt.Printf("\n%s [%s]\n", node.ID, node.Type)
		fmt.Printf("  Name: %s\n", node.Name)
		fmt.Printf("  Inputs: %v\n", node.Inputs)
		fmt.Printf("  Outputs: %v\n", node.Outputs)
		if len(node.Params) > 0 {
			fmt.Printf("  Params:\n")
			for _, p := range node.Params {
				fmt.Printf("    %s (%s): %v\n", p.Name, p.Type, p.Value)
			}
		}
	}

	// Output JSON if requested
	if *jsonFlag {
		var jsonData []byte
		if *prettyFlag {
			jsonData, err = json.MarshalIndent(g, "", "  ")
		} else {
			jsonData, err = json.Marshal(g)
		}

		if err != nil {
			return fmt.Errorf("failed to marshal graph: %w", err)
		}

		if *outputFlag != "" {
			if err := os.WriteFile(*outputFlag, jsonData, 0644); err != nil {
				return fmt.Errorf("failed to write output: %w", err)
			}
			fmt.Printf("\n=== Graph written to %s ===\n", *outputFlag)
		} else {
			fmt.Printf("\n=== Graph JSON ===\n%s\n", string(jsonData))
		}
	}

	// Generate code if requested
	if *genFlag {
		fmt.Println("\n=== Generated Code ===")
		code, err := generateFromGraph(g)
		if err != nil {
			return fmt.Errorf("failed to generate code: %w", err)
		}

		if *outputFlag != "" {
			outputFile := *outputFlag
			if filepath.Ext(outputFile) == ".json" {
				outputFile = outputFile[:len(outputFile)-5] + ".go"
			}
			if err := os.WriteFile(outputFile, []byte(code), 0644); err != nil {
				return fmt.Errorf("failed to write generated code: %w", err)
			}
			fmt.Printf("Code written to: %s\n", outputFile)
		} else {
			fmt.Println(code)
		}
	}

	return nil
}

func generateFromGraph(g *graph.Graph) (string, error) {
	gen := generator.NewGenerator(g)
	return gen.Generate()
}

func serveHTTP() {
	fmt.Printf("Starting HTTP server on port %d...\n", *portFlag)
	fmt.Println("Note: HTTP server not fully implemented yet")
	fmt.Println("Use this tool with -parse to analyze example files")
}

func init() {
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "SDFX Node System - Visual Node Editor\n\n")
		fmt.Fprintf(flag.CommandLine.Output(), "Usage:\n")
		fmt.Fprintf(flag.CommandLine.Output(), "  nodeedit [options]\n\n")
		fmt.Fprintf(flag.CommandLine.Output(), "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(flag.CommandLine.Output(), "\nExamples:\n")
		fmt.Fprintf(flag.CommandLine.Output(), "  Parse an example:\n")
		fmt.Fprintf(flag.CommandLine.Output(), "    nodeedit -parse ../gears/main.go -json -pretty\n\n")
		fmt.Fprintf(flag.CommandLine.Output(), "  Parse and generate code:\n")
		fmt.Fprintf(flag.CommandLine.Output(), "    nodeedit -parse ../gears/main.go -generate -o output.go\n\n")
	}
}
