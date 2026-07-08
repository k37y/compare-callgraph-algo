### Compare Callgraph Algorithms

#### VTA (Variable Type Analysis) vs RTA (Rapid Type Analysis) vs CHA (Class Hierarchy Analysis)
```
callgraph -algo cha -format digraph main.go 2>/dev/null | grep 'command-line-arguments.run'
callgraph -algo rta -format digraph main.go 2>/dev/null | grep 'command-line-arguments.run'
callgraph -algo vta -format digraph main.go 2>/dev/null | grep 'command-line-arguments.run'
```
