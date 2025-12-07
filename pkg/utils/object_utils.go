package utils

func IsNull(value interface{}) bool {
	return value == nil
}

func IsNotNull(value interface{}) bool {
	return !IsNull(value)
}
