import sys


def merge_ids(id_sets):
    sorted_id_sets = sorted(id_sets, key=lambda x: x[0])
    merged_id_set = [sorted_id_sets[0]]

    for start, end in sorted_id_sets[1:]:
        last_start, last_end = merged_id_set[-1]

        if start <= last_end:
            merged_id_set[-1] = (last_start, max(last_end, end))
        else:
            merged_id_set.append((start, end))

    return merged_id_set


def solve(merged_id_set, product_ids):
    total = 0
    for id in product_ids:
        for id_set in merged_id_set:
            if id_set[0] <= id <= id_set[1]:
                total += 1
                break

    print(total)


def main(filename):
    id_sets = []
    collect_ranges = True
    product_ids = []
    try:
        with open(filename) as f:
            for line in f:
                line = line.strip()
                if line == "":
                    collect_ranges = False
                    continue

                if collect_ranges:
                    range_list = line.split("-")
                    start, end = int(range_list[0]), int(range_list[1])
                    id_sets.append((start, end))
                else:
                    item_id = int(line)
                    product_ids.append(item_id)

        merged_id_set = merge_ids(id_sets)
        solve(merged_id_set, product_ids)
    except FileNotFoundError:
        print(f"File {filename} not found")


def main2(filename):
    id_sets = []
    total = 0
    collect_ranges = True
    try:
        with open(filename) as f:
            for line in f:
                line = line.strip()
                if line == "":
                    collect_ranges = False
                    break

                if collect_ranges:
                    range_list = line.split("-")
                    start, end = int(range_list[0]), int(range_list[1])
                    id_sets.append((start, end))

        merged_id_set = merge_ids(id_sets)

        for start, end in merged_id_set:
            total += end - start + 1

        print(total)

    except FileNotFoundError:
        print(f"File {filename} not found")


if __name__ == "__main__":
    args = sys.argv

    if len(args) < 2:
        print("Error input file needed.")
        sys.exit(1)

    main2(args[1])
