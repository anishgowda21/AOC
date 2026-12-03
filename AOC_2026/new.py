#!/usr/bin/env python3
import sys
from pathlib import Path
from urllib.error import HTTPError, URLError
from urllib.request import Request, urlopen

TEMPLATE = """package d{day}

import "aoc_2026/util"

func Part1(file string) int {{
	lines := util.ReadLines(file)
	_ = lines
	return 0
}}

func Part2(file string) int {{
	lines := util.ReadLines(file)
	_ = lines
	return 0
}}
"""


def read_session() -> str | None:
    session_file = Path(__file__).resolve().parent / ".aoc_session"
    try:
        return session_file.read_text().strip() or None
    except FileNotFoundError:
        return None


def get_puzzle_input(day: int):
    session = read_session()
    if not session:
        print("warning: .aoc_session missing or empty, skipping download")
        return None

    url = f"https://adventofcode.com/2026/day/{day}/input"

    headers = {
        "User-Agent": "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/27.2 Safari/605.1.15",
        "Accept": "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
        "Cookie": f"session={session}",
    }

    try:
        with urlopen(Request(url=url, headers=headers), timeout=10) as res:
            if res.status == 200:
                return res.read().decode()
    except HTTPError as e:
        print(f"warning: download failed ({e.code}), writing empty puzzle.txt")
    except URLError as e:
        print(f"warning: network error ({e.reason}), writing empty puzzle.txt")

    return None


def main():
    if len(sys.argv) != 2 or not sys.argv[1].isdigit():
        print("usage: ./new.py <day>   e.g. ./new.py 4")
        sys.exit(1)

    day = int(sys.argv[1])
    root = Path(__file__).resolve().parent
    day_dir = root / f"d{day}"

    if day_dir.exists():
        print(f"error: {day_dir.name} already exists")
        sys.exit(1)

    day_dir.mkdir()
    (day_dir / "solve.go").write_text(TEMPLATE.format(day=day))
    (day_dir / "example.txt").touch()
    puzzle_data = get_puzzle_input(day)
    (day_dir / "puzzle.txt").write_text(puzzle_data or "")

    print(f"created {day_dir.name}/ with solve.go, example.txt, puzzle.txt")


if __name__ == "__main__":
    main()
