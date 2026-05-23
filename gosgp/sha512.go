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
	"crypto/sha512"
	"hash"
)

const _SHA512_SIZE_B64 = 88

type SGPSha512 struct {
	sha512 hash.Hash
	buf    [_SHA512_SIZE_B64]byte
}

func NewSha512Hasher() *SGPSha512 {
	return &SGPSha512{sha512: sha512.New()}
}

func (s *SGPSha512) Hasher() hash.Hash { return s.sha512 }
func (s *SGPSha512) MaxLength() int    { return _SHA512_SIZE_B64 }
func (s *SGPSha512) PwBuf() []byte     { return s.buf[:] }
func (s *SGPSha512) HashBuf() []byte   { return s.buf[_SHA512_SIZE_B64-sha512.Size:] }

func (s *SGPSha512) FixPadding(out []byte) {
	out[_SHA512_SIZE_B64-2] = 'A'
	out[_SHA512_SIZE_B64-1] = 'A'
}

func (s *SGPSha512) ZeroBytes() {
	s.sha512.Reset()
	zeroBytes(s.buf[:])
}
