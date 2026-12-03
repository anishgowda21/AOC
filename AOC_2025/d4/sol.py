#!/opt/homebrew/Caskroom/miniconda/base/bin/python

import sys


def solve(input_arr):
    rows, cols = len(input_arr), len(input_arr[0])
    directions = [
        (-1, -1),
        (-1, 0),
        (-1, 1),
        (0, -1),
        (0, 1),
        (1, -1),
        (1, 0),
        (1, 1),
    ]

    res = [r[:] for r in input_arr]
    total = 0

    for i in range(rows):
        for j in range(cols):
            if input_arr[i][j] == "@":
                mark = True
                max_neigbors = 3

                for di, dj in directions:
                    m, n = i + di, j + dj
                    if 0 <= m < rows and 0 <= n < cols:
                        if input_arr[m][n] == "@":
                            max_neigbors -= 1
                            if max_neigbors < 0:
                                mark = False
                                break

                if mark:
                    res[i][j] = "x"
                    total += 1
                else:
                    res[i][j] = "@"

    return res, total


def main(filename):
    try:
        bp = []
        with open(filename) as f:
            for line in f:
                line = line.strip()
                bp.append(list(line))

        _, total = solve(bp)

        print(total)

    except FileNotFoundError:
        print(f"File {filename} not found")


def main2(filename):
    try:
        bp = []
        total = 0
        with open(filename) as f:
            for line in f:
                line = line.strip()
                bp.append(list(line))

        result, count = solve(bp)
        total += count
        while count > 0:
            result, count = solve(result.copy())
            total += count

        print(total)

    except FileNotFoundError:
        print(f"File {filename} not found")


if __name__ == "__main__":
    args = sys.argv

    if len(args) < 2:
        print("Error input file needed.")
        sys.exit(1)

    main2(args[1])
