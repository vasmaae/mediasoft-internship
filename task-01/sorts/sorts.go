package sorts

// InsertionSort - сортировка вставками
func InsertionSort(values []int) {
	for i := 1; i < len(values); i++ {
		current := values[i]
		j := i - 1

		for j >= 0 && values[j] > current {
			values[j+1] = values[j]
			j--
		}

		values[j+1] = current
	}
}

// BubbleSort - пузырьковая сортировка
func BubbleSort(values []int) {
	for i := 0; i < len(values)-1; i++ {
		swapped := false

		for j := 0; j < len(values)-1-i; j++ {
			if values[j] > values[j+1] {
				values[j], values[j+1] = values[j+1], values[j]
				swapped = true
			}
		}

		if !swapped {
			return
		}
	}
}

// MergeSort - сортировка слиянием
func MergeSort(values []int) {
	if len(values) <= 1 {
		return
	}

	buffer := make([]int, len(values))
	mergeSort(values, buffer, 0, len(values))
}

func mergeSort(values, buffer []int, left, right int) {
	if right-left <= 1 {
		return
	}

	middle := left + (right-left)/2

	mergeSort(values, buffer, left, middle)
	mergeSort(values, buffer, middle, right)

	merge(values, buffer, left, middle, right)
}

func merge(values, buffer []int, left, middle, right int) {
	i := left
	j := middle
	k := left

	for i < middle && j < right {
		if values[i] <= values[j] {
			buffer[k] = values[i]
			i++
		} else {
			buffer[k] = values[j]
			j++
		}

		k++
	}

	for i < middle {
		buffer[k] = values[i]
		i++
		k++
	}

	for j < right {
		buffer[k] = values[j]
		j++
		k++
	}

	copy(values[left:right], buffer[left:right])
}
