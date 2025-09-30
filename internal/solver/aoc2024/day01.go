package aoc2024

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/lachlancoding/advent-of-go/internal/solver"
)

func init() {
	solver.RegisterStateful(2024, 1, 1, part1Stateful)
	solver.RegisterStateful(2024, 1, 2, part2Stateful)
}

// Example puzzle: given a list of integers, return their sum (p1) and sum of absolute diffs between consecutive numbers (p2)

func part1Stateful(ctx context.Context, input string) *solver.Execution {
	exec := &solver.Execution{
		ID:        fmt.Sprintf("2024-1-1-%d", time.Now().UnixNano()),
		Year:      2024,
		Day:       1,
		Part:      1,
		Input:     input,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	exec.AddState("parse_input", map[string]interface{}{"input_length": len(input)}, "Parsing input data")

	pairs, err := parse(input)
	if err != nil {
		exec.Fail(err)
		return exec
	}

	exec.AddState("parsed_pairs", map[string]interface{}{
		"pairs_count": len(pairs),
		"pairs":       pairs,
	}, fmt.Sprintf("Parsed %d pairs", len(pairs)))

	left_list := make([]int, 0, len(pairs))
	for _, p := range pairs {
		left_list = append(left_list, p[0])
	}
	slices.Sort(left_list)

	exec.AddState("sorted_left", map[string]interface{}{
		"left_list": left_list,
		"count":     len(left_list),
	}, "Sorted left values")

	right_list := make([]int, 0, len(pairs))
	for _, p := range pairs {
		right_list = append(right_list, p[1])
	}
	slices.Sort(right_list)

	exec.AddState("sorted_right", map[string]interface{}{
		"right_list": right_list,
		"count":      len(right_list),
	}, "Sorted right values")

	var sum_diffs int
	n := min(len(left_list), len(right_list))

	exec.AddState("calculate_diffs", map[string]interface{}{
		"n":           n,
		"left_count":  len(left_list),
		"right_count": len(right_list),
	}, fmt.Sprintf("Calculating differences for %d pairs", n))

	for i := 0; i < n; i++ {
		diff := left_list[i] - right_list[i]
		abs_diff := int(math.Abs(float64(diff)))
		sum_diffs += abs_diff

		exec.AddState("diff_calculation", map[string]interface{}{
			"i":           i,
			"left":        left_list[i],
			"right":       right_list[i],
			"diff":        diff,
			"abs_diff":    abs_diff,
			"running_sum": sum_diffs,
		}, fmt.Sprintf("Step %d: %d - %d = %d (abs: %d)", i+1, left_list[i], right_list[i], diff, abs_diff))
	}

	exec.Complete(fmt.Sprint(sum_diffs), "count="+fmt.Sprint(len(pairs)))
	return exec
}

func part2Stateful(ctx context.Context, input string) *solver.Execution {
	exec := &solver.Execution{
		ID:        fmt.Sprintf("2024-1-2-%d", time.Now().UnixNano()),
		Year:      2024,
		Day:       1,
		Part:      2,
		Input:     input,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	exec.AddState("part2_start", map[string]interface{}{"input_length": len(input)}, "Starting part 2")
	exec.Complete("nothing", "I don't know")
	return exec
}

func parse(s string) ([][2]int, error) {
	lines := solver.Lines(s)
	out := make([][2]int, 0, len(lines))

	for _, l := range lines {
		if l == "" {
			continue
		}

		// split line into fields (handles spaces and tabs)
		fields := strings.Fields(l)
		if len(fields) != 2 {
			return nil, fmt.Errorf("expected 2 numbers, got %d in line %q", len(fields), l)
		}

		// parse both numbers
		a, err := strconv.Atoi(fields[0])
		if err != nil {
			return nil, fmt.Errorf("bad int %q: %w", fields[0], err)
		}
		b, err := strconv.Atoi(fields[1])
		if err != nil {
			return nil, fmt.Errorf("bad int %q: %w", fields[1], err)
		}

		out = append(out, [2]int{a, b})
	}

	return out, nil
}
