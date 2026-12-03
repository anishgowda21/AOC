import sys
from functools import reduce
from typing import DefaultDict


def main(filename):
    total = 0
    count = 0
    num_dict = DefaultDict(list)
    ops = []
    try:
        with open(filename) as f:
            for line in f:
                line = line.strip()
                line_nums = line.split()

                for i in range(len(line_nums)):
                    if line_nums[i] == "+" or line_nums[i] == "*":
                        ops.append(line_nums[i])
                    else:
                        num_dict[i].append(int(line_nums[i]))
                        count += 1

        for k, v in num_dict.items():
            if ops[k] == "*":
                output = reduce(lambda x, y: x * y, v, 1)
            else:
                output = sum(v)
            total += output

        print(total)

    except FileNotFoundError:
        print(f"File {filename} not found")


def main2(filename):
    try:
        text_mat = []

        with open(filename) as f:
            for line in f:
                text_mat.append(list(line))

        transpose_mat = [
            [0 for _ in range(len(text_mat))] for _ in range(len(text_mat[0]))
        ]

        for i in range(len(text_mat)):
            for j in range(len(text_mat[0])):
                transpose_mat[j][i] = text_mat[i][j]

        for i in range(len(transpose_mat)):
            print(transpose_mat[i])

        total = 0
        op = None
        num_list = []

        for col in transpose_mat:
            if all(x == " " for x in col) or all(x == "\n" for x in col):
                if op is None:
                    print("Error.......")
                    sys.exit(1)
                if op == "*":
                    output = reduce(lambda x, y: x * y, num_list, 1)
                else:
                    output = sum(num_list)
                total += output
                op = None
                num_list = []
                continue

            if op is None:
                if col[-1] in ["*", "+"]:
                    op = col[-1]

            num = "".join(col[:-1])
            num_list.append(int(num))

        print(total)

    except FileNotFoundError:
        print(f"File {filename} not found")


if __name__ == "__main__":
    args = sys.argv

    if len(args) < 2:
        print("Error input file needed.")
        sys.exit(1)

    main2(args[1])
