import sys


def main(filename):
    dial = 50
    count = 0
    postion = 0
    last_pos = 50

    try:
        with open(filename) as f:
            for line in f:
                rotation = line[0]
                number = int(line[1:])

                for _ in range(number):
                    if rotation == "L":
                        pos = dial - 1
                    else:
                        pos = dial + 1
                    dial = pos % 100

                    if dial == 0:
                        count += 1

        print(count)
    except FileNotFoundError:
        print(f"{filename} not found.....")


if __name__ == "__main__":
    args = sys.argv
    main(args[1])
