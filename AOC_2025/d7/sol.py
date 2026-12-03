import sys


def find_pos(line_list, target):
    ret = set()
    for i in range(len(line_list)):
        if line_list[i] == target:
            ret.add(i)

    return ret


def main(filename):
    try:
        split = 0
        beam_points = []
        with open(filename) as f:
            for line in f:
                line = line.strip()

                if "S" in line:
                    beam_points.append(line.find("S"))

                if all(x == "." for x in line):
                    continue

                if "^" in line:
                    split_pos = find_pos(line, "^")
                    for point in set(beam_points):
                        if point in split_pos:
                            if point - 1 >= 0:
                                beam_points.append(point - 1)
                            if point + 1 < len(line):
                                beam_points.append(point + 1)

                            beam_points = [x for x in beam_points if x != point]
                            split += 1

        print(split)
    except FileNotFoundError:
        print(f"File {filename} not found")


def main2(filename):
    try:
        grid = []
        start_col = None

        with open(filename) as f:
            for row_idx, line in enumerate(f):
                line = line.strip()
                grid.append(line)
                if "S" in line:
                    start_col = line.index("S")
                    start_row = row_idx

        rows = len(grid)
        cols = len(grid[0]) if rows > 0 else 0

        # Track how many timelines reach each position
        # ways[row][col] = number of timelines at that position
        ways = {}
        ways[(start_row, start_col)] = 1  # Start with 1 timeline at S

        # Process row by row, top to bottom
        for y in range(start_row, rows - 1):
            for x in range(cols):
                pos = (y, x)
                count = ways.get(pos, 0)

                if count == 0:
                    continue  # No timelines reach this position

                # Check what's below this position
                below = grid[y + 1][x]

                if below == "^":
                    # Splitter! Each timeline splits into 2
                    # One goes left, one goes right
                    # Left branch
                    if x - 1 >= 0:
                        left_pos = (y + 1, x - 1)
                        ways[left_pos] = ways.get(left_pos, 0) + count

                    # Right branch
                    if x + 1 < cols:
                        right_pos = (y + 1, x + 1)
                        ways[right_pos] = ways.get(right_pos, 0) + count

                elif below == "." or below == "|":
                    # Empty space, timelines continue straight down
                    next_pos = (y + 1, x)
                    ways[next_pos] = ways.get(next_pos, 0) + count

        # Count total timelines that reached the bottom row
        result = 0
        for x in range(cols):
            result += ways.get((rows - 1, x), 0)

        print(f"Part 2: {result}")

    except FileNotFoundError:
        print(f"File {filename} not found")


if __name__ == "__main__":
    args = sys.argv

    if len(args) < 2:
        print("Error input file needed.")
        sys.exit(1)

    main2(args[1])
