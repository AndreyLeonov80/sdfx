package parser

import (
    "fmt"
    "go/ast"
    "go/parser"
    "go/token"
    "path/filepath"
    "reflect"
    "strconv"
    "strings"

    "github.com/deadsy/sdfx/examples/node_system/graph"
)

// Parser parses Go files and extracts node graphs
type Parser struct {
    fset       *token.FileSet
    file       *ast.File
    filePath   string
    graph      *graph.Graph
    varDecls   map[string]*ast.ValueSpec // Global variable declarations
    funcDecls  map[string]*ast.FuncDecl   // Function declarations
    typeInfo   map[string]reflect.Type    // Type information
}

// NewParser creates a new parser
func NewParser(filePath string) (*Parser, error) {
    fset := token.NewFileSet()
    file, err := parser.ParseFile(fset, filePath, nil, parser.ParseComments)
    if err != nil {
        return nil, fmt.Errorf("failed to parse file: %w", err)
    }

    absPath, err := filepath.Abs(filePath)
    if err != nil {
        absPath = filePath
    }

    g := graph.NewGraph()
    g.SourceFile = absPath

    return &Parser{
        fset:      fset,
        file:      file,
        filePath:  absPath,
        graph:     g,
        varDecls:  make(map[string]*ast.ValueSpec),
        funcDecls: make(map[string]*ast.FuncDecl),
        typeInfo:  make(map[string]reflect.Type),
    }, nil
}

// ParseExample parses a Go example file and returns a node graph
func ParseExample(filePath string) (*graph.Graph, error) {
    p, err := NewParser(filePath)
    if err != nil {
        return nil, err
    }

    if err := p.parse(); err != nil {
        return nil, err
    }

    return p.graph, nil
}

// parse performs the complete parsing
func (p *Parser) parse() error {
    // First pass: collect declarations
    if err := p.collectDeclarations(); err != nil {
        return err
    }

    // Second pass: build nodes from functions
    if err := p.buildComponentNodes(); err != nil {
        return err
    }

    // Third pass: build render nodes
    if err := p.buildRenderNodes(); err != nil {
        return err
    }

    // Fourth pass: build parameter nodes
    if err := p.buildParameterNodes(); err != nil {
        return err
    }

    // Fifth pass: connect nodes
    if err := p.connectNodes(); err != nil {
        return err
    }

    return nil
}

// collectDeclarations collects all variable and function declarations
func (p *Parser) collectDeclarations() error {
    for _, decl := range p.file.Decls {
        switch d := decl.(type) {
        case *ast.GenDecl:
            for _, spec := range d.Specs {
                if vs, ok := spec.(*ast.ValueSpec); ok {
                    for _, name := range vs.Names {
                        p.varDecls[name.Name] = vs
                    }
                }
            }
        case *ast.FuncDecl:
            if d.Name != nil {
                p.funcDecls[d.Name.Name] = d
            }
        }
    }
    return nil
}

// buildComponentNodes builds component nodes from function declarations
func (p *Parser) buildComponentNodes() error {
    for funcName, funcDecl := range p.funcDecls {
        // Skip main function and non-component functions
        if funcName == "main" || !p.isComponentFunction(funcDecl) {
            continue
        }

        node := &graph.Node{
            ID:       funcName,
            Type:     graph.NodeTypeComponent,
            Name:     funcName,
            Params:   make(map[string]*graph.ParamInfo),
            Inputs:   []string{},
            Outputs:  []string{},
            SourcePos: p.fset.Position(funcDecl.Pos()).String(),
            Metadata: make(map[string]interface{}),
        }

        // Extract parameters from function body
        if err := p.extractFunctionParams(node, funcDecl); err != nil {
            return fmt.Errorf("failed to extract params from %s: %w", funcName, err)
        }

        p.graph.AddNode(node)
    }
    return nil
}

// isComponentFunction checks if a function is a component function (returns sdf.SDF3)
func (p *Parser) isComponentFunction(funcDecl *ast.FuncDecl) bool {
    if funcDecl.Type.Results == nil {
        return false
    }

    // Check if function returns (sdf.SDF3, error)
    if len(funcDecl.Type.Results.List) == 2 {
        // This pattern matches: func name() (sdf.SDF3, error)
        return true
    }

    return false
}

// extractFunctionParams extracts parameters from a function's body
func (p *Parser) extractFunctionParams(node *graph.Node, funcDecl *ast.FuncDecl) error {
    ast.Inspect(funcDecl.Body, func(n ast.Node) bool {
        switch expr := n.(type) {
        case *ast.CompositeLit:
            // Check if this is a parameter struct initialization
            if p.isParameterStruct(expr) {
                p.extractCompositeParams(node, expr)
            }
        }
        return true
    })
    return nil
}

