#!/usr/bin/env python3

"""
./combinations_recursive.py 2 a b c d
For n ≥ r ≥ 0.
take the first item from the list
recurse with the rest of the list, and reduce the count by one
"""

import sys


def choose(n, r):
    if 0 == r or 0 == len(n):
        return [[]]
    if len(n) < r:
        return []
    #    print(f"recursing: {n[0]}, {n[1:]}, {r-1}")
    if 1 == r:
        return [[x] for x in n]
    return [[n[0]] + x for x in choose(n[1:], r - 1)] + choose(n[1:], r)


if "__main__" == __name__:
    if len(sys.argv) < 3:
        print("need 2 or more args: # of items and set of values")
        sys.exit(1)
    r = int(sys.argv[1])
    n = sys.argv[2:]
    print(f"r: {r}")
    print(f"set: {n}")
    print(f"set size: {len(n)}")
    for combination in choose(n, r):
        print(" ".join(combination))
