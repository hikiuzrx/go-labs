package mathutils

func Add(a, b int) int {
	return a + b
}

func Multiply(a, b int) int {
	return multiplyCore(a, b)
}

func multiplyCore(a, b int) int {
	return a * b
}
