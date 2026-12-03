import sys


def getArea(p1, p2):
    return (abs(p1[0] - p2[0]) + 1) * (abs(p1[1] - p2[1]) + 1)


def point_in_polygon(point, polygon_vertices):
    """Ray casting algorithm for point in polygon"""
    x, y = point
    n = len(polygon_vertices)
    inside = False

    p1x, p1y = polygon_vertices[0]
    for i in range(1, n + 1):
        p2x, p2y = polygon_vertices[i % n]
        if y > min(p1y, p2y):
            if y <= max(p1y, p2y):
                if x <= max(p1x, p2x):
                    if p1y != p2y:
                        xinters = (y - p1y) * (p2x - p1x) / (p2y - p1y) + p1x
                    if p1x == p2x or x <= xinters:
                        inside = not inside
        p1x, p1y = p2x, p2y

    return inside


def main(filename):
    try:
        cordinates = []
        with open(filename) as f:
            for line in f:
                x, y = [int(i) for i in line.strip().split(",")]
                cordinates.append((x, y))

        max_area = float("-inf")
        for i in range(len(cordinates)):
            for j in range(i + 1, len(cordinates)):
                area = getArea(cordinates[i], cordinates[j])
                max_area = max(area, max_area)

        print(max_area)

    except FileNotFoundError:
        print(f"File {filename} not found")


def point_in_polygon_optimized(x, y, poly):
    """Optimized ray casting - uses doubled coordinates to handle midpoints"""
    n = len(poly)
    intersections = 0

    j = n - 1
    for i in range(n):
        ux, uy = poly[i]
        vx, vy = poly[j]

        # Only count vertical edges
        if ux == vx:
            uy2 = uy * 2
            vy2 = vy * 2
            ex = ux * 2
            x2 = x * 2
            y2 = y * 2

            min_y = min(uy2, vy2)
            max_y = max(uy2, vy2)

            if min_y <= y2 < max_y and ex > x2:
                intersections += 1

        j = i

    return (intersections & 1) == 1


def is_valid_rectangle_geometric(x1, x2, y1, y2, poly, poly_edges, pip_cache):
    """Check if rectangle is valid using geometric approach"""
    # Check center point
    mx = x1 + x2
    my = y1 + y2

    if (mx, my) in pip_cache:
        if not pip_cache[(mx, my)]:
            return False
    else:
        in_poly = point_in_polygon_optimized(mx, my, poly)
        pip_cache[(mx, my)] = in_poly
        if not in_poly:
            return False

    # Check if any polygon edges intersect the rectangle interior
    for (ux, uy), (vx, vy) in poly_edges:
        if ux == vx:  # Vertical edge
            ex = ux
            if ex <= x1 or ex >= x2:
                continue

            ey_min, ey_max = (uy, vy) if uy < vy else (vy, uy)
            overlap_y_min = max(y1, ey_min)
            overlap_y_max = min(y2, ey_max)

            if overlap_y_min < overlap_y_max:
                return False
        else:  # Horizontal edge
            ey = uy
            if ey <= y1 or ey >= y2:
                continue

            ex_min, ex_max = (ux, vx) if ux < vx else (vx, ux)
            overlap_x_min = max(x1, ex_min)
            overlap_x_max = min(x2, ex_max)

            if overlap_x_min < overlap_x_max:
                return False

    return True


def main2(filename):
    red_cordinates = []
    with open(filename) as f:
        for line in f:
            x, y = [int(i) for i in line.strip().split(",")]
            red_cordinates.append((x, y))

    # Build green edges
    green_cordinates = []
    for i in range(len(red_cordinates)):
        x1, y1 = red_cordinates[i]
        x2, y2 = red_cordinates[(i + 1) % len(red_cordinates)]

        if x1 == x2:
            y_start, y_end = sorted([y1, y2])
            for m in range(y_start + 1, y_end):
                green_cordinates.append((x1, m))
        elif y1 == y2:
            x_start, x_end = sorted([x1, x2])
            for n in range(x_start + 1, x_end):
                green_cordinates.append((n, y1))

    boundary_set = set(red_cordinates + green_cordinates)
    pip_cache = {}

    def is_valid(point):
        if point in boundary_set:
            return True
        if point in pip_cache:
            return pip_cache[point]
        result = point_in_polygon(point, red_cordinates)
        pip_cache[point] = result
        return result

    max_area = 0
    n = len(red_cordinates)

    print(f"Checking {n*(n-1)//2} rectangle pairs...")

    # Check smaller rectangles first to build up the cache
    pairs = []
    for i in range(n):
        for j in range(i + 1, n):
            area = getArea(red_cordinates[i], red_cordinates[j])
            pairs.append((area, i, j))

    pairs.sort()  # Sort ascending (smallest first)

    checked = 0
    for idx, (area, i, j) in enumerate(pairs):
        if idx % 5000 == 0:
            print(
                f"Progress: {idx}/{len(pairs)}, max_area={max_area}, cache_size={len(pip_cache)}"
            )

        # Skip if rectangle is too big AND we already have a good answer
        if area > 100000 and max_area > 0 and area > max_area * 2:
            continue

        x1, y1 = red_cordinates[i]
        x2, y2 = red_cordinates[j]

        x_min, x_max = sorted((x1, x2))
        y_min, y_max = sorted((y1, y2))

        valid_rect = True
        points_checked = 0

        for x in range(x_min, x_max + 1):
            for y in range(y_min, y_max + 1):
                points_checked += 1
                # Timeout protection
                if points_checked > 500000:
                    valid_rect = False
                    break

                if not is_valid((x, y)):
                    valid_rect = False
                    break
            if not valid_rect:
                break

        if valid_rect:
            if area > max_area:
                max_area = area
                checked += 1
                print(f"✓ New max! area={area} at pair {idx}/{len(pairs)}")

    print(f"Final answer: {max_area}")


if __name__ == "__main__":
    args = sys.argv

    if len(args) < 2:
        print("Error input file needed.")
        sys.exit(1)

    main2(args[1])