// isParameterStruct checks if a composite literal is a parameter struct
func (p *Parser) isParameterStruct(expr *ast.CompositeLit) bool {
    // Check if Type contains "Parms" or "Params"
    typeStr := p.typeString(expr.Type)
    return strings.Contains(typeStr, "Parms") || strings.Contains(typeStr, "Params")
}

// extractCompositeParams extracts parameters from a composite literal
func (p *Parser) extractCompositeParams(node *graph.Node, expr *ast.CompositeLit) {
    for _, elt := range expr.Elts {
        switch e := elt.(type) {
        case *ast.KeyValueExpr:
            key := p.exprString(e.Key)
            value := p.extractValue(e.Value)

            // Determine type
            paramType := "float64"
            if _, ok := value.(int); ok {
                paramType = "int"
            } else if _, ok := value.(string); ok {
                paramType = "string"
            } else if _, ok := value.(bool); ok {
                paramType = "bool"
            }

            node.Params[key] = &graph.ParamInfo{
                Name:     key,
                Type:     paramType,
                Value:    value,
                Default:  value,
                Required: true,
            }
        }
    }
}

// extractValue extracts a Go value from an AST expression
func (p *Parser) extractValue(expr ast.Expr) interface{} {
    switch e := expr.(type) {
    case *ast.BasicLit:
        switch e.Kind {
        case token.INT:
            if val, err := strconv.Atoi(e.Value); err == nil {
                return val
            }
        case token.FLOAT:
            if val, err := strconv.ParseFloat(e.Value, 64); err == nil {
                return val
            }
        case token.CHAR, token.STRING:
            return strings.Trim(e.Value, `"`)
        }
    case *ast.Ident:
        // Look up variable declaration
        if vs, ok := p.varDecls[e.Name]; ok && len(vs.Values) > 0 {
            return p.extractValue(vs.Values[0])
        }
        // Return identifier name for parameter nodes
        return e.Name
    }
    return nil
}

// buildRenderNodes builds render nodes from render.ToSTL/render.To3MF calls
func (p *Parser) buildRenderNodes() error {
    mainFunc, ok := p.funcDecls["main"]
    if !ok {
        return fmt.Errorf("no main function found")
    }

    renderID := 0
    ast.Inspect(mainFunc.Body, func(n ast.Node) bool {
        callExpr, ok := n.(*ast.CallExpr)
        if !ok {
            return true
        }

        funName := p.getCallFunctionName(callExpr)
        if p.isRenderFunction(funName) {
            nodeID := fmt.Sprintf("render_%d", renderID)

            node := &graph.Node{
                ID:       nodeID,
                Type:     graph.NodeTypeRender,
                Name:     funName,
                Params:   make(map[string]*graph.ParamInfo),
                Inputs:   []string{},
                Outputs:  []string{},
                SourcePos: p.fset.Position(callExpr.Pos()).String(),
                Metadata: make(map[string]interface{}),
            }

            // Extract filename parameter
            if len(callExpr.Args) > 1 {
                if filename := p.extractValue(callExpr.Args[1]); filename != nil {
                    node.Params["filename"] = &graph.ParamInfo{
                        Name:     "filename",
                        Type:     "string",
                        Value:    filename,
                        Default:  filename,
                        Required: true,
                    }
                }
            }

            // Extract resolution parameter
            if len(callExpr.Args) > 2 {
                if resolution := p.extractValue(callExpr.Args[2]); resolution != nil {
                    node.Params["resolution"] = &graph.ParamInfo{
                        Name:     "resolution",
                        Type:     "int",
                        Value:    resolution,
                        Default:  resolution,
                        Required: true,
                    }
                }
            }

            // Extract input from first argument
            if len(callExpr.Args) > 0 {
                if inputID := p.extractInputID(callExpr.Args[0]); inputID != "" {
                    node.Inputs = append(node.Inputs, inputID)
                }
            }

            p.graph.AddNode(node)

            if p.graph.RootNode == "" {
                p.graph.RootNode = nodeID
            }

            renderID++
        }
        return true
    })

    return nil
}

// getCallFunctionName gets the function name from a call expression
func (p *Parser) getCallFunctionName(callExpr *ast.CallExpr) string {
    switch fun := callExpr.Fun.(type) {
    case *ast.SelectorExpr:
        // Get the last part (e.g., "ToSTL" from "render.ToSTL")
        return fun.Sel.Name
    case *ast.Ident:
        return fun.Name
    }
    return ""
}

