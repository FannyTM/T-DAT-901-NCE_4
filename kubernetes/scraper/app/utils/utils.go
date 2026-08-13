package utils

func IsInSlice(slice *[]string, searchValue string) bool {
	for _, item := range *slice {
		if item == searchValue {
			return true
		}
	}
	return false
}
