#!/bin/bash
cd /home/engine/project
timeout 5 ./bin/nodeedit -parse examples/node_system/demo_example.go -json -pretty 2>&1
