package libs

// func StringArraytoMapStringByteIgnoreFirst(commands []string) map[string][]byte {
// 	data := map[string][]byte{}

// 	key := ""
// 	value := ""
// 	for a, b := range commands {

// 		if a == 0 {
// 			continue
// 		}
// 		if (a)%2 != 0 {
// 			key = b
// 		} else {
// 			value = b

// 		}

// 		if len(key) > 0 && len(value) > 0 {

// 			// fmt.Println(key, value, "this")
// 			data[key] = []byte(value)

// 			key = ""
// 		}
// 	}

//		return data
//	}
func StringArrayToMapStringByteIgnoreFirst(commands []string) map[string][]byte {
	data := make(map[string][]byte)

	for i := 1; i < len(commands); i += 2 {
		key := commands[i]
		value := commands[i+1]

		data[key] = []byte(value)
	}

	return data
}
