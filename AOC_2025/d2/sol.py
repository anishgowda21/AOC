import sys


def main(filename):
    sum = 0
    try:
        with open(filename) as f:
            ranges = f.read().split(",")

            for r in ranges:
                nums = r.split("-")
                start, end = int(nums[0]), int(nums[1])

                print(f"ID's for {start} to {end}: ", end="")
                for i in range(start, end + 1):
                    num_str = str(i)
                    # num_len = len(num_str)

                    exists = (num_str + num_str).find(num_str, 1, -1)

                    if exists >= 0:
                        print(f"{num_str}", end=" ")
                        sum += int(num_str)
                print("")

        print(sum)
    except FileNotFoundError:
        print(f"File {filename} not found")


if __name__ == "__main__":
    args = sys.argv

    if len(args) < 2:
        print("Error input file needed.")
        sys.exit(1)

    main(args[1])
