package hash

func Hash1(key string, TableSize int) int {
	hashVal := 0

	for _, v := range []byte(key) {
		hashVal += int(v)
	}

	return hashVal % TableSize
}

func Hash2(key string, TableSize int) int {
	return int(key[0]) + 27*int(key[1]) + 729*int(key[2])%TableSize
}

func Hash3(key string, TableSize int) int {
	hashVal := 0

	for _, v := range []byte(key) {
		hashVal = hashVal<<5 + int(v)
	}

	return hashVal % TableSize
}
