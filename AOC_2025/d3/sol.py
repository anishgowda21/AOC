import sys


def main1(filename):
    total = 0
    try:
        with open(filename) as f:
            for line in f:
                highest_jolt = 0
                for i in range(len(line)):
                    j = i + 1
                    while j < len(line):
                        jolt = int(line[i] + line[j])
                        highest_jolt = max(jolt, highest_jolt)
                        j += 1

                total += highest_jolt

        print(total)

    except FileNotFoundError:
        print(f"File {filename} not found")


def main2(filename):
    total = 0
    try:
        with open(filename) as f:
            for line in f:
                line = line.strip("\n")
                remove = len(line) - 12
                stack = []

                for num in line:
                    while remove > 0 and stack and stack[-1] < num:
                        stack.pop()
                        remove -= 1
                    stack.append(num)
                total += int("".join(stack[:12]))

        print(total)
    except FileNotFoundError:
        print(f"File {filename} not found")


if __name__ == "__main__":
    args = sys.argv

    if len(args) < 2:
        print("Error input file needed.")
        sys.exit(1)

    main2(args[1])
