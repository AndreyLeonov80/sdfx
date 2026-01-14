//-----------------------------------------------------------------------------
/*
Demo Example for Node System

This example demonstrates the node system's ability to parse
Go SDFX code and extract component relationships.
*/
//-----------------------------------------------------------------------------

package main

import (
	"log"

	"github.com/deadsy/sdfx/obj"
	"github.com/deadsy/sdfx/render"
	"github.com/deadsy/sdfx/sdf"
)

//-----------------------------------------------------------------------------

// Global parameters
var gearTeeth = 24
var gearModule = 0.03125
var gearPressureAngle = 20.0

//-----------------------------------------------------------------------------

// Gear component function
func gear() (sdf.SDF3, error) {
	k := obj.InvoluteGearParms{
		NumberTeeth:   gearTeeth,
		Module:        gearModule,
		PressureAngle: gearPressureAngle,
		RingWidth:     0.05,
		Facets:        7,
	}
	gear2d, err := obj.InvoluteGear(&k)
	if err != nil {
		return nil, err
	}
	return sdf.Extrude3D(gear2d, 0.15), nil
}

//-----------------------------------------------------------------------------

func main() {
	gear, err := gear()
	if err != nil {
		log.Fatalf("error: %s", err)
	}

	render.ToSTL(gear, "demo_gear.stl", render.NewMarchingCubesOctree(200))
}

//-----------------------------------------------------------------------------