// isRenderFunction checks if a function name is a render function
func (p *Parser) isRenderFunction(name string) bool {
    renderFunctions := []string{"ToSTL", "To3MF", "ToDXF", "ToPNG"}
    for _, rf := range renderFunctions {
        if name == rf {
            return true
        }
    }
    return false
}

// extractInputID extracts the input node ID from an expression
func (p *Parser) extractInputID(expr ast.Expr) string {
    switch e := expr.(type) {
    case *ast.CallExpr:
        funName := p.getCallFunctionName(e)
        // Check if this is a function we know about
        for _, knownFunc := range []string{"Union3D", "Difference3D", "Intersection3D", "Transform3D"} {
            if funName == knownFunc {
                return p.extractInputID(e.Args[0]) // Get first input
            }
        }
    case *ast.Ident:
        // Check if this is a known component function
        if _, ok := p.funcDecls[e.Name]; ok {
            return e.Name
        }
    }
    return ""
}

// buildParameterNodes builds parameter nodes from global variables
func (p *Parser) buildParameterNodes() error {
    for varName, varSpec := range p.varDecls {
        // Skip constants that look like internal config
        if strings.HasPrefix(varName, "_") {
            continue
        }

        // Extract value
        var value interface{}
        if len(varSpec.Values) > 0 {
            value = p.extractValue(varSpec.Values[0])
        }

        // Determine type
        paramType := "float64"
        if _, ok := value.(int); ok {
            paramType = "int"
        } else if _, ok := value.(string); ok {
            paramType = "string"
        } else if _, ok := value.(bool); ok {
            paramType = "bool"
        }

        node := &graph.Node{
            ID:       fmt.Sprintf("param_%s", varName),
            Type:     graph.NodeTypeParameter,
            Name:     varName,
            Params: map[string]*graph.ParamInfo{
                "value": {
                    Name:     "value",
                    Type:     paramType,
                    Value:    value,
                    Default:  value,
                    Required: true,
                },
            },
            Inputs:   []string{},
            Outputs:  []string{},
            SourcePos: p.fset.Position(varSpec.Pos()).String(),
            Metadata: make(map[string]interface{}),
        }

        p.graph.AddNode(node)
    }
    return nil
}

// connectNodes connects nodes based on function call relationships
func (p *Parser) connectNodes() error {
    mainFunc, ok := p.funcDecls["main"]
    if !ok {
        return fmt.Errorf("no main function found")
    }

    // Build connection map
    callGraph := make(map[string][]string)

    ast.Inspect(mainFunc.Body, func(n ast.Node) bool {
        callExpr, ok := n.(*ast.CallExpr)
        if !ok {
            return true
        }

        funName := p.getCallFunctionName(callExpr)
        if funName == "" {
            return true
        }

        // Collect function calls within arguments
        for _, arg := range callExpr.Args {
            if argCall, ok := arg.(*ast.CallExpr); ok {
                argFunName := p.getCallFunctionName(argCall)
                if argFunName != "" {
                    callGraph[argFunName] = append(callGraph[argFunName], funName)
                }
            }
        }

        return true
    })

    // Apply connections to graph
    for source, targets := range callGraph {
        sourceNode, err := p.graph.GetNode(source)
        if err != nil {
            continue
        }

        for _, target := range targets {
            for _, node := range p.graph.Nodes {
                if node.Name == target {
                    if !containsString(node.Inputs, sourceNode.ID) {
                        node.Inputs = append(node.Inputs, sourceNode.ID)
                    }
                    if !containsString(sourceNode.Outputs, node.ID) {
                        sourceNode.Outputs = append(sourceNode.Outputs, node.ID)
                    }
                }
            }
        }
    }

    return nil
}

// Helper functions
func (p *Parser) typeString(expr ast.Expr) string {
    switch e := expr.(type) {
    case *ast.Ident:
        return e.Name
    case *ast.SelectorExpr:
        return p.typeString(e.X) + "." + e.Sel.Name
    case *ast.StarExpr:
        return "*" + p.typeString(e.X)
    }
    return ""
}

func (p *Parser) exprString(expr ast.Expr) string {
    switch e := expr.(type) {
    case *ast.Ident:
        return e.Name
    }
    return ""
}

func containsString(slice []string, s string) bool {
    for _, v := range slice {
        if v == s {
            return true
        }
    }
    return false
}
