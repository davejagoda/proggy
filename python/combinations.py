#!/usr/bin/env python3
"""
// need at least 2 arguments:
// how many to choose
// list of values

/*
This:
   time go run combinations.go 2 $(echo {a..z}) $(echo {A..J})
takes a little over 2 minutes to run
While this:
   time go run combinations.go 2 $(echo {a..z}) $(echo {A..K})
takes a little over 4 minutes to run
*/

// ./combinations.py 2 a b c d
"""

import itertools
import sys

if len(sys.argv) < 3:
    print("need 2 or more args: # of items and set of values")
    sys.exit(1)
r = int(sys.argv[1])
n = sys.argv[2:]
print(f"r: {r}")
print(f"set: {n}")
print(f"set size: {len(n)}")
for combination in itertools.combinations(n, r):
    print(" ".join(combination))
