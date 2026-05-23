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
	"crypto/md5"
	"hash"
)

const _MD5_SIZE_B64 = 24

type SGPMd5 struct {
	md5 hash.Hash
	buf [_MD5_SIZE_B64]byte
}

func NewMd5Hasher() *SGPMd5 {
	return &SGPMd5{md5: md5.New()}
}

func (s *SGPMd5) Hasher() hash.Hash { return s.md5 }
func (s *SGPMd5) MaxLength() int    { return _MD5_SIZE_B64 }
func (s *SGPMd5) PwBuf() []byte     { return s.buf[:] }
func (s *SGPMd5) HashBuf() []byte   { return s.buf[_MD5_SIZE_B64-md5.Size:] }

func (s *SGPMd5) FixPadding(out []byte) {
	out[_MD5_SIZE_B64-2] = 'A'
	out[_MD5_SIZE_B64-1] = 'A'
}

func (s *SGPMd5) ZeroBytes() {
	s.md5.Reset()
	zeroBytes(s.buf[:])
}
