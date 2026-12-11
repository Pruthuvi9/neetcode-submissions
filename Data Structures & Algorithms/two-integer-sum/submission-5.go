func twoSum(nums []int, target int) []int {
	values := make([]int, 2)

    for i:=0;i<len(nums)-1;i++ {
		compare := nums[i+1:]
		
		for j:=0; j<len(compare);j++ {
		
			if (nums[i] + compare[j] == target) {
				values[0] = i
				values[1] = i + 1 + j
				return values
			}
		}
	}
	return values
}
