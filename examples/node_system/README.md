# SDFX Node System - Visual Node Editor

A visual node-based editing system for SDFX Go examples. This system allows you to:

- **Parse** Go SDFX example files and extract component relationships
- **Visualize** functions as nodes with editable parameters
- **Generate** Go code from modified node graphs
- **Understand** complex example structures through visual graphs

## 🚀 Quick Start

### 1. Build the CLI Tool

```bash
cd examples/node_system
go build -o ../../bin/nodeedit cmd/nodeedit/main.go
```

### 2. Parse an Example

```bash
cd /home/engine/project
./bin/nodeedit -parse examples/gears/main.go
```

You'll see the extracted node graph with all components, parameters, and relationships.

### 3. Export as JSON

```bash
./bin/nodeedit -parse examples/gears/main.go -json -pretty -o gears_graph.json
```

### 4. Visualize in Browser

Open `examples/node_system/web/graph_viewer.html` in your browser, paste the JSON, and see the graph visualization!

## 📁 Project Structure

```
examples/node_system/
├── README.md              # This file
├── USAGE.md               # Detailed usage guide
├── demo_example.go        # Demo example for testing
├── graph/                 # Core graph data structures
│   └── graph.go          # Node and Graph types, connections
├── parser/                # Go AST parser
│   └── parser.go         # Parses Go files and extracts graphs
├── generator/             # Code generator
│   └── generator.go      # Generates Go code from graphs
├── server/                # HTTP API server (WIP)
│   └── server.go         # REST API for graph operations
├── web/                   # Web UI
│   └── graph_viewer.html # Interactive graph visualization
└── cmd/
    └── nodeedit/
        └── main.go       # CLI tool entry point
```

## 🔧 Command Line Options

```
$ ./bin/nodeedit -h

Options:
  -parse string      Parse a Go example file
  -generate         Generate code from graph
  -json             Output graph as JSON
  -pretty           Pretty print output
  -o string         Output file
  -serve            Start HTTP server
  -port int         HTTP server port (default 8080)
```

## 📊 Node Types

The system recognizes several node types:

| Type | Color | Description |
|------|-------|-------------|
| **Component** | Teal | Functions that create SDF3 objects |
| **Parameter** | Orange | Global variables and constants |
| **Render** | Blue | Output operations (ToSTL, To3MF, etc.) |
| **Transform** | Purple | Translations, rotations, scaling |
| **Boolean** | Green | Union, difference, intersection |

## 💡 Examples

### Parse Gears Example

```bash
./bin/nodeedit -parse examples/gears/main.go
```

Output shows:
- Parameter nodes (module, numberTeeth, pa, h)
- Component nodes (gear, rack)
- Render node (ToSTL)
- Connections between nodes

### Generate Modified Code

```bash
# Parse and generate
./bin/nodeedit -parse examples/node_system/demo_example.go -generate -o my_gear.go
```

### Visualize Graph

```bash
# Export JSON
./bin/nodeedit -parse examples/gears/main.go -json -o graph.json

# Open in browser
# Copy graph.json content to graph_viewer.html
```

## 🧩 How It Works

### Parsing Phase

1. Uses Go's `go/parser` to parse AST
2. Identifies functions returning `sdf.SDF3`
3. Extracts parameter structs
4. Finds render operations
5. Builds dependency graph

### Generation Phase

1. Traverses graph in topological order
2. Generates component functions
3. Creates parameter variables
4. Generates render calls
5. Produces valid Go code

## 🎯 Current Capabilities

### ✅ Supported

- Parsing simple SDFX examples
- Extracting component functions
- Identifying parameters
- Building node graphs
- Exporting to JSON
- Basic code generation
- Interactive web visualization

### 🚧 In Progress

- HTTP API server
- Live parameter editing
- Real-time 3D preview
- More component types
- Transform node extraction
- Boolean operation extraction

### 📋 Planned

- Save/load graph projects
- Parameter constraints and validation
- Template library
- Undo/redo support
- Graph export to images
- Collaborative editing

## 🛠️ Extending the System

### Adding New Component Types

Edit `generator/generator.go`:

```go
case "MyComponent":
    k := obj.MyComponentParms{
        Param1: %v,  // Use node.GetParam("Param1")
        Param2: %v,  // Use node.GetParam("Param2")
    }
    s, err := obj.MyComponent(&k)
    if err != nil {
        return nil, err
    }
    return s, nil
```

### Custom Node Types

Define new types in `graph/graph.go`:

```go
const (
    NodeTypeCustom graph.NodeType = "custom"
)
```

## 📚 See Also

- **[USAGE.md](USAGE.md)** - Detailed usage guide
- **[demo_example.go](demo_example.go)** - Demo example
- **[web/graph_viewer.html](web/graph_viewer.html)** - Interactive viewer

## 🤝 Contributing

Contributions welcome! Areas to help:

1. Add more component types to generator
2. Improve parameter extraction
3. Enhance web UI
4. Add test cases
5. Improve error messages

## 📄 License

Same as the main SDFX project.

## 🙏 Acknowledgments

Built for the SDFX (Signed Distance Functions) CAD library.

---

**Ready to visualize your SDFX code?** Start with:

```bash
./bin/nodeedit -parse examples/gears/main.go -json -pretty
```
