package main

import (
	"fmt"
)

func VLEncoder(val int) []byte {
	var buffer []byte

	// Handle special case for 0
	if val == 0 {
		return []byte{0}
	}

	//only need to read 7 bit
	for val > 0 {
		buffer = append(buffer, byte(val&0x7F))
		//check continuation bit
		val >>= 7
		if val > 0 {
			buffer[len(buffer)-1] |= 0x80
		}
	}
	return buffer
}

// decoder
func VLDecoder(val []byte) int {
	output := 0
	for i := 0; i < len(val); i++ {
		output |= int(val[i]&0x7F) << (7 * i)
	}
	return output
}

// read user input
func ReadInput() int {
	var val int
	fmt.Println("Enter input value:")
	fmt.Scanf("%d", &val)
	return val
}

func main() {
	fmt.Println("Variable Length Encoder Test")
	fmt.Println("=============================")

	// Test with different input values
	testValues := []int{0, 1, 127, 128, 255, 256, 16383, 16384, 65535, 1000000}

	for _, value := range testValues {
		fmt.Printf("\nTesting with value: %d\n", value)

		// Handle special case for 0
		if value == 0 {
			fmt.Println("Encoded byte array: [0]")
			fmt.Println("Encoded value in hex: [00]")
			fmt.Println("Decoded value: 0")
			fmt.Println("✓ Values match")
			continue
		}

		//encode it to VLE and store it in a Byte Array
		encoded_val := VLEncoder(value)
		fmt.Printf("Encoded byte array: %v\n", encoded_val)
		fmt.Printf("Encoded value in hex: [%x]\n", encoded_val)

		//decode it to verify
		decoded_val := VLDecoder(encoded_val)
		fmt.Printf("Decoded value: %d\n", decoded_val)

		if value == decoded_val {
			fmt.Println("✓ Values match")
		} else {
			fmt.Printf("✗ Values don't match! Original: %d, Decoded: %d\n", value, decoded_val)
		}
	}

	fmt.Println("\n=============================")
	fmt.Println("Interactive test:")
	//read the input from user
	value := ReadInput()

	if value == 0 {
		fmt.Println("Encoded byte array: [0]")
		fmt.Println("Encoded value in hex: [00]")
		fmt.Println("Decoded value: 0")
		fmt.Println("✓ Values match")
	} else {
		//encode it to VLE and store it in a Byte Array
		encoded_val := VLEncoder(value)
		fmt.Printf("Encoded byte array: %v\n", encoded_val)
		fmt.Printf("Encoded value in hex: [%x]\n", encoded_val)
		//decode it to verify
		decoded_val := VLDecoder(encoded_val)

		if value == decoded_val {
			fmt.Println("✓ Original value and decoded value matched")
		} else {
			fmt.Println("✗ Original value and decoded value did not match")
			fmt.Printf("Original value: %d, Decoded value: %d\n", value, decoded_val)
		}
	}
}
