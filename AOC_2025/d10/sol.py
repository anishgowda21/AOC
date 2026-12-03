import numpy as np
from scipy.optimize import milp, LinearConstraint, Bounds
import sys


def get_lights(lights_ind: str):
    lights_ind = lights_ind.lstrip(
        "[",
    ).rstrip("]")
    lights = []
    for l in lights_ind:
        lights.append(0 if l == "." else 1)

    return lights


def get_joltage(joltage_ind: str):
    joltage_ind = joltage_ind.strip(
        "{",
    ).rstrip("}")

    joltage = [int(i) for i in joltage_ind.split(",")]

    return joltage


def get_clicks(clicks_ind: list[str], lights_len: int):
    clicks = []
    for c in clicks_ind:
        c = c.strip(
            "(",
        ).rstrip(")")
        c_list = c.split(",")
        ls = [0] * lights_len
        for ch in c_list:
            ls[int(ch)] ^= 1

        clicks.append(tuple(ls))

    return clicks


def xor(a, b):
    return [(x ^ y) for x, y in zip(a, b)]


def solve_brute_p1(lights, button_clicks):
    target = lights
    num_buttons = len(button_clicks)
    num_lights = len(target)

    min_presses = float("inf")

    for combination in range(2**num_buttons):
        result_state = [0] * num_lights
        presses = 0

        for button_idx in range(num_buttons):
            if (combination >> button_idx) & 1:
                result_state = xor(result_state, button_clicks[button_idx])
                presses += 1

        if result_state == target:
            min_presses = min(min_presses, presses)

    return min_presses if min_presses != float("inf") else -1


def solve_part2(joltage_targets, button_clicks):

    num_buttons = len(button_clicks)
    num_counters = len(joltage_targets)

    A = np.zeros((num_counters, num_buttons))

    for btn_idx in range(num_buttons):
        for counter_idx in range(num_counters):
            A[counter_idx, btn_idx] = button_clicks[btn_idx][counter_idx]

    c = np.ones(num_buttons)

    b = np.array(joltage_targets, dtype=float)

    constraints = LinearConstraint(A, lb=b, ub=b)

    bounds = Bounds(lb=0, ub=np.inf)

    integrality = np.ones(num_buttons, dtype=int)

    result = milp(c=c, constraints=constraints, bounds=bounds, integrality=integrality)

    if result.success:
        return int(round(sum(result.x)))
    else:
        return 0


def build_augmented_matrix(button_clicks, joltage_targets):
    num_counters = len(joltage_targets)
    num_buttons = len(button_clicks)

    matrix = [[0.0] * (num_buttons + 1) for _ in range(num_counters)]

    for counter_idx in range(num_counters):
        for button_idx in range(num_buttons):
            if button_clicks[button_idx][counter_idx]:
                matrix[counter_idx][button_idx] = 1.0

        matrix[counter_idx][-1] = float(joltage_targets[counter_idx])

    return matrix


def gaussian_elemination(matrix):
    rows = len(matrix)
    cols = len(matrix[0]) - 1

    current_row = 0

    for col in range(cols):
        pivot_row = None


def main(filename):
    try:
        total = 0
        with open(filename) as f:
            for line in f:
                line = line.strip()
                line_components = line.split()
                lights = get_lights(line_components[0])
                joltage = get_joltage(line_components[-1])
                button_clicks = get_clicks(line_components[1:-1], len(lights))

                in_lights = [0] * len(lights)

                clicks = solve_brute_p1(lights, button_clicks)
                total += clicks
        print(total)

    except FileNotFoundError:
        print(f"File {filename} not found")


def main2(filename):
    try:
        total = 0
        with open(filename) as f:
            for line in f:
                line = line.strip()
                line_components = line.split()
                lights = get_lights(line_components[0])
                joltage = get_joltage(line_components[-1])
                button_clicks = get_clicks(line_components[1:-1], len(lights))

                count = solve_part2(joltage, button_clicks)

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
