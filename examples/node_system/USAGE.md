# SDFX Node System - Usage Guide

## Overview

The SDFX Node System provides a way to parse Go SDFX examples, extract their component structure as a node graph, and generate Go code from modified graphs.

## Command Line Tool (`nodeedit`)

### Installation

Build the tool:
```bash
cd examples/node_system
go build -o ../../bin/nodeedit cmd/nodeedit/main.go
```

### Basic Usage

#### Parse an Example

Parse a Go example file and display its node graph:

```bash
cd /home/engine/project
./bin/nodeedit -parse examples/gears/main.go
```

Output:
```
Parsing: examples/gears/main.go
Source file: /home/engine/project/examples/gears/main.go
Nodes found: 7
Root node: render_0

=== Nodes ===

param_h [parameter]
  Name: h
  Inputs: []
  Outputs: []
  Params:
    value (float64): 0.15

param_numberTeeth [parameter]
  Name: numberTeeth
  Inputs: []
  Outputs: []
  Params:
    value (int): 20

gear [component]
  Name: gear
  Inputs: []
  Outputs: []
  Params:
    NumberTeeth (int): 20
    Module (float64): <nil>
    PressureAngle (float64): <nil>
    RingWidth (float64): 0.05
    Facets (int): 7
...
```

#### Export Graph as JSON

Export the parsed graph to JSON format:

```bash
./bin/nodeedit -parse examples/gears/main.go -json -pretty -o gears_graph.json
```

This creates a JSON file with the complete graph structure.

#### Generate Code from Graph

Parse an example and generate Go code:

```bash
./bin/nodeedit -parse examples/gears/main.go -generate -o generated_gear.go
```

The generated file will contain equivalent Go code based on the parsed graph.

#### Use Demo Example

A demo example is provided at `examples/node_system/demo_example.go`:

```bash
./bin/nodeedit -parse examples/node_system/demo_example.go -json -pretty
```

## Node Types

The system recognizes the following node types:

### 1. Component Nodes (`component`)
Functions that create SDF3 objects.

Example:
```
gear [component]
  Name: gear
  Params:
    NumberTeeth (int): 20
    Module (float64): 0.03125
    PressureAngle (float64): 20.0
    RingWidth (float64): 0.05
    Facets (int): 7
```

### 2. Parameter Nodes (`parameter`)
Global variables and constants used in the example.

Example:
```
param_module [parameter]
  Name: module
  Params:
    value (float64): 0.03125
```

### 3. Render Nodes (`render`)
Output operations like `render.ToSTL()`, `render.To3MF()`.

Example:
```
render_0 [render]
  Name: ToSTL
  Inputs: [gear]
  Params:
    filename (string): "gear.stl"
    resolution (int): 200
```

### 4. Transform Nodes (`transform`)
Transformations like `sdf.Translate3D()`, `sdf.Rotate3d()`.

### 5. Boolean Nodes (`boolean`)
Boolean operations like `sdf.Union3D()`, `sdf.Difference3D()`.

## Graph Structure

The node graph represents the relationships between components in an example:

- **Inputs/Outputs**: Show how nodes are connected
- **Params**: Editable parameters for each node
- **Root Node**: The entry point (usually a render node)

## Supported Component Types

Currently, the parser recognizes and can generate code for:

- `InvoluteGear` - Involute gear from `obj.InvoluteGearParms`
- `GearRack` - Gear rack from `sdf.GearRackParms`

More component types will be added as needed.

## Development

### Project Structure

```
examples/node_system/
├── README.md           # This file
├── USAGE.md            # Usage guide
├── demo_example.go     # Demo example
├── graph/              # Graph data structures
│   └── graph.go
├── parser/             # Go AST parser
│   └── parser.go
├── generator/          # Code generator
│   └── generator.go
├── server/             # HTTP API server (WIP)
│   └── server.go
└── cmd/
    └── nodeedit/
        └── main.go     # CLI tool
```

### Extending the Parser

To add support for new component types:

1. Update `generator/generator.go`:
   ```go
   case "YourComponent":
       g.writeln("// Generate YourComponent code")
       // Add your generation logic
   ```

2. Update `parser/parser.go` if needed to extract parameters.

## API (Future)

The HTTP server (currently a work in progress) will provide:

- `POST /api/parse` - Parse a Go file and return a graph
- `GET /api/graph/{sessionID}` - Get a graph by session ID
- `PUT /api/graph/{sessionID}` - Update a graph
- `POST /api/generate` - Generate Go code from a graph
- `POST /api/validate` - Validate a graph structure

## Examples in the Wild

Try parsing different examples:

```bash
# Gear example
./bin/nodeedit -parse examples/gears/main.go -json -pretty

# Birdhouse example
./bin/nodeedit -parse examples/birdhouse/main.go -json -pretty

# Drone parts
./bin/nodeedit -parse examples/drone/main.go -json -pretty
```

## Troubleshooting

### Parser doesn't recognize my component

The parser looks for functions with specific patterns:
- Function returns `(sdf.SDF3, error)`
- Function uses parameter structs with "Parms" or "Params" in the name

### Generated code is incomplete

The code generator supports a limited set of component types. Add support in `generator/generator.go`.

### Missing parameters

Some parameters might be extracted as `<nil>` if they reference global variables. This will be improved in future versions.

## License

Same as the main SDFX project.
