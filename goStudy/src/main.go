package main

import "fmt"

// quickSort 对 nums 进行原地快速排序。
func quickSort(nums []int) {
	if len(nums) < 2 {
		return
	}

	// 取中间元素作为基准并换到首位，避免近乎有序的数据退化
	mid := len(nums) / 2
	nums[0], nums[mid] = nums[mid], nums[0]
	pivot := nums[0]

	// 挖坑填数：i 为左坑，j 为右指针
	i, j := 0, len(nums)-1
	for i < j {
		// 从右往左找第一个小于基准的元素，填左坑
		for i < j && nums[j] >= pivot {
			j--
		}
		nums[i] = nums[j]

		// 从左往右找第一个大于基准的元素，填右坑
		for i < j && nums[i] <= pivot {
			i++
		}
		nums[j] = nums[i]
	}
	// 把基准放回最终位置
	nums[i] = pivot

	quickSort(nums[:i])
	quickSort(nums[i+1:])
}

func main() {
	nums := []int{3, 6, 1, 8, 2, 9, 4, 7, 5, 0}
	fmt.Println("排序前:", nums)
	quickSort(nums)
	fmt.Println("排序后:", nums)
}
