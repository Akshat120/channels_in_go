# Producer & Consumer

## What is P & C Problem ?
This is a simulation of a process that producess something, while the other process waits on the producer process to produce and consumes that thing.

This algorithm multiplexes P Producers over C Consumers.

## Logically there can be 3 possibilities - 
1. P > C
2. P = C
3. P < C

## Preassumption and Why ?
- 3rd Case is considered invalid because through out the simulation of P & C, if P < C then leftover consumer will be going to wait indefinitely which will leads to deadlock.
- Case 1 and 2 are valid.

