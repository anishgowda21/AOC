import sys


def main(filename):
    try:
        with open(filename) as f:
            print(f)

    except FileNotFoundError:
        print(f"File {filename} not found")


def main2(filename):
    try:
        with open(filename) as f:
            print(f)

    except FileNotFoundError:
        print(f"File {filename} not found")


if __name__ == "__main__":
    args = sys.argv

    if len(args) < 2:
        print("Error input file needed.")
        sys.exit(1)

    main(args[1])
