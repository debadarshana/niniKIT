# Variable Length Encoder (VLE)

## Overview
This project implements a Variable Length Encoder in Go, which is a data compression technique that uses fewer bits to represent smaller numbers and more bits for larger numbers. 

## How Variable Length Encoding Works

Variable Length Encoding represents integers using a variable number of bytes:
- **7 bits** of each byte contain actual data
- **1 bit** (most significant bit) is used as a continuation flag
- If the continuation bit is **1**, there are more bytes to follow
- If the continuation bit is **0**, this is the last byte

### Examples:
- `0` → `[0x00]` (1 byte)
- `127` → `[0x7F]` (1 byte) 
- `128` → `[0x80, 0x01]` (2 bytes)
- `16383` → `[0xFF, 0x7F]` (2 bytes)
- `16384` → `[0x80, 0x80, 0x01]` (3 bytes)

## Features

- **VLEncoder**: Encodes an integer into a variable-length byte array
- **VLDecoder**: Decodes a variable-length byte array back to an integer
- **Comprehensive Testing**: Tests multiple edge cases and boundary values
- **Interactive Mode**: Allows user input for custom testing

## Usage

### Running the Program
```bash
go run VLE.go
```

The program will:
1. Run automated tests with various input values
2. Display the encoded byte arrays and hex representations
3. Verify encoding/decoding correctness
4. Prompt for interactive user input

### Test Cases
The program automatically tests these values:
- `0` - Edge case
- `1` - Minimum positive value
- `127` - Maximum single-byte value
- `128` - Minimum two-byte value  
- `255` - Byte boundary
- `256` - Power of 2
- `16383` - Maximum two-byte value
- `16384` - Minimum three-byte value
- `65535` - 16-bit boundary
- `1000000` - Large value demonstration

## Algorithm Details

### Encoding Process:
1. Extract the lowest 7 bits of the number
2. Store them in a byte
3. Right-shift the number by 7 bits
4. If there are remaining bits, set the continuation bit (0x80) on the current byte
5. Repeat until all bits are processed

### Decoding Process:
1. For each byte, extract the lowest 7 bits (mask with 0x7F)
2. Shift these bits to their correct position (multiply by 7 * byte_index)
3. OR them into the result
4. Continue until all bytes are processed

## Benefits of Variable Length Encoding

1. **Space Efficiency**: Small numbers use fewer bytes
2. **Self-Delimiting**: No need to specify length in advance
3. **Widely Compatible**: Used in many standard protocols
4. **Simple Implementation**: Easy to understand and implement

## Limitations

- Larger numbers require more bytes than fixed-length encoding
- Not suitable for uniformly distributed large numbers
