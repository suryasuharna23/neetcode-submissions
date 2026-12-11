func hasDuplicate(nums []int) bool {
    for i:=0; i<len(nums); i++{
		for j:=0; j<i; j++{
			if nums[i] == nums[j]{
				return true;
			}
		}
	}
	return false;
}
