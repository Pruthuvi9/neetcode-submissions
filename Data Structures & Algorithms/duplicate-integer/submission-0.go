func hasDuplicate(nums []int) bool {
    scores := make(map[int]int)

	for i:=0; i < len(nums); i++ {
		scores[nums[i]]++
		if scores[nums[i]] > 1 {
			return true
		}
	}

	return false
}
