package gosgp

/*
   gosgp is a command line tool to generate SuperGenPass passwords
   for a given domain. gosgp won't trim the relevant parts from your
   URL string, so please only use domains.

   Copyright (C) 2014 Jochen Breuer <brejoc@gmail.com>

   This program is free software; you can redistribute it and/or
   modify it under the terms of the GNU General Public License
   as published by the Free Software Foundation; either version 2
   of the License, or (at your option) any later version.

   This program is distributed in the hope that it will be useful,
   but WITHOUT ANY WARRANTY; without even the implied warranty of
   MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
   GNU General Public License for more details.

   You should have received a copy of the GNU General Public License
   along with this program; if not, write to the Free Software
   Foundation, Inc., 51 Franklin Street, Fifth Floor, Boston, MA  02110-1301, USA.
*/

import (
	"fmt"
	"hash"
)

const (
	washRounds           = 10
	minPasswordLength    = 4
	_SGP_BASE64_ALPHABET = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz012345678998"
)

type SGP interface {
	Hasher() hash.Hash
	MaxLength() int
	ZeroBytes()
	PwBuf() []byte
	HashBuf() []byte
	FixPadding([]byte)
}

func SupergenPass(out []byte, hasher SGP, password, domain []byte) error {
	return generatePass(out, hasher, password, []byte(":"), domain)
}

func generatePass(out []byte, sgp SGP, pwParts ...[]byte) error {
	if len(out) < minPasswordLength {
		return errorRequestTooShort(len(out), minPasswordLength)
	}
	if len(out) > sgp.MaxLength() {
		return errorRequestTooLong(len(out), sgp.MaxLength())
	}

	pw := sgp.PwBuf()
	digest := sgp.HashBuf()
	defer zeroBytes(digest)

	digest = hashSlices(digest, sgp.Hasher(), pwParts...)

	sgpBase64(pw, digest, _SGP_BASE64_ALPHABET)
	sgp.FixPadding(pw)

	for round := 1; round < washRounds; round++ {
		digest = hashSlices(digest, sgp.Hasher(), pw)
		sgpBase64(pw, digest, _SGP_BASE64_ALPHABET)
		sgp.FixPadding(pw)
	}

	for !passwordIsValid(pw[:len(out)]) {
		digest = hashSlices(digest, sgp.Hasher(), pw)
		sgpBase64(pw, digest, _SGP_BASE64_ALPHABET)
		sgp.FixPadding(pw)
	}

	copy(out, pw)
	return nil
}

func errorRequestTooLong(in, max int) error {
	return fmt.Errorf("requested password length %d is larger than maximum %d", in, max)
}

func errorRequestTooShort(in, min int) error {
	return fmt.Errorf("requested password length %d is shorter than minimum %d", in, min)
}

func passwordIsValid(password []byte) bool {
	if len(password) == 0 {
		return false
	}

	if password[0] < 'a' || password[0] > 'z' {
		return false
	}

	var hasDigit, hasLetter bool
	for i := 0; !(hasDigit && hasLetter) && i < len(password); i++ {
		c := password[i]
		if c >= '0' && c <= '9' {
			hasDigit = true
		} else if c >= 'A' && c <= 'Z' {
			hasLetter = true
		}
	}

	return hasDigit && hasLetter
}

func hashSlices(out []byte, hasher hash.Hash, slices ...[]byte) []byte {
	hasher.Reset()
	for i := range slices {
		hasher.Write(slices[i])
	}
	return hasher.Sum(out[:0])
}

func sgpBase64(out, in []byte, alphabet string) {
	var b0, b1, b2, b3 byte

	for len(in) > 0 {
		switch len(in) {
		default:
			b3 = in[2] & 0x3f
			b2 = in[2] >> 6
			fallthrough
		case 2:
			b2 |= (in[1] << 2) & 0x3f
			b1 = in[1] >> 4
			fallthrough
		case 1:
			b1 |= (in[0] << 4) & 0x3f
			b0 = in[0] >> 2
		}

		out[0] = alphabet[b0]
		out[1] = alphabet[b1]

		if len(in) >= 3 {
			out[2] = alphabet[b2]
			out[3] = alphabet[b3]
		} else {
			if len(in) >= 2 {
				out[2] = alphabet[b2]
			} else {
				out[2] = '='
			}
			out[3] = '='

			b0, b1, b2, b3 = 0, 0, 0, 0
			break
		}

		b0, b1, b2, b3 = 0, 0, 0, 0
		in = in[3:]
		out = out[4:]
	}
}

func zeroBytes(data []byte) {
	for i := range data {
		data[i] = 0
	}
}
