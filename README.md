# Advent of Code Solutions

A personal workspace for solving [Advent of Code](https://adventofcode.com/) puzzles in Go. Solutions are grouped by year and day, and each day is validated with Go tests against the puzzle example (and, when available, the expected answer for my own input).

The layout follows the AoC validation template used for the TPs: one program per day solves both parts and prints the two answers on separate lines, while the test file checks `part1` and `part2` independently.

## Repository structure

```text
.
├── Template_day/          # starter files for a new day
│   ├── solution2.go       # empty part1/part2 + main
│   └── day_test.go        # empty example/input tests
├── 2023/
│   ├── day2/
│   └── day16/
├── 2024/
│   └── day1/
├── 2025/
│   └── day1/ ... day12/
├── .gitignore
└── README.md
```

Each day folder contains:

- `solution2.go` — the implementation. It defines `part1(input string)` and `part2(input string)`, embeds `input.txt` with `//go:embed`, and prints **part 2 first, then part 1** from `main()`. 
- `day_test.go` — tests that embed `example.txt` and compare the results of both parts with the expected values. Tests for the real input can be uncommented/added once the answer is known.
- `input.txt` / `example.txt` — local puzzle data. They are ignored by Git (`.gitignore`) and must never be committed or shared.

`go.mod` files are ignored as well: they are not needed for the submission, but if you want to run the tests locally, create one (for example `go mod init aoc`) in the relevant folder.

## Goal

The goal was for me to keep a clean, reproducible archive of AoC solutions:

1. Implement each day in a self-contained Go program with the same convention everywhere.
2. Validate the logic with the puzzle example before using the personal input.
3. Keep puzzle inputs out of Git so that only source code and tests are versioned.
4. Make it easy to add new days by copying `Template_day/` and filling in the blanks.

## Adding a new day

```bash
cp -r Template_day <year>/day<N>
cd <year>/day<N>
```

Then:

1. Implement `part1` and `part2` in `solution2.go`.
2. Put the expected example answers in `day_test.go`.
3. Add `example.txt` and `input.txt` locally (both ignored by Git).
4. Run `go test` (with a local `go.mod` if needed).
5. Commit only the `.go` files.

## Note on inputs

Advent of Code inputs are personal. I did not commit, upload, or share `input.txt` / `example.txt`; the `.gitignore` rules take care of keeping them local.
