// Copyright 2023 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package storageutil

import "hash/crc32"

var crc32cTable = crc32.MakeTable(crc32.Castagnoli)

// Return a value appropriate for placing in CreateObjectRequest.CRC32C for the
// given object contents.
func CRC32C(contents []byte) *uint32 {
	checksum := crc32.Checksum(contents, crc32cTable)
	return &checksum
}

// CombineCRC32C returns the checksum of the concatenation of two byte strings,
// given their checksums and the length of the second one.
func CombineCRC32C(crcA, crcB uint32, lenB uint64) uint32 {
	// Appending lenB bytes to A multiplies its checksum, seen as a polynomial, by
	// x^(8*lenB) modulo the CRC polynomial. The most significant bit is x^0.
	shift := uint32(1) << 31  // x^0
	square := uint32(1) << 23 // x^8
	for ; lenB > 0; lenB >>= 1 {
		if lenB&1 != 0 {
			shift = multiplyCRC32C(shift, square)
		}
		square = multiplyCRC32C(square, square)
	}
	return multiplyCRC32C(crcA, shift) ^ crcB
}

// multiplyCRC32C multiplies two polynomials modulo the CRC polynomial.
func multiplyCRC32C(a, b uint32) (product uint32) {
	for ; a != 0; a <<= 1 {
		if a&(1<<31) != 0 {
			product ^= b
		}
		// Multiply b by x.
		carry := b & 1
		b >>= 1
		if carry != 0 {
			b ^= crc32.Castagnoli
		}
	}
	return product
}
