from pathlib import Path
import random


def parse_input(path):
    lines = Path(path).read_text().splitlines()
    i = 0
    shapes = []
    while lines[i].endswith(":"):
        shapes.append(lines[i + 1 : i + 4])
        i += 4
        if i < len(lines) and lines[i] == "":
            i += 1
    regions = [ln for ln in lines[i:] if ln.strip()]
    return shapes, regions


def rotate(grid):
    return [
        "".join(grid[len(grid) - 1 - r][c] for r in range(len(grid)))
        for c in range(len(grid[0]))
    ]


def flip(grid):
    return [row[::-1] for row in grid]


def orientations(shape):
    seen, res = set(), []
    for flip_flag in (False, True):
        base = flip(shape) if flip_flag else shape
        cur = base
        for k in range(4):
            if k > 0:
                cur = rotate(cur)
            key = "\n".join(cur)
            if key not in seen:
                seen.add(key)
                cells = [
                    (r, c)
                    for r, row in enumerate(cur)
                    for c, ch in enumerate(row)
                    if ch == "#"
                ]
                res.append((cells, len(cur), len(cur[0])))
    return res


def packable(w, h, counts, shape_orients, shape_area, attempts=2):
    total = sum(c * a for c, a in zip(counts, shape_area))
    if total > w * h:
        return False
    pieces = []
    for idx, cnt in enumerate(counts):
        pieces.extend([idx] * cnt)
    pieces.sort(key=lambda i: -shape_area[i])  # largest first
    for seed in range(attempts):
        random.seed(seed)
        board = [[False] * w for _ in range(h)]
        ok = True
        for p in pieces:
            placed = False
            for cells, hh, ww in random.sample(shape_orients[p], len(shape_orients[p])):
                for y in range(h - hh + 1):
                    if placed:
                        break
                    for x in range(w - ww + 1):
                        if any(board[y + dr][x + dc] for dr, dc in cells):
                            continue
                        for dr, dc in cells:
                            board[y + dr][x + dc] = True
                        placed = True
                        break
                if placed:
                    break
            if not placed:
                ok = False
                break
        if ok:
            return True
    return False


def main():
    shapes, regions = parse_input("input.txt")
    shape_area = [sum(row.count("#") for row in s) for s in shapes]
    shape_orients = [orientations(s) for s in shapes]

    results = []
    for line in regions:
        dims, rest = line.split(":")
        w, h = map(int, dims.split("x"))
        counts = list(map(int, rest.split()))
        results.append(packable(w, h, counts, shape_orients, shape_area))
    print("Part 1:", sum(results))


if __name__ == "__main__":
    main()
