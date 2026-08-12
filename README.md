# Math Skills

## Overview

Math Skills is a small Go command that calculates descriptive statistics for a
list of numbers. It prints the average, median, population variance, and
population standard deviation, rounded to the nearest integer.

## Input And Behavior

The executable currently reads the hard-coded relative path
`stat-bin/data.txt`; it does not accept a command-line argument. The file must
contain one floating-point value per line. Empty lines are ignored, and the
program stops at the first value that cannot be parsed.

The checked-in `data.txt` contains space-separated values and is not read
directly by the program. It can be converted into the required layout as shown
below.

`Avg`, `Variance`, and `Sd` return zero for an empty slice. `Median` sorts its
input in place. For an even number of values it averages the two middle values;
for an odd number of values, the current implementation returns the largest
value rather than the middle value.

## Structure

- `main.go` loads `stat-bin/data.txt`, parses the values, rounds the results,
  and prints the report.
- `functions.go` defines `Avg`, `Median`, `Variance`, and `Sd`.
- `data.txt` is sample space-separated source data that must be converted before
  the command can consume it.

## Prerequisites

- Go 1.23.0 or a compatible newer Go release
- A shell with `mkdir` and `tr` for the sample preparation command

## Run

From the repository root, prepare the path expected by `main.go` and convert the
included sample to one value per line:

```sh
mkdir -p stat-bin
tr ' ' '\n' < data.txt > stat-bin/data.txt
go run .
```

The checked-in sample produces:

```text
Average: 15
Median: 15
Variance: 6
Standard Deviation: 3
```

The working directory matters because the input path is relative.

## Build

After preparing `stat-bin/data.txt`:

```sh
go build -o math-skills .
./math-skills
```

## Tests

There are no Go test files. The following command compile-checks the package:

```sh
go test ./...
```
