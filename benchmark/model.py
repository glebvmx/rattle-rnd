"""The model of specs/Lz4.antt, transcribed one-to-one, to test against liblz4."""

def take(n, xs):
    if n == 0:
        return ([], xs)
    if not xs:
        return ([], [])
    taken, left = take(n - 1, xs[1:])
    return ([xs[0]] + taken, left)

def first(xs):
    if not xs:
        return None
    return (xs[0], xs[1:])

def take_bytes(n, input):
    if n == 0:
        return ([], input)
    if not input:
        return None
    sub = take_bytes(n - 1, input[1:])
    if sub is None:
        return None
    taken, left = sub
    return ([input[0]] + taken, left)

def extended(n, input):
    if not input:
        return None
    b, bs = input[0], input[1:]
    if b == 255:
        sub = extended(n, bs)
        if sub is None:
            return None
        total, left = sub
        return (255 + total, left)
    else:
        return (n + b, bs)

def literal_field(token): return token // 16
def match_field(token): return token % 16
MIN_MATCH = 4

def literal_length(token, input):
    field = literal_field(token)
    return extended(15, input) if field == 15 else (field, input)

def match_length(token, input):
    field = match_field(token)
    return extended(15 + MIN_MATCH, input) if field == 15 else (field + MIN_MATCH, input)

def offset_of(input):
    if len(input) < 2:
        return None
    low, high = input[0], input[1]
    return (low + 256 * high, input[2:])

def suffix(n, out):
    taken, left = take(len(out) - n, out)
    return left

def copies(n, xs):
    if n == 0: return []
    return xs + copies(n - 1, xs)

def repeat(n, xs):
    if len(xs) == 0:
        return []
    taken, left = take(n, copies(n // len(xs) + 1, xs))
    return taken

def match_bytes(offset, n, out):
    return repeat(n, suffix(offset, out))

def sequences_steps(steps, input, out):
    if steps == 0:
        return None
    p = first(input)
    if p is None:
        return None
    token, rest1 = p
    q = literal_length(token, rest1)
    if q is None: return None
    lit_len, rest2 = q
    r = take_bytes(lit_len, rest2)
    if r is None: return None
    lits, rest3 = r
    out1 = out + lits
    if rest3 == []:
        return (out1, [])
    s = offset_of(rest3)
    if s is None: return None
    offset, rest4 = s
    if offset == 0: return None
    if len(out1) < offset: return None
    t = match_length(token, rest4)
    if t is None: return None
    match_len, rest5 = t
    return sequences_steps(steps - 1, rest5, out1 + match_bytes(offset, match_len, out1))

def sequences(input, out):
    return sequences_steps(len(input) + 1, input, out)

def decode(input):
    r = sequences(input, [])
    if r is None: return None
    return r[0]
