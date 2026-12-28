# Copyright 2026 Gleb Orlioglo (glebvmx)
# SPDX-License-Identifier: Apache-2.0
"""Small independent oracle for permissive raw blocks, without a dictionary."""


def read_length(block, pos, field, base=0):
    """Return the full length and the cursor after its optional extension."""
    size = base + field
    if field == 15:
        while True:
            if pos == len(block):
                raise ValueError("truncated length")
            extra = block[pos]
            pos += 1
            size += extra
            if size >= 1 << 64:
                raise ValueError("length overflow")
            if extra < 255:
                break
    return size, pos


def decode(block):
    pos = 0
    out = bytearray()
    while pos < len(block):
        token = block[pos]
        try:
            count, pos = read_length(block, pos + 1, token >> 4)
            if count > len(block) - pos:
                return None
            out.extend(block[pos:pos + count])
            pos += count
            if pos == len(block):
                return bytes(out)
            if len(block) - pos < 2:
                return None
            distance = block[pos] + 256 * block[pos + 1]
            if not 1 <= distance <= len(out):
                return None
            count, pos = read_length(block, pos + 2, token & 15, 4)
        except ValueError:
            return None
        # Sequential byte reads deliberately cover self-overlap.
        for _ in range(count):
            out.append(out[-distance])
    return None  # empty input or missing the final literal sequence
