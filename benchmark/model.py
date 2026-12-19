"""The model of specs/Lz4.antt, transcribed one-to-one, to test against liblz4."""

MIN_MATCH = 4
MAX_LENGTH = 0xFFFFFFFFFFFFFFFF


# ---- specs/Parser.antt

def and_then(d, k):
    if d is None:
        return None
    found, rest = d
    return k(found, rest)


def pure(x):
    return lambda input: (x, input)


def fail(input):
    return None


def next(input):
    if not input:
        return None
    return (input[0], input[1:])


def peek(input):
    return (input, input)


def require(holds):
    return pure(()) if holds else fail


def times(n, p):
    if n == 0:
        return pure([])
    def go(input):
        x = p(input)
        if x is None:
            return None
        first, rest = x
        xs = times(n - 1, p)(rest)
        if xs is None:
            return None
        return ([first] + xs[0], xs[1])
    return go


def at_most(step, turns, turn, input):
    kind, state = turn
    if kind == 'done':
        return (state, input)
    if turns == 0:
        return None
    d = step(state)(input)
    if d is None:
        return None
    next_turn, rest = d
    return at_most(step, turns - 1, next_turn, rest)


def loop(step, state):
    return lambda input: at_most(step, len(input) + 1, ('again', state), input)


# ---- specs/Lz4.antt

def literal_field(token): return token // 16
def match_field(token): return token % 16


def get_or(xs, i, default):
    return xs[i] if i < len(xs) else default


def copy_back(n, offset, out):
    for _ in range(n):
        out = out + [get_or(out, len(out) - offset, 0)]
    return out


def next_byte(total):
    def go(input):
        d = next(input)
        if d is None:
            return None
        b, rest = d
        if not (total + b <= MAX_LENGTH):
            return None
        if b == 255:
            return (('again', total + 255), rest)
        return (('done', total + b), rest)
    return go


def extended(n):
    return loop(next_byte, n)


def literal_length(token):
    field = literal_field(token)
    return extended(15) if field == 15 else pure(field)


def match_length(token):
    field = match_field(token)
    return extended(15 + MIN_MATCH) if field == 15 else pure(field + MIN_MATCH)


def offset_of(input):
    low = next(input)
    if low is None:
        return None
    high = next(low[1])
    if high is None:
        return None
    return (low[0] + 256 * high[0], high[1])


def literals(n):
    return times(n, next)


def next_sequence(out):
    def go(input):
        d = next(input)
        if d is None:
            return None
        token, rest = d
        q = literal_length(token)(rest)
        if q is None:
            return None
        lit_len, rest = q
        r = literals(lit_len)(rest)
        if r is None:
            return None
        lits, rest = r
        out1 = out + lits
        seen = peek(rest)[0]
        if len(seen) == 0:
            return (('done', out1), rest)
        s = offset_of(rest)
        if s is None:
            return None
        offset, rest = s
        if not (1 <= offset):
            return None
        if not (offset <= len(out1)):
            return None
        t = match_length(token)(rest)
        if t is None:
            return None
        length, rest = t
        return (('again', copy_back(length, offset, out1)), rest)
    return go


def sequences(input):
    return loop(next_sequence, [])(input)


def decode(input):
    found = sequences(input)
    if found is None:
        return None
    return found[0]
