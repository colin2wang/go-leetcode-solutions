package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func twoSum(nums []int, target int) []int {
	for i, x := range nums {
		for j := i + 1; j < len(nums); j++ {
			if x+nums[j] == target {
				return []int{i, j}
			}
		}
	}
	return nil
}

func TestTwoSum(t *testing.T) {
	assert.Equal(t, []int{0, 1}, twoSum([]int{2, 7, 11, 15}, 9))
	assert.Equal(t, []int{1, 2}, twoSum([]int{3, 2, 4}, 6))
	assert.Equal(t, []int{0, 1}, twoSum([]int{3, 3}, 6))
	assert.Equal(t, []int(nil), twoSum([]int{2, 4}, 8))
	assert.Equal(t, []int(nil), twoSum([]int{1}, 2))
	assert.Equal(t, []int{0, 2}, twoSum([]int{-3, 4, 3, 90}, 0))
	assert.Equal(t, []int{0, 3}, twoSum([]int{-1, -2, -3, -4, -5}, -5))
	assert.Equal(t, []int{0, 2}, twoSum([]int{0, 4, 0}, 0))
	assert.Equal(t, []int{2, 4}, twoSum([]int{1, 5, 3, 8, 7}, 10))
	assert.Equal(t, []int(nil), twoSum([]int{1000000, 1000000}, 2000001))
}
