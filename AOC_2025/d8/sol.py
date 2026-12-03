import sys


def euclidian_distance(p1, p2, dimension=3):
    total = 0
    for i in range(dimension):
        total += (int(p1[i]) - int(p2[i])) ** 2

    return total


def main(filename, max_conn=10):
    try:
        cordinates = []
        with open(filename) as f:
            for line in f:
                cordinates.append(tuple(line.strip().split(",")))

        distances = []
        for i in range(len(cordinates)):
            for j in range(i + 1, len(cordinates)):
                dist = euclidian_distance(cordinates[i], cordinates[j])
                distances.append((dist, i, j))

        distances.sort()
        circuit_mapping = {i: i for i in range(len(cordinates))}
        conn_made = 0
        for _, i, j in distances:
            if conn_made >= max_conn:
                break

            print(f"Analying the junction connection from {i} -> {j}")
            cir1 = circuit_mapping[i]
            cir2 = circuit_mapping[j]

            if cir1 == cir2:
                print(f"Both are in same circuit {cir1} so doing nothing")
                print("-" * 50)
                conn_made += 1
                continue

            merge_id = min(cir1, cir2)
            print(f"Min circuit id of {cir1} and {cir2} is {merge_id}\n")
            for k, v in circuit_mapping.items():
                if v in (cir1, cir2):
                    print(f"Moving circuit {k} into {merge_id}")
                    circuit_mapping[k] = merge_id
            print("-" * 50)
            conn_made += 1

        circuits = {}

        for v in circuit_mapping.values():
            circuits[v] = circuits.get(v, 0) + 1

        sizes = sorted(circuits.values(), reverse=True)

        print(f"Top3 is: {sizes[:3]}")
        print(f"Answer is: {sizes[0] * sizes[1] * sizes[2]}")

    except FileNotFoundError:
        print(f"File {filename} not found")


def main2(filename, max_conn=10):
    try:
        cordinates = []
        with open(filename) as f:
            for line in f:
                cordinates.append(tuple(line.strip().split(",")))

        distances = []
        for i in range(len(cordinates)):
            for j in range(i + 1, len(cordinates)):
                dist = euclidian_distance(cordinates[i], cordinates[j])
                distances.append((dist, i, j))

        distances.sort()
        circuit_mapping = {i: i for i in range(len(cordinates))}
        for _, i, j in distances:
            # if conn_made >= max_conn:
            #     break

            print(f"Analying the junction connection from {i} -> {j}")
            cir1 = circuit_mapping[i]
            cir2 = circuit_mapping[j]

            if cir1 == cir2:
                print(f"Both are in same circuit {cir1} so doing nothing")
                print("-" * 50)

                continue

            merge_id = min(cir1, cir2)
            print(f"Min circuit id of {cir1} and {cir2} is {merge_id}\n")
            for k, v in circuit_mapping.items():
                if v in (cir1, cir2):
                    print(f"Moving circuit {k} into {merge_id}")
                    circuit_mapping[k] = merge_id
            print("-" * 50)

            first_circuit = circuit_mapping[0]
            all_same = True
            for k in circuit_mapping:
                if circuit_mapping[k] != first_circuit:
                    all_same = False
                    break

            if all_same:
                result = int(cordinates[i][0]) * int(cordinates[j][0])
                print(f"Last connection: {cordinates[i]} and {cordinates[j]}")
                print(f"Result: {result}")
                return

        circuits = {}

        for v in circuit_mapping.values():
            circuits[v] = circuits.get(v, 0) + 1

        sizes = sorted(circuits.values(), reverse=True)

        print(f"Top3 is: {sizes[:3]}")
        print(f"Answer is: {sizes[0] * sizes[1] * sizes[2]}")

    except FileNotFoundError:
        print(f"File {filename} not found")


if __name__ == "__main__":
    args = sys.argv

    if len(args) < 2:
        print("Error input file needed.")
        sys.exit(1)

    main(args[1], 1000)
